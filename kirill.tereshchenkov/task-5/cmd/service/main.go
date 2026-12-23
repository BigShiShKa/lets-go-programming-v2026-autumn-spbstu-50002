package main

import (
	"context"
	"log"
	"time"

	"github.com/Ministrius/task-5/pkg/conveyer"
	"github.com/Ministrius/task-5/pkg/handlers"
)

const (
	pipelineBufferSize       = 8
	expectedOutputCount      = 2
	shutdownTimeoutInSeconds = 2
)

func main() {
	pipeline := conveyer.New(pipelineBufferSize)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")

	ctx, cancel := context.WithCancel(context.Background())
	runResult := make(chan error, 1)

	go func() {
		runResult <- pipeline.Run(ctx)
	}()

	for _, data := range []string{"first", "decorated: second"} {
		if err := pipeline.Send("input", data); err != nil {
			panic(err)
		}
	}

	for range expectedOutputCount {
		value, err := pipeline.Recv("decorated")
		if err != nil {
			panic(err)
		}

		log.Print(value)
	}

	cancel()
	select {
	case err := <-runResult:
		if err != nil {
			panic(err)
		}
	case <-time.After(time.Duration(shutdownTimeoutInSeconds) * time.Second):
		panic("pipeline did not stop")
	}
}
