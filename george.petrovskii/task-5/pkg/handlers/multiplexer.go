package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	readers.Add(len(inputs))

	for _, input := range inputs {
		go func(in <-chan string) {
			defer readers.Done()

			forward(ctx, in, output)
		}(input)
	}

	readers.Wait()

	return nil
}

func forward(ctx context.Context, input <-chan string, output chan<- string) {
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
}
