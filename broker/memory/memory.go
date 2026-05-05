package memory

import (
	"context"

	"github.com/ranjeetk25/jobq/queue"
)

type  memoryBroker struct {
	ch chan queue.Job
}

func New(size int) *memoryBroker {
	ch := make(chan queue.Job, size)
	return &memoryBroker{
		ch:ch,
	}
}

func (m *memoryBroker) Enqueue(ctx context.Context, job queue.Job) error {
	select {
		case m.ch <- job:
			return nil
		case <-ctx.Done():
			return ctx.Err()
	}
}

func (m *memoryBroker) Dequeue(ctx context.Context) (queue.Delivery, error) {
	select {
	case job:= <- m.ch:
		return queue.Delivery{
			Job: job,
			Ack:  func() error { return nil },
			Nack: func() error { return nil },
		}, nil
	case <- ctx.Done():
		return queue.Delivery{}, ctx.Err()
	}
}