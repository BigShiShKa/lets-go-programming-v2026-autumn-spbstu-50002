package handlers

import (
	"context"
	"errors"
	"strings"
)

const decoratedPrefix = "decorated: "

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(value, "no decorator") || strings.Contains(value, "nodecorator") {
				return errCannotDecorate
			}

			if !strings.HasPrefix(value, decoratedPrefix) {
				value = decoratedPrefix + value
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- value:
			}
		}
	}

	return nil
}
