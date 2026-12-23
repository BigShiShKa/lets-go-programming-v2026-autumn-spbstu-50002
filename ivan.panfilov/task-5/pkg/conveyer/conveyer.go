package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyer interface {
	RegisterDecorator(
		handler func(ctx context.Context, input chan string, output chan string) error,
		input string, output string,
	)
	RegisterMultiplexer(
		handler func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string, output string,
	)
	RegisterSeparator(
		handler func(ctx context.Context, input chan string, outputs []chan string) error,
		input string, outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type conveyer struct {
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	size     int
	mu       sync.RWMutex
}

func New(size int) *conveyer {
	return &conveyer{
		channels: make(map[string]chan string),
		handlers: nil,
		size:     size,
		mu:       sync.RWMutex{},
	}
}

func (c *conveyer) getOrCreate(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *conveyer) get(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, isExists := c.channels[name]

	return channel, isExists
}

func (c *conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string, output string,
) {
	inputChan := c.getOrCreate(input)
	outChan := c.getOrCreate(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outChan)
	})
}

func (c *conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string, output string,
) {
	inputChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inputChans = append(inputChans, c.getOrCreate(name))
	}

	outChan := c.getOrCreate(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outChan)
	})
}

func (c *conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string, outputs []string,
) {
	inputChan := c.getOrCreate(input)
	outChans := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outChans = append(outChans, c.getOrCreate(name))
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outChans)
	})
}

func (c *conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	handlers := make([]func(ctx context.Context) error, len(c.handlers))
	copy(handlers, c.handlers)
	channels := make([]chan string, 0, len(c.channels))

	for _, ch := range c.channels {
		channels = append(channels, ch)
	}
	c.mu.RUnlock()

	errCh := make(chan error, len(handlers))

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(handlers))

	for _, handler := range handlers {
		go func(h func(ctx context.Context) error) {
			defer waitGroup.Done()
			errCh <- h(runCtx)
		}(handler)
	}

	go func() {
		waitGroup.Wait()
		close(errCh)
	}()

	var firstErr error

	select {
	case <-ctx.Done():
	case err := <-errCh:
		firstErr = err

		cancel()
	}

	cancel()
	waitGroup.Wait()

	for err := range errCh {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	for _, channel := range channels {
		close(channel)
	}

	return firstErr
}

func (c *conveyer) Send(input string, data string) error {
	channel, isExists := c.get(input)
	if !isExists {
		return ErrChanNotFound
	}

	channel <- data

	return nil
}

func (c *conveyer) Recv(output string) (string, error) {
	channel, isExists := c.get(output)
	if !isExists {
		return "", ErrChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return data, nil
}
