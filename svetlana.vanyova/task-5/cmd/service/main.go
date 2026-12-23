package main

import (
	"context"
	"fmt"
	"log"

	"github.com/KarKar07/task-5/pkg/conveyer"
	"github.com/KarKar07/task-5/pkg/handlers"
	"golang.org/x/sync/errgroup"
)

func main() {
	pipeline := conveyer.New(0)
	branches := []string{"left", "right"}

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", branches)
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, branches, "out")

	ctx, cancel := context.WithCancel(context.Background())

	var group errgroup.Group

	group.Go(func() error {
		return pipeline.Run(ctx)
	})
	group.Go(func() error {
		defer cancel()

		if err := pipeline.Send("in", "hello"); err != nil {
			return fmt.Errorf("send message: %w", err)
		}

		value, err := pipeline.Recv("out")
		if err != nil {
			return fmt.Errorf("receive message: %w", err)
		}

		log.Print(value)

		return nil
	})

	if err := group.Wait(); err != nil {
		log.Fatal(err)
	}
}
