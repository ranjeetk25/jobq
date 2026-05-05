package main

import (
	"context"
	"fmt"
	"time"

	"github.com/ranjeetk25/jobq/broker/memory"
	"github.com/ranjeetk25/jobq/queue"
	"github.com/ranjeetk25/jobq/worker"
)

func main() {
	broker := memory.New(10)
	w := worker.New(broker)
	w.Register("greet", func(ctx context.Context, payload []byte) error {
		fmt.Println(string(payload))
		return nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	go w.Start(ctx, 3)
	messages := []string{"hello world", "hello ranjeet", "hello kumar"}
	for _, msg := range messages {
		err := broker.Enqueue(ctx, queue.Job{
			Type:    "greet",
			Payload: []byte(msg),
		})
		if err != nil {
			fmt.Println("enqueue failed:", err)
		}
	}
	time.Sleep(2 * time.Second)
	cancel()
}
