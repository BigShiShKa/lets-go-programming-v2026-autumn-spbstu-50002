package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var (
	ErrDecoration = errors.New("can't be decorated")
	ErrNoOutputs  = errors.New("no output channels")
)

func receive(ctx context.Context, input chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case value, ok := <-input:
		return value, ok
	}
}

func send(ctx context.Context, output chan string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	const prefix = "decorated: "

	for {
		value, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(value, "no decorator") {
			return ErrDecoration
		}

		if !strings.HasPrefix(value, prefix) {
			value = prefix + value
		}

		if !send(ctx, output, value) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	for i := 0; ; i = (i + 1) % len(outputs) {
		value, ok := receive(ctx, input)
		if !ok || !send(ctx, outputs[i], value) {
			return nil
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	workers.Add(len(inputs))

	for _, input := range inputs {
		go func() {
			defer workers.Done()

			for {
				value, ok := receive(ctx, input)
				if !ok {
					return
				}

				if strings.Contains(value, "no multiplexer") {
					continue
				}

				if !send(ctx, output, value) {
					return
				}
			}
		}()
	}

	workers.Wait()

	return nil
}
