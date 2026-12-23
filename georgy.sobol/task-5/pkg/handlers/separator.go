package handlers

import (
	"context"
	"errors"
)

var errNoChannels = errors.New("separator needs at least one output")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoChannels
	}

	outputIndex := 0

	for {
		value, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if !send(ctx, outputs[outputIndex], value) {
			return nil
		}

		outputIndex = (outputIndex + 1) % len(outputs)
	}
}
