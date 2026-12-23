package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return ErrAlreadyRun
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup

	errs := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(runCtx); err != nil {
				errs <- err

				cancel()
			}
		}()
	}

	<-runCtx.Done()

	close(c.stopping)
	workers.Wait()

	c.closeChannels()

	select {
	case err := <-errs:
		return fmt.Errorf("conveyer handler: %w", err)
	default:
		return nil
	}
}

func (c *Conveyer) closeChannels() {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}
