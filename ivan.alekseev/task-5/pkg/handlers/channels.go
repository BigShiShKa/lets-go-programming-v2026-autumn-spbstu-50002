package handlers

import "context"

func receive(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case data, ok := <-input:
		return data, ok
	case <-ctx.Done():
		return "", false
	}
}

func send(ctx context.Context, output chan<- string, data string) bool {
	select {
	case output <- data:
		return true
	case <-ctx.Done():
		return false
	}
}
