package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return ErrAlreadyStarted
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errs := make(chan error, len(c.handlers))

	var waitGroup sync.WaitGroup

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			if err := handler(ctx); err != nil {
				errs <- err
			}
		}()
	}

	var runErr error

	select {
	case <-ctx.Done():
	case runErr = <-errs:
	}

	cancel()
	close(c.done)
	waitGroup.Wait()
	c.closeAll()

	if runErr != nil {
		return fmt.Errorf("run conveyer: %w", runErr)
	}

	return nil
}

func (c *Conveyer) closeAll() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}
