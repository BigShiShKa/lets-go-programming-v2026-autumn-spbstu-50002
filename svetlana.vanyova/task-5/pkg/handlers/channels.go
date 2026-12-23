package handlers

import "context"

func receive(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case value, open := <-input:
		return value, open
	case <-ctx.Done():
		return "", false
	}
}

func send(ctx context.Context, output chan<- string, value string) bool {
	select {
	case output <- value:
		return true
	case <-ctx.Done():
		return false
	}
}
