package conveyer

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return errAlreadyRun
	}

	group, workerCtx := errgroup.WithContext(ctx)
	for _, stage := range c.stages {
		group.Go(func() error {
			return stage(workerCtx)
		})
	}

	err := group.Wait()

	c.stop()

	if err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	return nil
}

func (c *Conveyer) stop() {
	close(c.done)

	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	for _, ch := range c.channels {
		close(ch)
	}
}
