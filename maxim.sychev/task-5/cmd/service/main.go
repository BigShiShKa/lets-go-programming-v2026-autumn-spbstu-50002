package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/u_name/task-5/pkg/conveyer"
	"github.com/u_name/task-5/pkg/handlers"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pipeline := conveyer.New(1)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	done := make(chan error, 1)

	go func() { done <- pipeline.Run(ctx) }()

	if err := pipeline.Send("input", "hello"); err != nil {
		cancel()
		<-done

		return fmt.Errorf("send input: %w", err)
	}

	result, err := pipeline.Recv("output")

	cancel()

	runErr := <-done

	if err != nil {
		return fmt.Errorf("receive output: %w", err)
	}

	if runErr != nil {
		return fmt.Errorf("run conveyer: %w", runErr)
	}

	if _, err := fmt.Fprintln(os.Stdout, result); err != nil {
		return fmt.Errorf("write output: %w", err)
	}

	return nil
}
