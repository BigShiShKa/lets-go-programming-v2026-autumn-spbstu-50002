package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerMark = "no multiplexer"

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var waitGroup sync.WaitGroup

	waitGroup.Add(len(inputs))

	for _, input := range inputs {
		go func(source chan string) {
			defer waitGroup.Done()

			forward(ctx, source, output)
		}(input)
	}

	waitGroup.Wait()

	return nil
}

func forward(ctx context.Context, source chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, opened := <-source:
			if !opened {
				return
			}

			if strings.Contains(data, noMultiplexerMark) {
				continue
			}

			select {
			case output <- data:
			case <-ctx.Done():
				return
			}
		}
	}
}
