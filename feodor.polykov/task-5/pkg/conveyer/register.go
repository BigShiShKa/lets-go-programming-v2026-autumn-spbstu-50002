package conveyer

import "context"

func (f *Flow) RegisterDecorator(
	handlerFunc func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	inputChannel := f.ensureChan(input)
	outputChannel := f.ensureChan(output)

	f.runMu.Lock()
	f.tasks = append(f.tasks, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannel)
	})
	f.runMu.Unlock()
}

func (f *Flow) RegisterMultiplexer(
	handlerFunc func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inputChannels = append(inputChannels, f.ensureChan(name))
	}

	outputChannel := f.ensureChan(output)

	f.runMu.Lock()
	f.tasks = append(f.tasks, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannels, outputChannel)
	})
	f.runMu.Unlock()
}

func (f *Flow) RegisterSeparator(
	handlerFunc func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChannel := f.ensureChan(input)
	outputChannels := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outputChannels = append(outputChannels, f.ensureChan(name))
	}

	f.runMu.Lock()
	f.tasks = append(f.tasks, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannels)
	})
	f.runMu.Unlock()
}
