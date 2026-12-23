package handlers

import (
	"context"
)

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	for index := 0; ; index = (index + 1) % len(outputs) {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok || !send(ctx, outputs[index], data) {
				return nil
			}
		}
	}
}
