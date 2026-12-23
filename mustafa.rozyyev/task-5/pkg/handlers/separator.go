package handlers

import (
	"context"
	"errors"
)

var errNoOutputChannels = errors.New("no output channels")

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return errNoOutputChannels
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, open := <-input:
			if !open {
				return nil
			}

			output := outputs[index%len(outputs)]

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
				index++
			}
		}
	}
}
