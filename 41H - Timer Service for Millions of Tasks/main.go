package main

import (
	"container/heap"
	"fmt"
	"sync"
	"time"
)

// Data structures: Min heap + timer IDs + worker pool.
// - Heap root always contains the earliest deadline.
// - Timer scheduler waits until the earliest deadline.
// - Due callbacks go to worker goroutines.
// - Callbacks must not block the timer scheduler.
// Complexity: Insert O(log n), remove O(log n), inspect next timer O(1).


type TimerTask struct {
	ID       int
	Deadline time.Time
	Callback func()
}

type TimerHeap []TimerTask

func (h TimerHeap) Len() int {
	return len(h)
}

func (h TimerHeap) Less(i, j int) bool {
	return h[i].Deadline.Before(h[j].Deadline)
}

func (h TimerHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *TimerHeap) Push(x any) {
	*h = append(*h, x.(TimerTask))
}

func (h *TimerHeap) Pop() any {
	old := *h
	n := len(old)
	task := old[n-1]
	*h = old[:n-1]
	return task
}

type TimerService struct {
	mu     sync.Mutex
	tasks  TimerHeap
	nextID int
	closed bool

	jobs chan func()
	wg   sync.WaitGroup
}

func NewTimerService(workers int) *TimerService {
	s := &TimerService{
		jobs: make(chan func(), 100),
	}

	heap.Init(&s.tasks)

	for i := 0; i < workers; i++ {
		s.wg.Add(1)

		go func() {
			defer s.wg.Done()

			for job := range s.jobs {
				job()
			}
		}()
	}

	s.wg.Add(1)
	go s.scheduler()

	return s
}

func (s *TimerService) Schedule(
	delay time.Duration,
	callback func(),
) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return -1
	}

	s.nextID++

	task := TimerTask{
		ID:       s.nextID,
		Deadline: time.Now().Add(delay),
		Callback: callback,
	}

	heap.Push(&s.tasks, task)

	return task.ID
}

func (s *TimerService) scheduler() {
	defer s.wg.Done()

	for {
		s.mu.Lock()

		if s.closed {
			s.mu.Unlock()
			return
		}

		if len(s.tasks) == 0 {
			s.mu.Unlock()
			time.Sleep(10 * time.Millisecond)
			continue
		}

		task := s.tasks[0]
		wait := time.Until(task.Deadline)

		if wait > 0 {
			s.mu.Unlock()
			time.Sleep(wait)
			continue
		}

		heap.Pop(&s.tasks)
		s.mu.Unlock()

		s.jobs <- task.Callback
	}
}

func (s *TimerService) Close() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()

	// A production implementation should use context and a
	// scheduler wake-up channel rather than polling/sleeping.
	s.wg.Wait()

	close(s.jobs)
}

func main() {
	service := NewTimerService(2)

	service.Schedule(2*time.Second, func() {
		fmt.Println("Timer executed")
	})

	time.Sleep(3 * time.Second)

	service.Close()
}