package handlers

import (
	"context"
	"errors"
	"reflect"
	"strings"
)

const (
	DecoratorPrefix = "decorated: "
	step            = 1
)

var ErrDecorator = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return ErrDecorator
			}

			if !strings.HasPrefix(data, DecoratorPrefix) {
				data = DecoratorPrefix + data
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	idx := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[idx] <- data:
			}

			idx = (idx + step) % len(outputs)
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	for {
		cases := make([]reflect.SelectCase, 0, len(inputs)+1)

		cases = append(cases, reflect.SelectCase{
			Dir:  reflect.SelectRecv,
			Chan: reflect.ValueOf(ctx.Done()),
			Send: reflect.Value{},
		})

		opened := 0

		for _, ch := range inputs {
			if ch != nil {
				cases = append(cases, reflect.SelectCase{
					Dir:  reflect.SelectRecv,
					Chan: reflect.ValueOf(ch),
					Send: reflect.Value{},
				})

				opened++
			}
		}

		if opened == 0 {
			return nil
		}

		idx, value, ok := reflect.Select(cases)
		if idx == 0 {
			return nil
		}

		if !ok {
			inputs[idx-1] = nil

			continue
		}

		data := value.String()
		if strings.Contains(data, "no multiplexer") {
			continue
		}

		select {
		case <-ctx.Done():
			return nil
		case output <- data:
		}
	}
}
