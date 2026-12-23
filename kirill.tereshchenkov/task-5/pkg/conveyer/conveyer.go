package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

var (
	errNilContext       = errors.New("conveyer: context is nil")
	errRunAlreadyCalled = errors.New("conveyer: Run may only be called once")
	errChannelNotFound  = errors.New("chan not found")
	errChannelClosed    = errors.New("channel is closed")
	errHandlerPanic     = errors.New("handler panic")
)

type conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type Conveyer = conveyer

type channelState struct {
	ch     chan string
	mu     sync.RWMutex
	closed bool
}

type handler struct {
	name    string
	fn      func(context.Context) error
	outputs []string
}

type pipeline struct {
	size     int
	mu       sync.RWMutex
	channels map[string]*channelState
	handlers []handler
	started  bool
	runDone  <-chan struct{}
	runErr   func() error
}

func New(size int) *pipeline {
	if size < 0 {
		size = 0
	}

	return &pipeline{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]*channelState),
		handlers: []handler{},
		started:  false,
		runDone:  nil,
		runErr:   nil,
	}
}

func (p *pipeline) ensureChannelLocked(channelID string) *channelState {
	if channel, exists := p.channels[channelID]; exists {
		return channel
	}

	channel := &channelState{
		ch:     make(chan string, p.size),
		mu:     sync.RWMutex{},
		closed: false,
	}
	p.channels[channelID] = channel

	return channel
}

func (p *pipeline) getChannel(channelID string) (*channelState, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	channel, found := p.channels[channelID]

	return channel, found
}

func (p *pipeline) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	if handlerFunc == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.started {
		panic("conveyer: cannot register handlers after Run has started")
	}

	inputChannel := p.ensureChannelLocked(input).ch
	outputChannel := p.ensureChannelLocked(output).ch
	p.handlers = append(p.handlers, handler{
		name: "decorator",
		fn: func(ctx context.Context) error {
			return handlerFunc(ctx, inputChannel, outputChannel)
		},
		outputs: []string{output},
	})
}

func (p *pipeline) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	if handlerFunc == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.started {
		panic("conveyer: cannot register handlers after Run has started")
	}

	inputChannels := make([]chan string, len(inputs))
	for index, channelID := range inputs {
		inputChannels[index] = p.ensureChannelLocked(channelID).ch
	}

	outputChannel := p.ensureChannelLocked(output).ch
	inputIDs := make([]string, len(inputs))
	copy(inputIDs, inputs)

	registeredHandler := handler{
		name: "multiplexer",
		fn: func(ctx context.Context) error {
			return handlerFunc(ctx, inputChannels, outputChannel)
		},
		outputs: []string{output},
	}
	p.handlers = append(p.handlers, registeredHandler)

	for _, channelID := range inputIDs {
		p.ensureChannelLocked(channelID)
	}
}

func (p *pipeline) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	if handlerFunc == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.started {
		panic("conveyer: cannot register handlers after Run has started")
	}

	inputChannel := p.ensureChannelLocked(input).ch
	outputChannels := make([]chan string, len(outputs))

	for index, channelID := range outputs {
		outputChannels[index] = p.ensureChannelLocked(channelID).ch
	}

	outputIDs := make([]string, len(outputs))
	copy(outputIDs, outputs)
	p.handlers = append(p.handlers, handler{
		name: "separator",
		fn: func(ctx context.Context) error {
			return handlerFunc(ctx, inputChannel, outputChannels)
		},
		outputs: outputIDs,
	})
}

func (p *pipeline) Send(input string, data string) error {
	channel, found := p.getChannel(input)
	if !found {
		return fmt.Errorf("%w: %q", errChannelNotFound, input)
	}

	p.mu.RLock()
	runDone := p.runDone
	runErr := p.runErr
	p.mu.RUnlock()

	channel.mu.RLock()
	defer channel.mu.RUnlock()

	if channel.closed {
		return fmt.Errorf("%w: %q", errChannelClosed, input)
	}

	if runDone == nil {
		channel.ch <- data

		return nil
	}

	select {
	case channel.ch <- data:
		return nil
	case <-runDone:
		return fmt.Errorf("send: %w", runErr())
	}
}

func (p *pipeline) Recv(output string) (string, error) {
	channel, found := p.getChannel(output)
	if !found {
		return "", fmt.Errorf("%w: %q", errChannelNotFound, output)
	}

	value, open := <-channel.ch
	if !open {
		return Undefined, nil
	}

	return value, nil
}

func (p *pipeline) producerDone(outputIDs []string, remaining map[string]int, remainingMu *sync.Mutex) {
	remainingMu.Lock()
	defer remainingMu.Unlock()

	for _, channelID := range outputIDs {
		remaining[channelID]--
		if remaining[channelID] == 0 {
			if channel, found := p.getChannel(channelID); found {
				closeChannel(channel)
			}
		}
	}
}

func closeChannel(channel *channelState) {
	channel.mu.Lock()
	defer channel.mu.Unlock()

	if channel.closed {
		return
	}

	close(channel.ch)
	channel.closed = true
}

func (p *pipeline) closeAll() {
	p.mu.RLock()
	channels := make([]*channelState, 0, len(p.channels))

	for _, channel := range p.channels {
		channels = append(channels, channel)
	}
	p.mu.RUnlock()

	for _, channel := range channels {
		closeChannel(channel)
	}
}

func (p *pipeline) Run(ctx context.Context) error {
	if ctx == nil {
		return errNilContext
	}

	p.mu.Lock()
	if p.started {
		p.mu.Unlock()

		return errRunAlreadyCalled
	}

	p.started = true
	runCtx, cancel := context.WithCancel(ctx)
	p.runDone = runCtx.Done()
	p.runErr = runCtx.Err
	registeredHandlers := append([]handler(nil), p.handlers...)
	p.mu.Unlock()

	defer cancel()

	if ctx.Err() != nil {
		p.closeAll()

		return nil
	}

	remaining := make(map[string]int)

	for _, registeredHandler := range registeredHandlers {
		for _, channelID := range registeredHandler.outputs {
			remaining[channelID]++
		}
	}

	var remainingMu sync.Mutex

	var waitGroup sync.WaitGroup

	handlerErrors := make(chan error, len(registeredHandlers))

	p.startHandlers(runCtx, registeredHandlers, remaining, &remainingMu, &waitGroup, handlerErrors)

	return p.waitForHandlers(ctx, cancel, &waitGroup, handlerErrors)
}

func (p *pipeline) startHandlers(
	ctx context.Context,
	registeredHandlers []handler,
	remaining map[string]int,
	remainingMu *sync.Mutex,
	waitGroup *sync.WaitGroup,
	handlerErrors chan<- error,
) {
	for handlerIndex, registeredHandler := range registeredHandlers {
		waitGroup.Add(1)

		handlerRunner := func() {
			p.runHandler(ctx, handlerIndex, registeredHandler, remaining, remainingMu, waitGroup, handlerErrors)
		}
		go handlerRunner()
	}
}

func (p *pipeline) runHandler(
	ctx context.Context,
	handlerIndex int,
	registeredHandler handler,
	remaining map[string]int,
	remainingMu *sync.Mutex,
	waitGroup *sync.WaitGroup,
	handlerErrors chan<- error,
) {
	defer waitGroup.Done()

	handlerErr := runHandlerSafely(ctx, registeredHandler)

	p.producerDone(registeredHandler.outputs, remaining, remainingMu)

	if handlerErr != nil && ctx.Err() == nil {
		handlerErrors <- fmt.Errorf("%s handler %d: %w", registeredHandler.name, handlerIndex, handlerErr)
	}
}

func runHandlerSafely(ctx context.Context, registeredHandler handler) (handlerErr error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			handlerErr = fmt.Errorf("%w: %s handler panic: %v", errHandlerPanic, registeredHandler.name, recovered)
		}
	}()

	return registeredHandler.fn(ctx)
}

func (p *pipeline) waitForHandlers(
	ctx context.Context,
	cancel context.CancelFunc,
	waitGroup *sync.WaitGroup,
	handlerErrors <-chan error,
) error {
	select {
	case handlerErr := <-handlerErrors:
		cancel()
		waitGroup.Wait()
		p.closeAll()

		return handlerErr
	case <-ctx.Done():
		cancel()
		waitGroup.Wait()
		p.closeAll()

		return nil
	}
}
