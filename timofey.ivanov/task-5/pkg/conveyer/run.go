package conveyer

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func (c *Conveyer) Run(ctx context.Context) error {
	defer c.stop()

	group, groupCtx := errgroup.WithContext(ctx)

	c.mutex.RLock()

	for _, handle := range c.handlers {
		group.Go(func(handle handler) func() error {
			return func() error {
				return handle(groupCtx)
			}
		}(handle))
	}

	c.mutex.RUnlock()

	group.Go(func() error {
		<-groupCtx.Done()

		return nil
	})

	if err := group.Wait(); err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	return nil
}

func (c *Conveyer) stop() {
	close(c.done)

	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.closed = true

	for _, channel := range c.channels {
		close(channel)
	}
}
