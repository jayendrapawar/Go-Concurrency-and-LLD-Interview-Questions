// Package scheduler provides a cancellable delay scheduler.
package main

import (
	"container/heap"
	"context"
	"errors"
	"sync"
	"time"
)

var ErrStopped = errors.New("scheduler stopped")

type Task func(context.Context)

type job struct {
	id        string
	at        time.Time
	fn        Task
	index     int
	cancelled bool
}
type jobHeap []*job

func (h jobHeap) Len() int {
	return len(h)
}

func (h jobHeap) Less(i, j int) bool {
	return h[i].at.Before(h[j].at)
}

func (h jobHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *jobHeap) Push(x any) {
	j := x.(*job)
	j.index = len(*h)
	*h = append(*h, j)
}

func (h *jobHeap) Pop() any {
	old := *h
	n := len(old)
	j := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	j.index = -1
	return j
}

type Scheduler struct {
	mu      sync.Mutex
	q       jobHeap
	byID    map[string]*job
	wake    chan struct{}
	ctx     context.Context
	cancel  context.CancelFunc
	done    chan struct{}
	wg      sync.WaitGroup
	stopped bool
}

func New() *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Scheduler{byID: make(map[string]*job), wake: make(chan struct{}, 1), ctx: ctx, cancel: cancel, done: make(chan struct{})}
	heap.Init(&s.q)
	go s.loop()
	return s
}
func (s *Scheduler) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Schedule replaces an existing pending job with the same ID.
func (s *Scheduler) Schedule(id string, delay time.Duration, fn Task) error {
	if id == "" || fn == nil {
		return errors.New("id and task are required")
	}
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return ErrStopped
	}
	if old := s.byID[id]; old != nil {
		old.cancelled = true
		if old.index >= 0 {
			heap.Remove(&s.q, old.index)
		}
	}
	j := &job{id: id, at: time.Now().Add(max(delay, 0)), fn: fn}
	heap.Push(&s.q, j)
	s.byID[id] = j
	s.mu.Unlock()
	s.signal()
	return nil
}

func (s *Scheduler) Cancel(id string) bool {
	s.mu.Lock()
	j := s.byID[id]
	if j == nil {
		s.mu.Unlock()
		return false
	}
	delete(s.byID, id)
	j.cancelled = true
	if j.index >= 0 {
		heap.Remove(&s.q, j.index)
	}
	s.mu.Unlock()
	s.signal()
	return true
}

func (s *Scheduler) loop() {
	defer close(s.done)
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		s.mu.Lock()
		if s.stopped {
			s.mu.Unlock()
			return
		}
		if len(s.q) == 0 {
			s.mu.Unlock()
			select {
			case <-s.ctx.Done():
				return
			case <-s.wake:
				continue
			}
		}
		next := s.q[0]
		wait := time.Until(next.at)
		if wait < 0 {
			wait = 0
		}
		s.mu.Unlock()
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(wait)
		select {
		case <-s.ctx.Done():
			return
		case <-s.wake:
			continue
		case <-timer.C:
		}
		for {
			s.mu.Lock()
			if len(s.q) == 0 || time.Until(s.q[0].at) > 0 {
				s.mu.Unlock()
				break
			}
			j := heap.Pop(&s.q).(*job)
			if s.byID[j.id] == j {
				delete(s.byID, j.id)
			}
			valid := !j.cancelled && !s.stopped
			if valid {
				s.wg.Add(1)
			}
			s.mu.Unlock()
			if valid {
				go func(j *job) { defer s.wg.Done(); j.fn(s.ctx) }(j)
			}
		}
	}
}

// Stop prevents new schedules, cancels the scheduler context, and waits for
// running tasks. The caller's deadline bounds only the wait, not task execution.
func (s *Scheduler) Stop(ctx context.Context) error {
	s.mu.Lock()
	if !s.stopped {
		s.stopped = true
		for len(s.q) > 0 {
			heap.Pop(&s.q)
		}
		clear(s.byID)
		s.cancel()
	}
	s.mu.Unlock()
	s.signal()
	select {
	case <-s.done:
	case <-ctx.Done():
		return ctx.Err()
	}
	wait := make(chan struct{})
	go func() { s.wg.Wait(); close(wait) }()
	select {
	case <-wait:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
