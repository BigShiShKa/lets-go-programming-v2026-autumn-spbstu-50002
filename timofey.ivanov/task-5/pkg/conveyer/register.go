package conveyer

import (
	"context"
)

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	ins := c.getOrCreateAll(inputs)
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	in := c.getOrCreate(input)
	outs := c.getOrCreateAll(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, outs)
	})
}

func (c *Conveyer) getOrCreate(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) getOrCreateAll(names []string) []chan string {
	channels := make([]chan string, 0, len(names))

	for _, name := range names {
		channels = append(channels, c.getOrCreate(name))
	}

	return channels
}
