package handlers

import (
	"context"
	"errors"
)

var errNoOutputs = errors.New("separator requires at least one output")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[next] <- value:
				next = (next + 1) % len(outputs)
			}
		}
	}

	return nil
}
