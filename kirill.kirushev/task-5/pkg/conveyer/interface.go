package conveyer

import "context"

type conveyer interface {
	RegisterDecorator(
		handlerFunc func(context.Context, chan string, chan string) error,
		input string,
		output string,
	)

	RegisterMultiplexer(
		handlerFunc func(context.Context, []chan string, chan string) error,
		inputs []string,
		output string,
	)

	RegisterSeparator(
		handlerFunc func(context.Context, chan string, []chan string) error,
		input string,
		outputs []string,
	)

	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

var _ conveyer = (*Pipeline)(nil)
