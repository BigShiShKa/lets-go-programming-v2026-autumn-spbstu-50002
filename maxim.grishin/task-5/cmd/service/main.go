package main

import (
	"context"
	"log"

	"github.com/ssealzz/task-5/pkg/conveyer"
	"github.com/ssealzz/task-5/pkg/handlers"
)

const chanSize = 10

func start(pipe *conveyer.Conveyer) (context.CancelFunc, <-chan error) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- pipe.Run(ctx)
	}()

	return cancel, done
}

func send(pipe *conveyer.Conveyer, name string, data string) {
	err := pipe.Send(name, data)
	if err != nil {
		log.Printf("  send %s: %v", name, err)
	}
}

func recv(pipe *conveyer.Conveyer, name string) {
	data, err := pipe.Recv(name)
	log.Printf("  recv %s: %q err=%v", name, data, err)
}

func testDecorator() {
	log.Println("decorator:")

	pipe := conveyer.New(chanSize)
	pipe.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")

	cancel, done := start(pipe)

	send(pipe, "in", "hello")
	send(pipe, "in", "decorated: world")
	recv(pipe, "out")
	recv(pipe, "out")
	send(pipe, "in", "no decorator here")

	log.Printf("  run error: %v", <-done)
	cancel()
}

func testMultiplexer() {
	log.Println("multiplexer:")

	pipe := conveyer.New(chanSize)
	pipe.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"in1", "in2"}, "out")

	cancel, done := start(pipe)

	send(pipe, "in1", "a")
	send(pipe, "in2", "no multiplexer b")
	send(pipe, "in2", "c")
	recv(pipe, "out")
	recv(pipe, "out")

	cancel()
	log.Printf("  run error: %v", <-done)
	recv(pipe, "out")
}

func testSeparator() {
	log.Println("separator:")

	pipe := conveyer.New(chanSize)
	pipe.RegisterSeparator(handlers.SeparatorFunc, "in", []string{"out1", "out2"})

	cancel, done := start(pipe)

	send(pipe, "in", "1")
	send(pipe, "in", "2")
	send(pipe, "in", "3")
	recv(pipe, "out1")
	recv(pipe, "out2")
	recv(pipe, "out1")

	cancel()
	log.Printf("  run error: %v", <-done)
}

func testUnknownChan() {
	log.Println("unknown chan:")

	pipe := conveyer.New(1)

	send(pipe, "missing", "x")
	recv(pipe, "missing")
}

func main() {
	testDecorator()
	testMultiplexer()
	testSeparator()
	testUnknownChan()
}
