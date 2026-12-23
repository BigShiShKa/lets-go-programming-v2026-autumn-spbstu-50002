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

func consume(ctx context.Context, input chan string, process func(string) error) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if err := process(data); err != nil {
				return err
			}
		}
	}
}

func send(ctx context.Context, output chan string, data string) {
	select {
	case <-ctx.Done():
	case output <- data:
	}
}

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	const prefix = "decorated: "

	return consume(ctx, input, func(data string) error {
		if strings.Contains(data, "no decorator") {
			return ErrDecoration
		}

		if !strings.HasPrefix(data, prefix) {
			data = prefix + data
		}

		send(ctx, output, data)

		return nil
	})
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	next := 0

	return consume(ctx, input, func(data string) error {
		send(ctx, outputs[next], data)
		next = (next + 1) % len(outputs)

		return nil
	})
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup
	for _, input := range inputs {
		workers.Add(1)

		go func() {
			defer workers.Done()

			_ = consume(ctx, input, func(data string) error {
				if !strings.Contains(data, "no multiplexer") {
					send(ctx, output, data)
				}

				return nil
			})
		}()
	}

	workers.Wait()

	return nil
}
