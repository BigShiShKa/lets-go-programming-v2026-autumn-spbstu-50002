package conveyer

import (
	"context"
	"sync"
)

type taskFn func(context.Context) error

type Flow struct {
	capSize int
	chans   map[string]chan string
	tasks   []taskFn

	sendMu  sync.RWMutex
	runMu   sync.Mutex
	running bool
	stopCh  chan struct{}
}

var _ conveyer = (*Flow)(nil)

func New(size int) *Flow {
	if size < 0 {
		size = 0
	}

	return &Flow{
		capSize: size,
		chans:   make(map[string]chan string),
		tasks:   nil,
		sendMu:  sync.RWMutex{},
		runMu:   sync.Mutex{},
		running: false,
		stopCh:  make(chan struct{}),
	}
}

func (f *Flow) ensureChan(name string) chan string {
	f.sendMu.Lock()
	defer f.sendMu.Unlock()

	if channel, exists := f.chans[name]; exists {
		return channel
	}

	channel := make(chan string, f.capSize)
	f.chans[name] = channel

	return channel
}
