package queue

import (
	"context"
	"time"
)

type RetryInfo struct {
    MaxAttempts  int           `json:"max_attempts"`
	AttemptCount int           `json:"attempt_count"`
	RetryBackoff time.Duration `json:"retry_backoff"`
}

type Job struct {
	ID  string `json:"id"`
	Type string `json:"type"`
	Payload   []byte        `json:"payload"`
	CreatedAt time.Time     `json:"created_at"`
	Retry     RetryInfo     `json:"retry"`
	Timeout   time.Duration `json:"timeout"`
}

type Handler func(context.Context, []byte) error

type Broker interface {
	Enqueue (ctx context.Context, job Job) error
	Dequeue(ctx context.Context) (Delivery, error)
}

type Delivery struct {
    Job Job
    Ack func() error
	Nack func() error
}