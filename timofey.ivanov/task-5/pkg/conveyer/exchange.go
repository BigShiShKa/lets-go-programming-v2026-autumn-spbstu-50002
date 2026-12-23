package conveyer

func (c *Conveyer) Send(input string, data string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	channel, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}

	if c.closed {
		return errStopped
	}

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return errStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()
	channel, found := c.channels[output]
	c.mutex.RUnlock()

	if !found {
		return "", errChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return data, nil
}
