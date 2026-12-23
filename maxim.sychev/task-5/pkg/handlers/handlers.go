package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const prefix = "decorated: "

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return errCannotDecorate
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

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if !send(ctx, outputs[index], data) {
				return nil
			}

			index = (index + 1) % len(outputs)
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	for _, input := range inputs {
		workers.Add(1)

		go func(in chan string) {
			defer workers.Done()
			forward(ctx, in, output)
		}(input)
	}

	workers.Wait()

	return nil
}

func forward(ctx context.Context, input, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(data, "no multiplexer") {
				continue
			}

			if !send(ctx, output, data) {
				return
			}
		}
	}
}

func send(ctx context.Context, output chan string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}
