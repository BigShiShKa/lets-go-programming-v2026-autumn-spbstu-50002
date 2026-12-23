package handlers_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Qw1sstzzz/task-5/pkg/handlers"
)

func TestPrefixDecoratorFunc(t *testing.T) {
	t.Parallel()

	input := make(chan string, 2)
	output := make(chan string, 2)

	input <- "hello"
	input <- "decorated: already"
	close(input)

	if err := handlers.PrefixDecoratorFunc(context.Background(), input, output); err != nil {
		t.Fatal(err)
	}

	if got := <-output; got != "decorated: hello" {
		t.Fatalf("got %q", got)
	}

	if got := <-output; got != "decorated: already" {
		t.Fatalf("got %q", got)
	}
}

func TestPrefixDecoratorRejectsInput(t *testing.T) {
	t.Parallel()

	input := make(chan string, 1)
	output := make(chan string, 1)

	input <- "please no decorator"
	close(input)

	err := handlers.PrefixDecoratorFunc(context.Background(), input, output)
	if !errors.Is(err, handlers.ErrCantBeDecorated) {
		t.Fatalf("expected ErrCantBeDecorated, got %v", err)
	}
}

func TestSeparatorFunc(t *testing.T) {
	t.Parallel()

	input := make(chan string, 4)
	first := make(chan string, 2)
	second := make(chan string, 2)

	for _, value := range []string{"one", "two", "three", "four"} {
		input <- value
	}

	close(input)

	if err := handlers.SeparatorFunc(context.Background(), input, []chan string{first, second}); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"one", "three"} {
		if got := <-first; got != want {
			t.Fatalf("first: got %q, want %q", got, want)
		}
	}

	for _, want := range []string{"two", "four"} {
		if got := <-second; got != want {
			t.Fatalf("second: got %q, want %q", got, want)
		}
	}
}

func TestSeparatorNoOutputs(t *testing.T) {
	t.Parallel()

	err := handlers.SeparatorFunc(context.Background(), make(chan string), nil)
	if !errors.Is(err, handlers.ErrNoOutputs) {
		t.Fatalf("expected ErrNoOutputs, got %v", err)
	}
}

func TestMultiplexerFiltersAndWaitsForAllInputs(t *testing.T) {
	t.Parallel()

	first := make(chan string, 2)
	second := make(chan string, 2)
	output := make(chan string, 3)

	first <- "one"
	first <- "no multiplexer"
	second <- "two"

	close(first)
	close(second)

	if err := handlers.MultiplexerFunc(context.Background(), []chan string{first, second}, output); err != nil {
		t.Fatal(err)
	}

	close(output)

	got := map[string]bool{}
	for value := range output {
		got[value] = true
	}

	if len(got) != 2 || !got["one"] || !got["two"] {
		t.Fatalf("unexpected output: %v", got)
	}
}

func TestHandlersStopOnContextCancel(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- handlers.PrefixDecoratorFunc(ctx, make(chan string), make(chan string))
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handler did not stop")
	}
}
