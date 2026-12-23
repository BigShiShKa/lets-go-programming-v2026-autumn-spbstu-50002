package main

import (
	"context"
	"log"

	"github.com/Dobriash113/task-5/pkg/conveyer"
	"github.com/Dobriash113/task-5/pkg/handlers"
)

const channelSize = 10

func main() {
	conv := conveyer.New(channelSize)

	conv.RegisterSeparator(handlers.SeparatorFunc, "input", []string{"left", "right"})
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "left", "left-decorated")
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "right", "right-decorated")
	conv.RegisterMultiplexer(
		handlers.MultiplexerFunc,
		[]string{"left-decorated", "right-decorated"},
		"output",
	)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- conv.Run(ctx)
	}()

	messages := []string{"first", "second", "no multiplexer", "third"}

	for _, message := range messages {
		if err := conv.Send("input", message); err != nil {
			log.Println(err)

			break
		}
	}

	for range len(messages) - 1 {
		data, err := conv.Recv("output")
		if err != nil {
			log.Println(err)

			break
		}

		log.Println(data)
	}

	cancel()

	if err := <-done; err != nil {
		log.Println(err)
	}
}
