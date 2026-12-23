package handlers

import (
	"context"
	"errors"
	"strings"
)

const prefix = "decorated: "

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		value, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(value, "no decorator") {
			return ErrCantBeDecorated
		}

		if !strings.HasPrefix(value, prefix) {
			value = prefix + value
		}

		if !send(ctx, output, value) {
			return nil
		}
	}
}
