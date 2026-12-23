// Package handlers contains string processing functions for a conveyer.
package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var errCannotDecorate = errors.New("can't be decorated")

// PrefixDecoratorFunc adds a prefix once and rejects forbidden values.
func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(value, "no decorator") {
				return fmt.Errorf("%q %w", value, errCannotDecorate)
			}

			if !strings.HasPrefix(value, "decorated: ") {
				value = "decorated: " + value
			}
			select {
			case <-ctx.Done():
				return nil
			case output <- value:
			}
		}
	}
}

// SeparatorFunc sends consecutive values to outputs in round-robin order.
func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	next := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}
			select {
			case <-ctx.Done():
				return nil
			case outputs[next] <- value:
				next = (next + 1) % len(outputs)
			}
		}
	}
}

// MultiplexerFunc merges inputs, filtering values containing "no multiplexer".
func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup
	for _, input := range inputs {
		workers.Add(1)

		go func(input chan string) {
			defer workers.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case value, ok := <-input:
					if !ok {
						return
					}

					if strings.Contains(value, "no multiplexer") {
						continue
					}
					select {
					case <-ctx.Done():
						return
					case output <- value:
					}
				}
			}
		}(input)
	}

	workers.Wait()

	return nil
}
