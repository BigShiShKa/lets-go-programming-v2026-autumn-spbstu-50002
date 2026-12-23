package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplex = "no multiplex"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var group sync.WaitGroup

	for _, input := range inputs {
		group.Add(1)

		go func(input chan string) {
			defer group.Done()

			forward(ctx, input, output)
		}(input)
	}

	group.Wait()

	return nil
}

func forward(ctx context.Context, input chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(data, noMultiplex) {
				continue
			}

			if !send(ctx, output, data) {
				return
			}
		}
	}
}
