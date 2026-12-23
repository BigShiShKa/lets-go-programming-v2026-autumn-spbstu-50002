package conveyer_test

import (
	"context"
	"testing"

	"github.com/r-mustafa-03/task-5/pkg/conveyer"
)

func TestSendToUnknownChannel(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(2)
	if err := pipeline.Send("missing", "value"); err == nil {
		t.Fatal("Send() error = nil, want unknown channel error")
	}
}

func TestRecvFromUnknownChannel(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(2)
	if _, err := pipeline.Recv("missing"); err == nil {
		t.Fatal("Recv() error = nil, want unknown channel error")
	}
}

func TestDecoratorRoundTrip(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(4)
	pipeline.RegisterDecorator(
		func(ctx context.Context, input chan string, output chan string) error {
			for {
				select {
				case <-ctx.Done():
					return nil
				case value, open := <-input:
					if !open {
						return nil
					}

					output <- "wrapped:" + value
				}
			}
		},
		"in",
		"out",
	)

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)

	go func() {
		runDone <- pipeline.Run(ctx)
	}()

	if err := pipeline.Send("in", "data"); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	value, err := pipeline.Recv("out")
	if err != nil {
		t.Fatalf("Recv() error = %v", err)
	}

	if value != "wrapped:data" {
		t.Fatalf("Recv() = %q, want %q", value, "wrapped:data")
	}

	cancel()

	if err := <-runDone; err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}
