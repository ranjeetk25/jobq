	package main

	import (
		"context"
		"fmt"
		"os"
		"os/signal"

		"github.com/ranjeetk25/jobq/broker/redis"
		"github.com/ranjeetk25/jobq/queue"
		"github.com/ranjeetk25/jobq/worker"
	)

	func main() {
		broker := redis.New("localhost:6379","jobs")
		w := worker.New(broker)
		w.Register("greet", func(ctx context.Context, payload []byte) error {
			fmt.Println(string(payload))
			return nil
		})
		// ctx, cancel := context.WithCancel(context.Background())
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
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
		w.Start(ctx, 3)
	}
