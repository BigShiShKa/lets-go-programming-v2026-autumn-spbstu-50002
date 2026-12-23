package conveyer

import (
	"context"
	"sync"
)

func (p *Pipeline) Run(ctx context.Context) error {
	if !p.beginRun() {
		return errAlreadyStarted
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error, 1)

	var waitGroup sync.WaitGroup

	p.lifecycleMu.RLock()
	handlers := append([]handler(nil), p.handlers...)
	p.lifecycleMu.RUnlock()

	p.startHandlers(runCtx, handlers, failures, &waitGroup)
	result := p.awaitResult(ctx, failures)

	cancel()
	close(p.stopped)
	waitGroup.Wait()
	p.closeChannels()

	return result
}

func (p *Pipeline) beginRun() bool {
	p.runningMu.Lock()
	defer p.runningMu.Unlock()

	if p.running {
		return false
	}

	p.running = true

	return true
}

func (p *Pipeline) startHandlers(
	ctx context.Context,
	handlers []handler,
	failures chan<- error,
	waitGroup *sync.WaitGroup,
) {
	for _, handlerFunc := range handlers {
		waitGroup.Add(1)

		go runHandler(ctx, handlerFunc, failures, waitGroup)
	}
}

func runHandler(
	ctx context.Context,
	handlerFunc handler,
	failures chan<- error,
	waitGroup *sync.WaitGroup,
) {
	defer waitGroup.Done()

	if err := handlerFunc(ctx); err != nil {
		select {
		case failures <- err:
		default:
		}
	}
}

func (p *Pipeline) awaitResult(ctx context.Context, failures <-chan error) error {
	select {
	case <-ctx.Done():
		return nil
	case err := <-failures:
		return err
	}
}

func (p *Pipeline) closeChannels() {
	p.sendMu.Lock()
	defer p.sendMu.Unlock()

	p.lifecycleMu.RLock()
	defer p.lifecycleMu.RUnlock()

	for _, channel := range p.channels {
		close(channel)
	}
}
