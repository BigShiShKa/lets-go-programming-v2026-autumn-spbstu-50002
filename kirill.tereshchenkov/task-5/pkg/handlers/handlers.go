package handlers

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
)

const prefix = "decorated: "

var (
	errCannotDecorate = errors.New("can't be decorated")
	errNoOutput       = errors.New("separator requires at least one output channel")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("prefix decorator: %w", ctx.Err())
		case data, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return fmt.Errorf("%w: input contains %q", errCannotDecorate, "no decorator")
			}

			if !strings.HasPrefix(data, prefix) {
				data = prefix + data
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("prefix decorator: %w", ctx.Err())
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutput
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("separator: %w", ctx.Err())
		case data, open := <-input:
			if !open {
				return nil
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("separator: %w", ctx.Err())
			case outputs[index] <- data:
				index = (index + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	cases := make([]reflect.SelectCase, len(inputs)+1)
	cases[0] = reflect.SelectCase{
		Dir:  reflect.SelectRecv,
		Chan: reflect.ValueOf(ctx.Done()),
		Send: reflect.Value{},
	}

	for index, input := range inputs {
		cases[index+1] = reflect.SelectCase{
			Dir:  reflect.SelectRecv,
			Chan: reflect.ValueOf(input),
			Send: reflect.Value{},
		}
	}

	openInputs := len(inputs)
	for openInputs > 0 {
		chosen, value, open := reflect.Select(cases)
		if chosen == 0 {
			return fmt.Errorf("multiplexer: %w", ctx.Err())
		}

		if !open {
			cases[chosen].Chan = reflect.ValueOf((chan string)(nil))
			openInputs--

			continue
		}

		data := value.String()
		if strings.Contains(data, "no multiplexer") {
			continue
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("multiplexer: %w", ctx.Err())
		case output <- data:
		}
	}

	return nil
}
