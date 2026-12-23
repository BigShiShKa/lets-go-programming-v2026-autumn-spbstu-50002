package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"timofey.ivanov/task-5/pkg/conveyer"
	"timofey.ivanov/task-5/pkg/handlers"
)

const (
	channelSize = 10
	workTime    = time.Second
)

func main() {
	pipeline := conveyer.New(channelSize)

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"first", "second"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"first", "second"}, "output")

	for _, data := range []string{"apple", "banana", "no multiplexer", "cherry"} {
		if err := pipeline.Send("input", data); err != nil {
			log.Fatalf("send: %v", err)
		}
	}

	if err := run(pipeline); err != nil {
		log.Fatal(err)
	}
}

func run(pipeline *conveyer.Conveyer) error {
	ctx, cancel := context.WithTimeout(context.Background(), workTime)
	defer cancel()

	if err := pipeline.Run(ctx); err != nil {
		return fmt.Errorf("run: %w", err)
	}

	for {
		data, err := pipeline.Recv("output")
		if err != nil {
			return fmt.Errorf("receive: %w", err)
		}

		if _, err := fmt.Fprintln(os.Stdout, data); err != nil {
			return fmt.Errorf("print: %w", err)
		}

		if data == "undefined" {
			return nil
		}
	}
}
