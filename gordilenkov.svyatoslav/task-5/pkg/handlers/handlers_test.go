package handlers_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/BigShiShKa/task-5/pkg/handlers"
)

func waitHandler(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(time.Second):
		t.Fatal("handler did not stop")

		return nil
	}
}

func TestPrefixDecorator(t *testing.T) {
	t.Parallel()

	input := make(chan string, 3)
	output := make(chan string, 3)
	input <- "value"
	input <- "decorated: ready"
	input <- "has decorated: inside"
	close(input)

	done := make(chan error, 1)

	go func() { done <- handlers.PrefixDecoratorFunc(context.Background(), input, output) }()

	if err := waitHandler(t, done); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"decorated: value", "decorated: ready", "decorated: has decorated: inside"} {
		select {
		case got := <-output:
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		default:
			t.Fatal("missing decorated value")
		}
	}
}

func TestPrefixDecoratorRejectsForbiddenSubstring(t *testing.T) {
	t.Parallel()

	input := make(chan string, 1)
	input <- "value no decorator suffix"

	done := make(chan error, 1)

	go func() { done <- handlers.PrefixDecoratorFunc(context.Background(), input, make(chan string)) }()

	if err := waitHandler(t, done); err == nil || !strings.Contains(err.Error(), "can't be decorated") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSeparatorRoundRobin(t *testing.T) {
	t.Parallel()

	input := make(chan string, 5)
	for _, value := range []string{"one", "two", "three", "four", "five"} {
		input <- value
	}

	close(input)

	outputs := []chan string{make(chan string, 3), make(chan string, 3)}
	done := make(chan error, 1)

	go func() { done <- handlers.SeparatorFunc(context.Background(), input, outputs) }()

	if err := waitHandler(t, done); err != nil {
		t.Fatal(err)
	}

	for index, values := range [][]string{{"one", "three", "five"}, {"two", "four"}} {
		for _, want := range values {
			select {
			case got := <-outputs[index]:
				if got != want {
					t.Errorf("output %d: got %q, want %q", index, got, want)
				}
			default:
				t.Fatalf("missing value on output %d", index)
			}
		}
	}
}

func TestMultiplexerContinuesAfterOneInputCloses(t *testing.T) {
	t.Parallel()

	inputs := []chan string{make(chan string), make(chan string, 3)}
	close(inputs[0])
	inputs[1] <- "one"
	inputs[1] <- "prefix no multiplexer suffix"
	inputs[1] <- "two"
	close(inputs[1])

	output := make(chan string, 3)
	done := make(chan error, 1)

	go func() { done <- handlers.MultiplexerFunc(context.Background(), inputs, output) }()

	if err := waitHandler(t, done); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"one", "two"} {
		select {
		case got := <-output:
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		default:
			t.Fatal("missing multiplexed value")
		}
	}

	if len(output) != 0 {
		t.Fatal("multiplexer did not filter value")
	}
}

func TestHandlersCancelBlockedInputAndOutput(t *testing.T) {
	t.Parallel()

	handlerFunctions := map[string]func(context.Context, chan string, chan string) error{
		"decorator": handlers.PrefixDecoratorFunc,
		"separator": func(ctx context.Context, input, output chan string) error {
			return handlers.SeparatorFunc(ctx, input, []chan string{output})
		},
		"multiplexer": func(ctx context.Context, input, output chan string) error {
			return handlers.MultiplexerFunc(ctx, []chan string{input}, output)
		},
	}
	for name, handler := range handlerFunctions {
		for _, blockedOutput := range []bool{false, true} {
			t.Run(name+"/"+map[bool]string{false: "input", true: "output"}[blockedOutput], func(t *testing.T) {
				t.Parallel()

				ctx, cancel := context.WithCancel(context.Background())

				defer cancel()

				input := make(chan string)

				done := make(chan error, 1)

				go func() { done <- handler(ctx, input, make(chan string)) }()

				if blockedOutput {
					select {
					case input <- "value":
					case <-time.After(time.Second):
						t.Fatal("handler did not receive input")
					}
				}

				cancel()

				if err := waitHandler(t, done); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
