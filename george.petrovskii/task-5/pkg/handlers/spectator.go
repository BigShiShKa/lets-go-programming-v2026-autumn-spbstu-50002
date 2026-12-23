package handlers

import (
	"context"
	"errors"
)

var ErrNoOutputs = errors.New("separator needs at least one output")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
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
