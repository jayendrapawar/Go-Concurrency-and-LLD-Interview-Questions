package main

import (
	"errors"
	"sync"
	"time"
)

type State int

const (
	Closed State = iota
	Open
	HalfOpen
)

var ErrCircuitOpen = errors.New("circuit breaker is open")

type CircuitBreaker struct {
	mu sync.Mutex

	state       State
	failures    int
	threshold   int
	resetAfter  time.Duration
	openedAt    time.Time
	probeActive bool
}

func NewCircuitBreaker(threshold int, reset time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:      Closed,
		threshold:  threshold,
		resetAfter: reset,
	}
}

func (cb *CircuitBreaker) Execute(fn func() error) error {
	cb.mu.Lock()

	if cb.state == Open {
		if time.Since(cb.openedAt) < cb.resetAfter {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}

		cb.state = HalfOpen
	}

	if cb.state == HalfOpen {
		if cb.probeActive {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
		cb.probeActive = true
	}

	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.failures++

		if cb.state == HalfOpen || cb.failures >= cb.threshold {
			cb.state = Open
			cb.openedAt = time.Now()
			cb.probeActive = false
		}

		return err
	}

	if cb.state == HalfOpen {
		cb.state = Closed
		cb.probeActive = false
		cb.failures = 0
	} else if cb.state == Closed {
		cb.failures = 0
	}

	return nil
}