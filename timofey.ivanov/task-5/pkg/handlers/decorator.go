package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	prefix      = "decorated: "
	noDecorator = "no decorator"
)

var errCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, noDecorator) {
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
}
