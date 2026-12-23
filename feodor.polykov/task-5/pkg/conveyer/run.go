package conveyer

import (
	"context"
	"sync"
)

func (f *Flow) Run(ctx context.Context) error {
	f.runMu.Lock()

	if f.running {
		f.runMu.Unlock()

		return errAlreadyRuns
	}

	f.running = true

	tasks := make([]taskFn, len(f.tasks))
	copy(tasks, f.tasks)

	f.runMu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 1)

	var waitGroup sync.WaitGroup

	for _, task := range tasks {
		waitGroup.Add(1)

		runTask := func(taskFunc taskFn) {
			defer waitGroup.Done()

			if err := taskFunc(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}

		taskRunner := runTask
		go taskRunner(task)
	}

	var resultErr error

	select {
	case <-ctx.Done():
	case resultErr = <-errCh:
	}

	cancel()
	close(f.stopCh)
	waitGroup.Wait()

	f.sendMu.Lock()
	for _, channel := range f.chans {
		close(channel)
	}
	f.sendMu.Unlock()

	return resultErr
}
