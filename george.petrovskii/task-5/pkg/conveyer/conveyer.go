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
	ErrAlreadyRun   = errors.New("conveyer already started")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error

	started  atomic.Bool
	stopping chan struct{}
	sendMu   sync.RWMutex
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		started:  atomic.Bool{},
		stopping: make(chan struct{}),
		sendMu:   sync.RWMutex{},
	}
}
