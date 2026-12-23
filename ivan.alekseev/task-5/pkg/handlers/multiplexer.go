package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	workers.Add(len(inputs))

	for _, input := range inputs {
		go func() {
			defer workers.Done()
			forward(ctx, input, output)
		}()
	}

	workers.Wait()

	return nil
}

func forward(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		data, ok := receive(ctx, input)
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
