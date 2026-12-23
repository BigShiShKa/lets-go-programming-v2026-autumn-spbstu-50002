package conveyer

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errStopped      = errors.New("conveyer stopped")
	errAlreadyRun   = errors.New("conveyer already started")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	stages   []func(context.Context) error
	started  atomic.Bool
	done     chan struct{}
	sendMu   sync.RWMutex
}

func New(size int) *Conveyer {
	c := new(Conveyer)
	c.size = size
	c.channels = make(map[string]chan string)
	c.done = make(chan struct{})

	return c
}

func (c *Conveyer) Send(name, data string) error {
	channel, ok := c.channels[name]
	if !ok {
		return errChanNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.done:
		return errStopped
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return errStopped
	}
}

func (c *Conveyer) Recv(name string) (string, error) {
	channel, ok := c.channels[name]
	if !ok {
		return "", errChanNotFound
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}
