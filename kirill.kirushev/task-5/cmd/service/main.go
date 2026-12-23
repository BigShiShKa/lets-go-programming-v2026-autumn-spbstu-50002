package main

import (
	"context"
	"log"

	"github.com/qwwwf/task-5/pkg/conveyer"
	"github.com/qwwwf/task-5/pkg/handlers"
)

func main() {
	const channelBufferSize = 8

	pipeline := conveyer.New(channelBufferSize)

	pipeline.RegisterDecorator(
		handlers.PrefixDecoratorFunc,
		"input",
		"result",
	)

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)

	go func() {
		runDone <- pipeline.Run(ctx)
	}()

	for _, value := range []string{
		"hello",
		"world",
		"decorated: again",
	} {
		if err := pipeline.Send("input", value); err != nil {
			log.Fatal(err)
		}
	}

	for range 3 {
		value, err := pipeline.Recv("result")
		if err != nil {
			log.Fatal(err)
		}

		log.Print(value)
	}

	cancel()
	<-runDone
}
