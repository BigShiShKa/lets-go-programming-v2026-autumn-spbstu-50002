package conveyer

import "errors"

var (
	errNoChannel   = errors.New("chan not found")
	errRunStopped  = errors.New("conveyer is stopped")
	errAlreadyRuns = errors.New("conveyer already started")
)

func (f *Flow) Send(input string, data string) error {
	f.sendMu.RLock()
	defer f.sendMu.RUnlock()

	inputChannel, exists := f.chans[input]
	if !exists {
		return errNoChannel
	}

	select {
	case <-f.stopCh:
		return errRunStopped
	default:
	}

	select {
	case <-f.stopCh:
		return errRunStopped
	case inputChannel <- data:
		return nil
	}
}

func (f *Flow) Recv(output string) (string, error) {
	f.sendMu.RLock()
	outputChannel, exists := f.chans[output]
	f.sendMu.RUnlock()

	if !exists {
		return "", errNoChannel
	}

	value, ok := <-outputChannel
	if !ok {
		return "undefined", nil
	}

	return value, nil
}
