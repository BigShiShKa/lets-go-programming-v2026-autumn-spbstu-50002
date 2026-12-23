package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errChanClosed   = errors.New("chan closed")
)

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	tasks    []func(ctx context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		tasks:    make([]func(ctx context.Context) error, 0),
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, found := c.channels[name]
	if !found {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) get(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, found := c.channels[name]

	return channel, found
}

func (c *Conveyer) addTask(task func(ctx context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, task)
}

func (c *Conveyer) snapshotTasks() []func(ctx context.Context) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	tasks := make([]func(ctx context.Context) error, len(c.tasks))
	copy(tasks, c.tasks)

	return tasks
}

func (c *Conveyer) Run(ctx context.Context) error {
	tasks := c.snapshotTasks()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(tasks))

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(tasks))

	for _, task := range tasks {
		go func(work func(ctx context.Context) error) {
			defer waitGroup.Done()

			err := work(runCtx)
			if err != nil {
				errCh <- err
			}
		}(task)
	}

	var result error

	select {
	case <-ctx.Done():
	case result = <-errCh:
	}

	cancel()
	waitGroup.Wait()
	c.closeAll()

	return result
}

func (c *Conveyer) closeAll() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) Send(input string, data string) (err error) {
	channel, found := c.get(input)
	if !found {
		return errChanNotFound
	}

	defer func() {
		if recover() != nil {
			err = errChanClosed
		}
	}()

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, found := c.get(output)
	if !found {
		return "", errChanNotFound
	}

	data, opened := <-channel
	if !opened {
		return undefined, nil
	}

	return data, nil
}
