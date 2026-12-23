package handlers

import (
	"context"
	"errors"
	"strings"
)

const prefix = "decorated: "

var errCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(data, "no decorator") {
			return errCantBeDecorated
		}

		if !strings.HasPrefix(data, prefix) {
			data = prefix + data
		}

		if !send(ctx, output, data) {
			return nil
		}
	}
}
