package handlers_test

import (
	"context"
	"testing"

	"github.com/r-mustafa-03/task-5/pkg/handlers"
)

func TestPrefixDecoratorFunc(t *testing.T) {
	t.Parallel()

	input := make(chan string, 2)
	output := make(chan string, 2)

	input <- "hello"
	input <- "decorated: world"
	close(input)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := handlers.PrefixDecoratorFunc(ctx, input, output); err != nil {
		t.Fatalf("PrefixDecoratorFunc() error = %v", err)
	}

	want := []string{"decorated: hello", "decorated: world"}

	for _, expected := range want {
		value := <-output
		if value != expected {
			t.Fatalf("decorated value = %q, want %q", value, expected)
		}
	}
}

func TestSeparatorFunc(t *testing.T) {
	t.Parallel()

	input := make(chan string, 3)
	outputA := make(chan string, 3)
	outputB := make(chan string, 3)

	input <- "first"
	input <- "second"
	input <- "third"
	close(input)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := handlers.SeparatorFunc(ctx, input, []chan string{outputA, outputB}); err != nil {
		t.Fatalf("SeparatorFunc() error = %v", err)
	}

	if value := <-outputA; value != "first" {
		t.Fatalf("first output = %q, want %q", value, "first")
	}

	if value := <-outputB; value != "second" {
		t.Fatalf("second output = %q, want %q", value, "second")
	}

	if value := <-outputA; value != "third" {
		t.Fatalf("third output = %q, want %q", value, "third")
	}
}
