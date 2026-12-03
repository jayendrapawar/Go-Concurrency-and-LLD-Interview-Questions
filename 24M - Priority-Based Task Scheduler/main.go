// Data structures: Max heap + mutex + condition variable.

// Requirements:
// - Higher priority first.
// - FIFO for equal priority.
// - Multiple workers.
// - Graceful shutdown.

package main

import (
	"container/heap"
	"fmt"
	"sync"
)

type Task struct {
	ID       int
	Priority int
}

type TaskHeap []Task

func (h TaskHeap) Len() int {
	return len(h)
}

func (h TaskHeap) Less(i, j int) bool {
	if h[i].Priority == h[j].Priority {
		return h[i].ID < h[j].ID
	}

	return h[i].Priority > h[j].Priority
}

func (h TaskHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *TaskHeap) Push(x any) {
	*h = append(*h, x.(Task))
}

func (h *TaskHeap) Pop() any {
	old := *h
	n := len(old)
	task := old[n-1]
	*h = old[:n-1]
	return task
}

type Scheduler struct {
	mu     sync.Mutex
	cond   *sync.Cond
	tasks  TaskHeap
	closed bool
	wg     sync.WaitGroup
}

func NewScheduler(workers int) *Scheduler {
	s := &Scheduler{}

	s.cond = sync.NewCond(&s.mu)
	heap.Init(&s.tasks)

	for i := 0; i < workers; i++ {
		s.wg.Add(1)

		go func() {
			defer s.wg.Done()

			for {
				s.mu.Lock()

				for len(s.tasks) == 0 && !s.closed {
					s.cond.Wait()
				}

				if len(s.tasks) == 0 && s.closed {
					s.mu.Unlock()
					return
				}

				task := heap.Pop(&s.tasks).(Task)

				s.mu.Unlock()

				fmt.Printf(
					"Executing task %d priority %d\n",
					task.ID,
					task.Priority,
				)
			}
		}()
	}

	return s
}

func (s *Scheduler) Submit(task Task) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return
	}

	heap.Push(&s.tasks, task)
	s.cond.Signal()
}

func (s *Scheduler) Shutdown() {
	s.mu.Lock()
	s.closed = true
	s.cond.Broadcast()
	s.mu.Unlock()

	s.wg.Wait()
}

func main() {
	s := NewScheduler(2)

	s.Submit(Task{1, 1})
	s.Submit(Task{2, 10})
	s.Submit(Task{3, 5})

	s.Shutdown()
}