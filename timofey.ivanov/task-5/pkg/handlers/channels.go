package handlers

import (
	"context"
)

func send(ctx context.Context, output chan string, data string) bool {
	select {
	case output <- data:
		return true
	case <-ctx.Done():
		return false
	}
}
