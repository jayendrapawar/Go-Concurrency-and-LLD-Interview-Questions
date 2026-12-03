package main

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

// Interview explanation:
// 1. AtomicWaitGroup (built purely from sync/atomic + unbuffered channel):
//    - Packs signed 32-bit counter (high 32 bits) and 32-bit waiter count (low 32 bits) into
//      one atomic.Uint64 so counter and waiter updates are linearizable with zero mutexes.
//    - Wait() increments the waiter count via CAS and blocks on the signaling channel.
//    - When Add(-1)/Done() brings counter to 0 with w > 0 waiters, it resets state to 0 and
//      sends w tokens into the channel, making the WaitGroup reusable across cycles.
//
// 2. AtomicSemaphore (weighted counting semaphore built from sync/atomic + broadcast channel):
//    - Tracks available permits in atomic.Int64.
//    - Uses an atomic.Pointer[chan struct{}] as a lock-free broadcast signal:
//      Waiters load the current channel BEFORE checking avail; Release adds permits, swaps in
//      a fresh channel, and closes the old channel to wake all waiting goroutines without
//      lost wakeups or mutexes.

// AtomicWaitGroup is a WaitGroup implemented using atomics and a channel.
type AtomicWaitGroup struct {
	state atomic.Uint64
	sema  atomic.Pointer[chan struct{}]
}

func NewAtomicWaitGroup() *AtomicWaitGroup {
	wg := &AtomicWaitGroup{}
	ch := make(chan struct{})
	wg.sema.Store(&ch)
	return wg
}

func (wg *AtomicWaitGroup) getSema() chan struct{} {
	if p := wg.sema.Load(); p != nil {
		return *p
	}
	ch := make(chan struct{})
	if wg.sema.CompareAndSwap(nil, &ch) {
		return ch
	}
	return *wg.sema.Load()
}

// Add adds delta (which may be negative) to the WaitGroup counter.
func (wg *AtomicWaitGroup) Add(delta int) {
	state := wg.state.Add(uint64(int64(delta) << 32))
	v := int32(state >> 32)
	w := uint32(state)

	if v < 0 {
		panic("AtomicWaitGroup: negative counter")
	}
	if w != 0 && delta > 0 && v == int32(delta) {
		panic("AtomicWaitGroup: Add called concurrently with Wait")
	}
	if v > 0 || w == 0 {
		return
	}
	if wg.state.Load() != state {
		panic("AtomicWaitGroup: Add called concurrently with Wait")
	}

	// Reset waiters count before releasing tokens so the WaitGroup can be reused immediately.
	wg.state.Store(0)
	sema := wg.getSema()
	for ; w > 0; w-- {
		sema <- struct{}{}
	}
}

// Done decrements the WaitGroup counter by one.
func (wg *AtomicWaitGroup) Done() {
	wg.Add(-1)
}

// Wait blocks until the WaitGroup counter reaches zero.
func (wg *AtomicWaitGroup) Wait() {
	for {
		state := wg.state.Load()
		v := int32(state >> 32)
		if v == 0 {
			return
		}
		if wg.state.CompareAndSwap(state, state+1) {
			<-wg.getSema()
			return
		}
	}
}

// AtomicSemaphore is a weighted counting semaphore built from atomics and channels.
type AtomicSemaphore struct {
	avail  atomic.Int64
	max    int64
	notify atomic.Pointer[chan struct{}]
}

// NewAtomicSemaphore creates a semaphore initialized with maxPermits available permits.
func NewAtomicSemaphore(maxPermits int64) *AtomicSemaphore {
	if maxPermits <= 0 {
		panic("AtomicSemaphore: maxPermits must be positive")
	}
	s := &AtomicSemaphore{max: maxPermits}
	s.avail.Store(maxPermits)
	ch := make(chan struct{})
	s.notify.Store(&ch)
	return s
}

func (s *AtomicSemaphore) getNotify() chan struct{} {
	if p := s.notify.Load(); p != nil {
		return *p
	}
	ch := make(chan struct{})
	if s.notify.CompareAndSwap(nil, &ch) {
		return ch
	}
	return *s.notify.Load()
}

// TryAcquire attempts to acquire n permits without blocking.
func (s *AtomicSemaphore) TryAcquire(n int64) bool {
	if n <= 0 {
		panic("AtomicSemaphore: n must be positive")
	}
	for {
		cur := s.avail.Load()
		if cur < n {
			return false
		}
		if s.avail.CompareAndSwap(cur, cur-n) {
			return true
		}
	}
}

// Acquire acquires n permits, blocking until available or ctx is cancelled.
func (s *AtomicSemaphore) Acquire(ctx context.Context, n int64) error {
	if n <= 0 {
		return errors.New("AtomicSemaphore: n must be positive")
	}
	if s.max > 0 && n > s.max {
		return errors.New("AtomicSemaphore: requested permits exceed maximum")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		// Load notification channel BEFORE checking avail so a concurrent Release cannot be missed.
		ch := s.getNotify()

		if s.TryAcquire(n) {
			return nil
		}

		select {
		case <-ch:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Release returns n permits and wakes waiting goroutines.
func (s *AtomicSemaphore) Release(n int64) {
	if n <= 0 {
		panic("AtomicSemaphore: n must be positive")
	}
	newAvail := s.avail.Add(n)
	if s.max > 0 && newAvail > s.max {
		panic("AtomicSemaphore: released more than maxPermits")
	}

	next := make(chan struct{})
	old := s.notify.Swap(&next)
	if old != nil {
		close(*old)
	}
}

func (s *AtomicSemaphore) Available() int64 {
	return s.avail.Load()
}

func main() {
	wg := NewAtomicWaitGroup()
	sem := NewAtomicSemaphore(3)

	var completed atomic.Int64
	const totalTasks = 8

	wg.Add(totalTasks)
	for i := 1; i <= totalTasks; i++ {
		id := i
		go func() {
			defer wg.Done()
			if err := sem.Acquire(context.Background(), 1); err != nil {
				return
			}
			defer sem.Release(1)

			fmt.Printf("Task %d running (available permits=%d)\n", id, sem.Available())
			time.Sleep(25 * time.Millisecond)
			completed.Add(1)
		}()
	}

	wg.Wait()
	fmt.Printf("All %d tasks finished; available permits=%d\n", completed.Load(), sem.Available())
}
