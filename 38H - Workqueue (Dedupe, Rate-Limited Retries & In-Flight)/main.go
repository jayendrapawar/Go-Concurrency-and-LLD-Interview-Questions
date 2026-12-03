// Package workqueue implements a deduplicating, rate-limited workqueue.
// Add during processing marks a key dirty; Done then requeues it once.
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Deduplication: Same key should not be queued multiple times.
// Dirty tracking: If a key is added while processing, queue it again after Done().
// Processing tracking: Prevent simultaneous processing of the same key.
// Rate limiting: Retry with exponential backoff.
// Graceful shutdown: Stop accepting new work.



type Queue struct {
	mu         sync.Mutex
	items      []string
	dirty      map[string]bool
	processing map[string]bool
	retries    map[string]int
	notify     chan struct{}
	closed     bool

	base time.Duration
	max  time.Duration
}

func NewQueue(base, max time.Duration) *Queue {
	if base <= 0 || max < base {
		panic("invalid retry durations")
	}

	return &Queue{
		dirty:      make(map[string]bool),
		processing: make(map[string]bool),
		retries:    make(map[string]int),
		notify:     make(chan struct{}, 1),
		base:       base,
		max:        max,
	}
}

func (q *Queue) signal() {
	select {
	case q.notify <- struct{}{}:
	default:
	}
}

// Add deduplicates keys.
func (q *Queue) Add(key string) {
	if key == "" {
		return
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	if q.closed || q.dirty[key] {
		return
	}

	q.dirty[key] = true

	if !q.processing[key] {
		q.items = append(q.items, key)
		q.signal()
	}
}

// Get retrieves the next key.
func (q *Queue) Get(ctx context.Context) (string, error) {
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		q.mu.Lock()

		if q.closed {
			q.mu.Unlock()
			return "", fmt.Errorf("queue shut down")
		}

		if len(q.items) > 0 {
			key := q.items[0]
			q.items[0] = ""
			q.items = q.items[1:]

			delete(q.dirty, key)
			q.processing[key] = true

			q.mu.Unlock()
			return key, nil
		}

		q.mu.Unlock()

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-q.notify:
		}
	}
}

// Done finishes processing and requeues dirty keys.
func (q *Queue) Done(key string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	delete(q.processing, key)

	if q.dirty[key] && !q.closed {
		q.items = append(q.items, key)
		q.signal()
	}
}

// When calculates exponential backoff.
func (q *Queue) When(key string) time.Duration {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.retries[key]++

	delay := q.base

	for i := 1; i < q.retries[key] && delay < q.max; i++ {
		if delay > q.max/2 {
			delay = q.max
			break
		}
		delay *= 2
	}

	return delay
}

// AddRateLimited schedules a retry.
func (q *Queue) AddRateLimited(key string) {
	delay := q.When(key)

	time.AfterFunc(delay, func() {
		q.Add(key)
	})
}

// Forget clears retry history.
func (q *Queue) Forget(key string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	delete(q.retries, key)
}

// NumRequeues returns retry count.
func (q *Queue) NumRequeues(key string) int {
	q.mu.Lock()
	defer q.mu.Unlock()

	return q.retries[key]
}

// Shutdown stops accepting new work.
func (q *Queue) Shutdown() {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.closed = true
	q.items = nil
	q.dirty = make(map[string]bool)
	q.signal()
}

// Worker processes queue items.
func Worker(ctx context.Context, id int, q *Queue) {
	for {
		key, err := q.Get(ctx)
		if err != nil {
			return
		}

		fmt.Printf("Worker %d processing %s\n", id, key)

		// Simulate processing.
		time.Sleep(500 * time.Millisecond)

		// Simulate failure.
		if key == "user-1" && q.NumRequeues(key) < 2 {
			fmt.Println("Failed:", key)

			q.Done(key)
			q.AddRateLimited(key)
			continue
		}

		fmt.Println("Completed:", key)

		q.Forget(key)
		q.Done(key)
	}
}

func main() {
	q := NewQueue(1*time.Second, 8*time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start workers.
	for i := 1; i <= 3; i++ {
		go Worker(ctx, i, q)
	}

	// Add jobs.
	q.Add("user-1")
	q.Add("user-2")
	q.Add("user-1") // Duplicate ignored.
	q.Add("user-3")

	// Allow processing and retries.
	time.Sleep(8 * time.Second)

	fmt.Println("Shutting down queue...")
	q.Shutdown()

	cancel()

	time.Sleep(500 * time.Millisecond)
	fmt.Println("Shutdown complete")
}
