package conveyer

import (
	"context"
	"sync"
)

func (p *Pipeline) Run(ctx context.Context) error {
	p.runningMu.Lock()

	if p.running {
		p.runningMu.Unlock()

		return errAlreadyStarted
	}

	p.running = true
	p.runningMu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error, 1)
	var waitGroup sync.WaitGroup

	p.lifecycleMu.RLock()
	handlers := append([]handler(nil), p.handlers...)
	p.lifecycleMu.RUnlock()

	for _, handlerFunc := range handlers {
		waitGroup.Add(1)

		go func(work handler) {
			defer waitGroup.Done()

			if err := work(runCtx); err != nil {
				select {
				case failures <- err:
				default:
				}
			}
		}(handlerFunc)
	}

	var result error

	select {
	case <-ctx.Done():
		result = nil
	case result = <-failures:
	}

	cancel()

	p.lifecycleMu.Lock()
	close(p.stopped)
	p.lifecycleMu.Unlock()

	waitGroup.Wait()

	p.lifecycleMu.Lock()

	for _, channel := range p.channels {
		close(channel)
	}

	p.lifecycleMu.Unlock()

	return result
}
