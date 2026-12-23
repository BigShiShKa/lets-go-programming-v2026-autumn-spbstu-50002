package main

import (
	"context"
	"log"

	"github.com/feodorpol2006-crypto/task-5/pkg/conveyer"
	"github.com/feodorpol2006-crypto/task-5/pkg/handlers"
)

func main() {
	const chanBufSize = 8

	pipe := conveyer.New(chanBufSize)
	pipe.RegisterDecorator(
		handlers.PrefixDecoratorFunc,
		"input",
		"result",
	)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- pipe.Run(ctx)
	}()

	items := []string{
		"hello",
		"world",
		"decorated: again",
	}

	for _, item := range items {
		if err := pipe.Send("input", item); err != nil {
			log.Fatal(err)
		}
	}

	for range items {
		val, err := pipe.Recv("result")
		if err != nil {
			log.Fatal(err)
		}

		log.Print(val)
	}

	cancel()
	<-done
}
