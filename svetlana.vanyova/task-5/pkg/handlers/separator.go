package handlers

import (
	"context"
	"errors"
)

var errNoOutputs = errors.New("separator needs at least one output")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	for {
		for _, output := range outputs {
			value, ok := receive(ctx, input)
			if !ok {
				return nil
			}

			if !send(ctx, output, value) {
				return nil
			}
		}
	}
}
