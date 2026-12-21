package conveyer

func (p *Pipeline) Send(input string, data string) error {
	p.lifecycleMu.RLock()
	inputChannel, exists := p.channels[input]

	if !exists {
		p.lifecycleMu.RUnlock()

		return errChannelNotFound
	}

	select {
	case <-p.stopped:
		p.lifecycleMu.RUnlock()

		return errPipelineStopped
	default:
	}

	select {
	case <-p.stopped:
		p.lifecycleMu.RUnlock()

		return errPipelineStopped
	case inputChannel <- data:
		p.lifecycleMu.RUnlock()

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
