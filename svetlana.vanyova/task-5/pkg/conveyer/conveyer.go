package conveyer

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

const undefined = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer stopped")
	errAlreadyRun   = errors.New("conveyer already started")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  atomic.Bool
	stopping chan struct{}
	sendMu   sync.RWMutex
}

func New(size int) *Conveyer {
	pipeline := new(Conveyer)
	pipeline.size = size
	pipeline.channels = make(map[string]chan string)
	pipeline.stopping = make(chan struct{})

	return pipeline
}

func (c *Conveyer) Send(input, data string) error {
	channel, ok := c.channels[input]
	if !ok {
		return ErrChanNotFound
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
		return "", ErrChanNotFound
	}

	value, open := <-channel
	if !open {
		return undefined, nil
	}

	return value, nil
}
