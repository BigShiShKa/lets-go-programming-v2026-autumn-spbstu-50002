package conveyer_test

import (
	"context"
	"testing"
	"time"

	"github.com/Ziptor/task-5/pkg/conveyer"
	"github.com/Ziptor/task-5/pkg/handlers"
	"github.com/stretchr/testify/require"
)

func TestCancel(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(0)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	result := make(chan error, 1)
	go func() {
		result <- pipeline.Run(ctx)
	}()

	require.NoError(t, pipeline.Send("in", "hello"))
	cancel()
	require.NoError(t, <-result)
	require.ErrorIs(t, pipeline.Send("in", "late"), conveyer.ErrStopped)

	value, err := pipeline.Recv("out")
	require.NoError(t, err)
	require.Equal(t, "undefined", value)
}

func TestDecorationError(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")
	require.NoError(t, pipeline.Send("in", "no decorator"))

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	require.ErrorIs(t, pipeline.Run(ctx), handlers.ErrDecoration)
}
