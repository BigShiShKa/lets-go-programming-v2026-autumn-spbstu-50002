package handlers_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Ministrius/task-5/pkg/handlers"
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
	if err == nil || !strings.Contains(err.Error(), "can't be decorated") {
		t.Fatalf("expected decorator error, got %v", err)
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

	for _, expected := range []string{"one", "three"} {
		if got := <-first; got != expected {
			t.Fatalf("first output: got %q, want %q", got, expected)
		}
	}

	for _, expected := range []string{"two", "four"} {
		if got := <-second; got != expected {
			t.Fatalf("second output: got %q, want %q", got, expected)
		}
	}
}

func TestMultiplexerFuncFiltersAndWaitsForAllInputs(t *testing.T) {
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

	got := map[string]bool{<-output: true, <-output: true}
	if !got["one"] || !got["two"] {
		t.Fatalf("unexpected output: %v", got)
	}
}

func TestHandlersStopOnContextCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())

	input := make(chan string)
	output := make(chan string)

	done := make(chan error, 1)
	go func() {
		done <- handlers.PrefixDecoratorFunc(ctx, input, output)
	}()
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected context cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("handler did not stop")
	}
}
