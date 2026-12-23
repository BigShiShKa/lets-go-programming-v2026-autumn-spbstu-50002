package conveyer

func (p *Pipeline) Send(input string, data string) error {
	p.lifecycleMu.RLock()
	inputChannel, exists := p.channels[input]
	p.lifecycleMu.RUnlock()

	if !exists {
		return errChannelNotFound
	}

	p.sendMu.RLock()
	defer p.sendMu.RUnlock()

	select {
	case <-p.stopped:
		return errPipelineStopped
	default:
	}

	select {
	case <-p.stopped:
		return errPipelineStopped
	case inputChannel <- data:
		return nil
	}
}

func (p *Pipeline) Recv(output string) (string, error) {
	p.lifecycleMu.RLock()
	outputChannel, exists := p.channels[output]
	p.lifecycleMu.RUnlock()

	if !exists {
		return "", errChannelNotFound
	}

	data, open := <-outputChannel
	if !open {
		return "undefined", nil
	}

	return data, nil
}
