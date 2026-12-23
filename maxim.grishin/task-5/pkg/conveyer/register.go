package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handler func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	inChan := c.getOrCreate(input)
	outChan := c.getOrCreate(output)

	c.addTask(func(ctx context.Context) error {
		return handler(ctx, inChan, outChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	inChans := make([]chan string, len(inputs))

	for idx, name := range inputs {
		inChans[idx] = c.getOrCreate(name)
	}

	outChan := c.getOrCreate(output)

	c.addTask(func(ctx context.Context) error {
		return handler(ctx, inChans, outChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	inChan := c.getOrCreate(input)
	outChans := make([]chan string, len(outputs))

	for idx, name := range outputs {
		outChans[idx] = c.getOrCreate(name)
	}

	c.addTask(func(ctx context.Context) error {
		return handler(ctx, inChan, outChans)
	})
}
