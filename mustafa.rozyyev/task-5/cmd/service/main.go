package main

import (
	"context"
	"log"

	"github.com/r-mustafa-03/task-5/pkg/conveyer"
	"github.com/r-mustafa-03/task-5/pkg/handlers"
)

func main() {
	const channelBufferSize = 4

	pipeline := conveyer.New(channelBufferSize)

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)

	go func() {
		runDone <- pipeline.Run(ctx)
	}()

	for _, value := range []string{"hello", "world", "again"} {
		if err := pipeline.Send("input", value); err != nil {
			log.Fatal(err)
		}
	}

	for range 3 {
		value, err := pipeline.Recv("decorated")
		if err != nil {
			log.Fatal(err)
		}

		log.Print(value)
	}

	cancel()

	if err := <-runDone; err != nil {
		log.Fatal(err)
	}
}
