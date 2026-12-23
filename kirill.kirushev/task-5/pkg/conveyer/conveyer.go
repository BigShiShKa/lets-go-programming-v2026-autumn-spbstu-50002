package conveyer

import (
	"context"
	"sync"
)

type handlerRunner func(context.Context) error

type Pipeline struct {
	size     int
	channels map[string]chan string
	handlers []handlerRunner

	sendMu sync.RWMutex
	done   chan struct{}

	runMu   sync.Mutex
	started bool
}

func New(size int) *Pipeline {
	if size < 0 {
		size = 0
	}

	return &Pipeline{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		sendMu:   sync.RWMutex{},
		done:     make(chan struct{}),
		runMu:    sync.Mutex{},
		started:  false,
	}
}

func (p *Pipeline) getOrCreateChannel(name string) chan string {
	if channel, exists := p.channels[name]; exists {
		return channel
	}

	channel := make(chan string, p.size)
	p.channels[name] = channel

	return channel
}
