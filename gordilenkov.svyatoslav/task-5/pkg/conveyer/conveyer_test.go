package conveyer_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BigShiShKa/task-5/pkg/conveyer"
	"github.com/BigShiShKa/task-5/pkg/handlers"
)

const undefined = "undefined"

var errHandlerFailed = errors.New("handler failed")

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

func receive(t *testing.T, pipeline interface {
	Recv(name string) (string, error)
}, name string,
) string {
	t.Helper()

	type result struct {
		value string
		err   error
	}

	done := make(chan result, 1)

	go func() { value, err := pipeline.Recv(name); done <- result{value, err} }()
	select {
	case got := <-done:
		if got.err != nil {
			t.Fatal(got.err)
		}

		return got.value
	case <-time.After(time.Second):
		t.Fatalf("Recv(%q) blocked", name)

		return ""
	}
}

func TestUnknownChannel(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(2)
	if err := pipeline.Send("missing", "value"); err == nil || !strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("Send error: %v", err)
	}

	if _, err := pipeline.Recv("missing"); err == nil || !strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("Recv error: %v", err)
	}
}

func TestPipelineUsesAllRegistrationTypes(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(8)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "output")

	for _, value := range []string{"first", "second", "decorated: third"} {
		if err := pipeline.Send("input", value); err != nil {
			t.Fatal(err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	done := make(chan error, 1)

	go func() { done <- pipeline.Run(ctx) }()

	values := make(map[string]int)

	for range 3 {
		values[receive(t, pipeline, "output")]++
	}

	for _, want := range []string{"decorated: first", "decorated: second", "decorated: third"} {
		if values[want] != 1 {
			t.Errorf("missing or duplicate %q in %v", want, values)
		}
	}

	cancel()

	if err := waitRun(t, done); err != nil {
		t.Fatal(err)
	}

	if got := receive(t, pipeline, "output"); got != undefined {
		t.Fatalf("closed output: %q", got)
	}
}

func TestRunWaitsForCancellationAfterHandlersReturn(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)
	finished := make(chan struct{})

	pipeline.RegisterDecorator(func(context.Context, chan string, chan string) error {
		close(finished)

		return nil
	}, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	done := make(chan error, 1)

	go func() { done <- pipeline.Run(ctx) }()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("handler did not start")
	}
	select {
	case err := <-done:
		t.Fatalf("Run returned before cancellation: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	cancel()

	if err := waitRun(t, done); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"input", "output"} {
		if got := receive(t, pipeline, name); got != undefined {
			t.Fatalf("%s: %q", name, got)
		}
	}
}

func TestHandlerErrorCancelsAndJoinsOtherHandlers(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)
	started := make(chan struct{})
	want := errHandlerFailed

	pipeline.RegisterDecorator(func(context.Context, chan string, chan string) error {
		<-started

		return want
	}, "input", "failed")
	pipeline.RegisterDecorator(func(ctx context.Context, input, output chan string) error {
		close(started)
		<-ctx.Done()
		output <- "finished before close"

		return nil
	}, "other", "output")

	done := make(chan error, 1)

	go func() { done <- pipeline.Run(context.Background()) }()

	if err := waitRun(t, done); !errors.Is(err, want) {
		t.Fatalf("Run error: %v", err)
	}

	if got := receive(t, pipeline, "output"); got != "finished before close" {
		t.Fatalf("output: %q", got)
	}

	if got := receive(t, pipeline, "output"); got != undefined {
		t.Fatalf("closed output: %q", got)
	}
}

func TestCancellationUnblocksConcurrentSends(t *testing.T) {
	t.Parallel()

	for range 30 {
		pipeline := conveyer.New(0)
		started := make(chan struct{})

		pipeline.RegisterDecorator(func(ctx context.Context, input, output chan string) error {
			close(started)
			<-ctx.Done()

			return nil
		}, "input", "output")

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)

		go func() { done <- pipeline.Run(ctx) }()
		select {
		case <-started:
		case <-time.After(time.Second):
			cancel()
			t.Fatal("handler did not start")
		}

		var senders sync.WaitGroup

		for range 8 {
			senders.Add(1)

			go func() {
				defer senders.Done()

				if err := pipeline.Send("input", "value"); err == nil {
					t.Error("send unexpectedly succeeded without receiver")
				}
			}()
		}

		cancel()

		if err := waitRun(t, done); err != nil {
			t.Fatal(err)
		}

		allSent := make(chan struct{})

		go func() { senders.Wait(); close(allSent) }()
		select {
		case <-allSent:
		case <-time.After(time.Second):
			t.Fatal("Send did not unblock")
		}

		if err := pipeline.Send("input", "late"); err == nil {
			t.Fatal("send after shutdown succeeded")
		}
	}
}
