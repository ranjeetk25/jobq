package worker

import (
	"context"
	"fmt"
	"sync"

	"github.com/ranjeetk25/jobq/queue"
)

type Worker struct {
	broker   queue.Broker
	handlers map[string]queue.Handler
}

func New(b queue.Broker) *Worker {
	return &Worker{
		broker:   b,
		handlers: make(map[string]queue.Handler),
	}
}

func (w *Worker) Register(jobType string, h queue.Handler) {
	w.handlers[jobType] = h
}

func (w *Worker) Start(ctx context.Context, concurrency int) error {
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				delivery, err := w.broker.Dequeue(ctx)
				if err != nil {
					 fmt.Println("worker exiting:", err)
					return
				}
				handler, exists := w.handlers[delivery.Job.Type]
				if !exists {
					delivery.Nack()
					continue
				}
				err = handler(ctx, delivery.Job.Payload)
				if err != nil {
					delivery.Nack()
				} else {
					delivery.Ack()
				}
			}
		}()
	}
	wg.Wait()
	return nil
}
