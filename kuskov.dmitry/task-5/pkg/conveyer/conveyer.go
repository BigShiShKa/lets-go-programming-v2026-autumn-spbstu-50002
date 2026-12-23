package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrNotFound = errors.New("chan not found")
	ErrStopped  = errors.New("conveyer stopped")
)

const Undefined = "undefined"

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	done     chan struct{}
	sendMu   sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
		handlers: nil,
		sendMu:   sync.RWMutex{},
	}
}

func (c *Conveyer) channel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) group(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input, output string,
) {
	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error { return fn(ctx, in, out) })
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	in, out := c.group(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error { return fn(ctx, in, out) })
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	in, out := c.channel(input), c.group(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error { return fn(ctx, in, out) })
}

// Run starts the registered handlers once. Only the conveyer closes channels.
func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup

	failures := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(ctx); err != nil {
				failures <- err
			}
		}()
	}

	var err error
	select {
	case <-ctx.Done():
	case err = <-failures:
	}
	cancel()
	close(c.done)
	workers.Wait()

	// Wake blocked senders before taking the exclusive lock.
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}

	return err
}

func (c *Conveyer) Send(input, data string) error {
	channel, ok := c.channels[input]
	if !ok {
		return ErrNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()
	select {
	case <-c.done:
		return ErrStopped
	default:
	}
	select {
	case <-c.done:
		return ErrStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.channels[output]
	if !exists {
		return "", ErrNotFound
	}

	data, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return data, nil
}
