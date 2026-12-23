package conveyer

import "fmt"

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.channels[input]
	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	select {
	case <-c.done:
		return ErrStopped
	default:
	}

	select {
	case <-c.done:
		return ErrStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}
