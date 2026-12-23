package conveyer

import (
	"context"
	"errors"
	"sync"
)

var errAlreadyStarted = errors.New("pipeline already started")

func (p *Pipeline) Run(ctx context.Context) error {
	p.runMu.Lock()

	if p.started {
		p.runMu.Unlock()

		return errAlreadyStarted
	}

	p.started = true
	p.runMu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 1)

	var waitGroup sync.WaitGroup

	for _, handler := range p.handlers {
		waitGroup.Add(1)

		go func(run handlerRunner) {
			defer waitGroup.Done()

			if err := run(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(handler)
	}

	var resultErr error

	select {
	case <-ctx.Done():
		resultErr = nil
	case resultErr = <-errCh:
	}

	cancel()
	close(p.done)

	waitGroup.Wait()

	p.sendMu.Lock()

	for _, channel := range p.channels {
		close(channel)
	}

	p.sendMu.Unlock()

	return resultErr
}
