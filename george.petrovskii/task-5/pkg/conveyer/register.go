package conveyer

import "context"

func (c *Conveyer) channel(name string) chan string {
	existing, found := c.channels[name]
	if !found {
		existing = make(chan string, c.size)
		c.channels[name] = existing
	}

	return existing
}

func (c *Conveyer) channelList(names []string) []chan string {
	chans := make([]chan string, len(names))

	for i, name := range names {
		chans[i] = c.channel(name)
	}

	return chans
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in, out := c.channel(input), c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins, out := c.channelList(inputs), c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in, outs := c.channel(input), c.channelList(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, outs)
	})
}
