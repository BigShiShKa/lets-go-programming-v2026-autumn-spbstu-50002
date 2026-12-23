package conveyer

import "context"

func (p *Pipeline) RegisterDecorator(
	handlerFunc func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	inputChannel := p.channel(input)
	outputChannel := p.channel(output)

	p.lifecycleMu.Lock()
	p.handlers = append(p.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannel)
	})
	p.lifecycleMu.Unlock()
}

func (p *Pipeline) RegisterMultiplexer(
	handlerFunc func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inputChannels = append(inputChannels, p.channel(name))
	}

	outputChannel := p.channel(output)

	p.lifecycleMu.Lock()
	p.handlers = append(p.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannels, outputChannel)
	})
	p.lifecycleMu.Unlock()
}

func (p *Pipeline) RegisterSeparator(
	handlerFunc func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChannel := p.channel(input)
	outputChannels := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outputChannels = append(outputChannels, p.channel(name))
	}

	p.lifecycleMu.Lock()
	p.handlers = append(p.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannels)
	})
	p.lifecycleMu.Unlock()
}
