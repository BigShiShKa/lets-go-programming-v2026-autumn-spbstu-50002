package handlers

import (
	"context"
	"reflect"
	"strings"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	cases := make([]reflect.SelectCase, 1, len(inputs)+1)
	cases[0] = reflect.SelectCase{
		Dir:  reflect.SelectRecv,
		Chan: reflect.ValueOf(ctx.Done()),
		Send: reflect.Value{},
	}

	for _, input := range inputs {
		cases = append(cases, reflect.SelectCase{
			Dir:  reflect.SelectRecv,
			Chan: reflect.ValueOf(input),
			Send: reflect.Value{},
		})
	}

	for len(cases) > 1 && ctx.Err() == nil {
		index, received, open := reflect.Select(cases)
		if index == 0 {
			return nil
		}

		if !open {
			last := len(cases) - 1
			cases[index] = cases[last]
			cases = cases[:last]

			continue
		}

		value := received.String()
		if strings.Contains(value, "no multiplexer") || strings.Contains(value, "nomultiplexer") {
			continue
		}

		select {
		case <-ctx.Done():
			return nil
		case output <- value:
		}
	}

	return nil
}
