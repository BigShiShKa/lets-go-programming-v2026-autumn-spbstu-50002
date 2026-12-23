package conveyer_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Ministrius/task-5/pkg/conveyer"
	"github.com/Ministrius/task-5/pkg/handlers"
)

func TestPipelineDecoratorSendRecv(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(4)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- pipeline.Run(ctx)
	}()

	if err := pipeline.Send("input", "hello"); err != nil {
		t.Fatal(err)
	}

	got, err := pipeline.Recv("output")
	if err != nil {
		t.Fatal(err)
	}

	if got != "decorated: hello" {
		t.Fatalf("got %q", got)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not stop")
	}
}

func TestPipelineReturnsHandlerError(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(2)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- pipeline.Run(ctx)
	}()

	if err := pipeline.Send("input", "no decorator"); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "can't be decorated") {
			t.Fatalf("unexpected Run error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not return handler error")
	}

	value, err := pipeline.Recv("output")
	if err != nil {
		t.Fatal(err)
	}

	if value != conveyer.Undefined {
		t.Fatalf("got %q, want %q", value, conveyer.Undefined)
	}
}

func TestMissingChannel(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)
	if err := pipeline.Send("missing", "value"); err == nil || !strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("unexpected Send error: %v", err)
	}

	if _, err := pipeline.Recv("missing"); err == nil || !strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("unexpected Recv error: %v", err)
	}
}

func TestRecvReturnsUndefinedAfterChannelClosed(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- pipeline.Run(ctx)
	}()
	cancel()
	<-done

	got, err := pipeline.Recv("output")
	if err != nil {
		t.Fatal(err)
	}

	if got != conveyer.Undefined {
		t.Fatalf("got %q, want %q", got, conveyer.Undefined)
	}
}
