package conveyer

import "fmt"

func (c *Conveyer) Send(input string, data string) error {
	channel, found := c.channels[input]

	if !found {
		return fmt.Errorf("%w: %q", ErrChanNotFound, input)
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.stopping:
		return ErrStopped
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-c.stopping:
		return ErrStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, found := c.channels[output]
	if !found {
		return "", fmt.Errorf("%w: %q", ErrChanNotFound, output)
	}

	value, open := <-channel
	if !open {
		return undefined, nil
	}

	return value, nil
}
