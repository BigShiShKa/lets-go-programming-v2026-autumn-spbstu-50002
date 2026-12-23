package conveyer

import (
	"context"
	"errors"
	"sync"
)

var errAlreadyRun = errors.New("conveyer already started")

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyRun
	}

	c.started = true
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		workers    sync.WaitGroup
		firstError sync.Once
		runErr     error
	)

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(runCtx); err != nil && runCtx.Err() == nil {
				firstError.Do(func() {
					runErr = err

					cancel()
				})
			}
		}()
	}

	<-runCtx.Done()

	c.mu.Lock()
	close(c.done)
	c.mu.Unlock()

	c.senders.Wait()
	workers.Wait()

	for _, ch := range c.channels {
		close(ch)
	}

	return runErr
}
