package conveyer_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Qw1sstzzz/task-5/pkg/conveyer"
	"github.com/Qw1sstzzz/task-5/pkg/handlers"
)

func runAsync(ctx context.Context, c *conveyer.Conveyer) <-chan error {
	done := make(chan error, 1)

	go func() {
		done <- c.Run(ctx)
	}()

	return done
}

func waitRun(t *testing.T, done <-chan error) error {
	t.Helper()

	select {
	case err := <-done:
		return err
	case <-time.After(time.Second):
		t.Fatal("Run did not stop")

		return nil
	}
}

func TestSendRecv(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(4)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())
	done := runAsync(ctx, pipeline)

	if err := pipeline.Send("input", "hello"); err != nil {
		t.Fatal(err)
	}

	got, err := pipeline.Recv("output")
	if err != nil || got != "decorated: hello" {
		t.Fatalf("got %q, err %v", got, err)
	}

	cancel()

	if err := waitRun(t, done); err != nil {
		t.Fatal(err)
	}
}

func TestMissingChannel(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)

	if err := pipeline.Send("missing", "x"); !errors.Is(err, conveyer.ErrChanNotFound) {
		t.Fatalf("Send: %v", err)
	}

	if _, err := pipeline.Recv("missing"); !errors.Is(err, conveyer.ErrChanNotFound) {
		t.Fatalf("Recv: %v", err)
	}
}

func TestHandlerErrorStopsRun(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(2)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	done := runAsync(context.Background(), pipeline)

	if err := pipeline.Send("input", "no decorator"); err != nil {
		t.Fatal(err)
	}

	if err := waitRun(t, done); !errors.Is(err, handlers.ErrCantBeDecorated) {
		t.Fatalf("unexpected Run error: %v", err)
	}

	got, err := pipeline.Recv("output")
	if err != nil || got != "undefined" {
		t.Fatalf("got %q, err %v", got, err)
	}
}

func TestRecvUndefinedAfterStop(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())
	done := runAsync(ctx, pipeline)

	cancel()

	if err := waitRun(t, done); err != nil {
		t.Fatal(err)
	}

	got, err := pipeline.Recv("output")
	if err != nil || got != "undefined" {
		t.Fatalf("got %q, err %v", got, err)
	}
}

func TestSendAfterStop(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())
	done := runAsync(ctx, pipeline)

	cancel()

	if err := waitRun(t, done); err != nil {
		t.Fatal(err)
	}

	if err := pipeline.Send("input", "late"); !errors.Is(err, conveyer.ErrStopped) {
		t.Fatalf("expected ErrStopped, got %v", err)
	}
}

func TestRunTwice(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)

	ctx, cancel := context.WithCancel(context.Background())
	done := runAsync(ctx, pipeline)

	cancel()

	if err := waitRun(t, done); err != nil {
		t.Fatal(err)
	}

	if err := pipeline.Run(context.Background()); !errors.Is(err, conveyer.ErrAlreadyRun) {
		t.Fatalf("expected ErrAlreadyRun, got %v", err)
	}
}
