package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Dadnsall/task-5/pkg/conveyer"
	"github.com/Dadnsall/task-5/pkg/handlers"
)

const channelSize = 2

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pipeline := conveyer.New(channelSize)
	branches := []string{"left", "right"}
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "input", branches)
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, branches, "merged")
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "merged", "output")

	done := make(chan error, 1)
	go func() {
		done <- pipeline.Run(ctx)
	}()

	values := []string{"one", "two", "three"}
	for _, value := range values {
		if err := pipeline.Send("input", value); err != nil {
			return fmt.Errorf("send example value: %w", err)
		}
	}

	for range values {
		value, err := pipeline.Recv("output")
		if err != nil {
			return fmt.Errorf("read example output: %w", err)
		}

		if _, err := fmt.Fprintln(os.Stdout, value); err != nil {
			return fmt.Errorf("print example output: %w", err)
		}
	}

	cancel()

	return <-done
}
