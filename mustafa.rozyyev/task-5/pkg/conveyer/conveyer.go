package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errChannelNotFound = errors.New("chan not found")
	errPipelineStopped = errors.New("pipeline stopped")
	errAlreadyStarted  = errors.New("pipeline already started")
)

type handler func(context.Context) error

type Pipeline struct {
	bufferSize int
	channels   map[string]chan string
	handlers   []handler

	lifecycleMu sync.RWMutex
	sendMu      sync.RWMutex
	runningMu   sync.Mutex
	running     bool
	stopped     chan struct{}
}

func New(size int) *Pipeline {
	if size < 0 {
		size = 0
	}

	return &Pipeline{
		bufferSize:  size,
		channels:    make(map[string]chan string),
		handlers:    nil,
		lifecycleMu: sync.RWMutex{},
		sendMu:      sync.RWMutex{},
		runningMu:   sync.Mutex{},
		running:     false,
		stopped:     make(chan struct{}),
	}
}

type conveyer interface {
	RegisterDecorator(
		handlerFunc func(context.Context, chan string, chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		handlerFunc func(context.Context, []chan string, chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		handlerFunc func(context.Context, chan string, []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

var _ conveyer = (*Pipeline)(nil)

func (p *Pipeline) channel(name string) chan string {
	p.lifecycleMu.Lock()
	defer p.lifecycleMu.Unlock()

	channel, exists := p.channels[name]
	if exists {
		return channel
	}

	channel = make(chan string, p.bufferSize)
	p.channels[name] = channel

	return channel
}
