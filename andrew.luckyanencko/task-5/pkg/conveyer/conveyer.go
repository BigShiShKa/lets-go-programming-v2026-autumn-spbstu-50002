package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

var (
	ErrNotFound = errors.New("chan not found")
	ErrStopped  = errors.New("conveyer stopped")
)

type Conveyer struct {
	channels map[string]chan string
	stages   []func(context.Context) error
	size     int
	done     chan struct{}
	mu       sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		channels: make(map[string]chan string),
		stages:   nil,
		size:     size,
		done:     make(chan struct{}),
		mu:       sync.RWMutex{},
	}
}

func (c *Conveyer) get(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) getAll(names []string) []chan string {
	result := make([]chan string, len(names))
	for i, name := range names {
		result[i] = c.get(name)
	}

	return result
}

func (c *Conveyer) RegisterDecorator(
	handle func(context.Context, chan string, chan string) error,
	input, output string,
) {
	in, out := c.get(input), c.get(output)
	c.stages = append(c.stages, func(ctx context.Context) error {
		return handle(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handle func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	in, out := c.get(input), c.getAll(outputs)
	c.stages = append(c.stages, func(ctx context.Context) error {
		return handle(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handle func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	in, out := c.getAll(inputs), c.get(output)
	c.stages = append(c.stages, func(ctx context.Context) error {
		return handle(ctx, in, out)
	})
}

// Run starts all stages after registration. Each conveyer runs once.
func (c *Conveyer) Run(ctx context.Context) error {
	group, ctx := errgroup.WithContext(ctx)
	for _, stage := range c.stages {
		group.Go(func() error {
			return stage(ctx)
		})
	}

	err := group.Wait()

	close(c.done)

	// Let blocked senders exit before closing the channels.
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}

	if err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	return nil
}

func (c *Conveyer) Send(name, data string) error {
	channel, ok := c.channels[name]
	if !ok {
		return ErrNotFound
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	select {
	case <-c.done:
		return ErrStopped
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return ErrStopped
	}
}

func (c *Conveyer) Recv(name string) (string, error) {
	channel, ok := c.channels[name]
	if !ok {
		return "", ErrNotFound
	}

	data, open := <-channel
	if !open {
		return "undefined", nil
	}

	return data, nil
}
