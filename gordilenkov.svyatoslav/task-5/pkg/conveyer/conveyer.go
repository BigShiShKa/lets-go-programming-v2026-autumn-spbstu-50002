// Package conveyer connects named string channels with concurrent handlers.
package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	errChannelNotFound = errors.New("chan not found")
	errStopped         = errors.New("conveyer stopped")
)

// Conveyer stores channels and handlers registered before Run.
// A conveyer is run once; its channels are closed when Run returns.
type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	done     chan struct{}
	stopped  bool
	sends    sync.WaitGroup
}

// New creates a conveyer whose channels have the given buffer size.
func New(size int) *Conveyer {
	pipeline := new(Conveyer)
	pipeline.size = size
	pipeline.channels = make(map[string]chan string)
	pipeline.done = make(chan struct{})

	return pipeline
}

func (c *Conveyer) channel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

// RegisterDecorator connects one input channel to one output channel.
func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	inputChannel, outputChannel := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

// RegisterMultiplexer connects several input channels to one output channel.
func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannels := make([]chan string, len(inputs))

	for i, name := range inputs {
		inputChannels[i] = c.channel(name)
	}

	outputChannel := c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

// RegisterSeparator connects one input channel to several output channels.
func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	inputChannel := c.channel(input)
	outputChannels := make([]chan string, len(outputs))

	for i, name := range outputs {
		outputChannels[i] = c.channel(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

// Run blocks until the context is cancelled or a handler returns an error.
// It cancels and joins all handlers before closing the channels.
func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error, len(c.handlers))

	var workers sync.WaitGroup

	for _, handler := range c.handlers {
		workers.Add(1)

		go func(handler func(context.Context) error) {
			defer workers.Done()

			if err := handler(ctx); err != nil {
				failures <- err
			}
		}(handler)
	}

	var err error
	select {
	case <-ctx.Done():
	case err = <-failures:
	}
	cancel()
	c.mu.Lock()
	c.stopped = true
	close(c.done)
	c.mu.Unlock()
	workers.Wait()
	// Send may already be waiting on a channel. Unblock and join it too.
	c.sends.Wait()

	for _, channel := range c.channels {
		close(channel)
	}

	if err == nil {
		select {
		case err = <-failures:
		default:
		}
	}

	return err
}

// Send writes data to a registered channel, or returns an error after shutdown.
func (c *Conveyer) Send(input, data string) error {
	c.mu.Lock()
	inputChannel, ok := c.channels[input]

	if !ok {
		c.mu.Unlock()

		return fmt.Errorf("%w: %s", errChannelNotFound, input)
	}

	if c.stopped {
		c.mu.Unlock()

		return errStopped
	}

	c.sends.Add(1)
	c.mu.Unlock()

	defer c.sends.Done()
	select {
	case <-c.done:
		return errStopped
	case inputChannel <- data:
		return nil
	}
}

// Recv reads a channel, returning "undefined" after it is closed and drained.
func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, ok := c.channels[output]
	c.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("%w: %s", errChannelNotFound, output)
	}

	value, open := <-channel

	if !open {
		return "undefined", nil
	}

	return value, nil
}
