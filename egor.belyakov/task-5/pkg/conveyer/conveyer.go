package conveyer

import (
	"context"
	"sync"
)

type Conveyer struct {
	mu       sync.Mutex
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	done     chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	conveyer := new(Conveyer)
	conveyer.size = size
	conveyer.channels = make(map[string]chan string)
	conveyer.done = make(chan struct{})

	return conveyer
}
