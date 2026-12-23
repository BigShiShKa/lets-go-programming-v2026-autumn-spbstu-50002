package conveyer_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"timofey.ivanov/task-5/pkg/conveyer"
	"timofey.ivanov/task-5/pkg/handlers"
)

func TestConveyerPipeline(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	require.NoError(t, pipeline.Send("input", "value"))
	require.NoError(t, pipeline.Run(ctx))

	data, err := pipeline.Recv("output")
	require.NoError(t, err)
	require.Equal(t, "decorated: value", data)

	data, err = pipeline.Recv("output")
	require.NoError(t, err)
	require.Equal(t, "undefined", data)

	require.Error(t, pipeline.Send("input", "late"))
}
