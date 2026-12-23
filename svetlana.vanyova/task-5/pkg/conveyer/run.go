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

	workers, workerCtx := errgroup.WithContext(ctx)
	for _, handler := range c.handlers {
		workers.Go(func() error {
			return handler(workerCtx)
		})
	}

	<-workerCtx.Done()
	close(c.stopping)

	err := workers.Wait()

	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	for _, ch := range c.channels {
		close(ch)
	}

	if err != nil {
		return fmt.Errorf("conveyer handler: %w", err)
	}

	return nil
}
