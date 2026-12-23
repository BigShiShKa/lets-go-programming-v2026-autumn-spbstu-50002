package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputCh := c.getOrCreate(input)
	outputCh := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputCh, outputCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChs := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inputChs = append(inputChs, c.getOrCreate(name))
	}

	outputCh := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChs, outputCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputCh := c.getOrCreate(input)

	outputChs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outputChs = append(outputChs, c.getOrCreate(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputCh, outputChs)
	})
}
