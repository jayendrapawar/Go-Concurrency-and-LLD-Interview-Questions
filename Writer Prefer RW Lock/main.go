// Package writerlock implements a writer-preferring RW lock.
package main

import "sync"

type RWLock struct {
	mu                      sync.Mutex
	cond                    *sync.Cond
	readers, waitingWriters int
	writer                  bool
}

func New() *RWLock {
	l := &RWLock{}
	l.cond = sync.NewCond(&l.mu)
	return l
}

func (l *RWLock) RLock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for l.writer || l.waitingWriters > 0 {
		l.cond.Wait()
	}
	l.readers++
}

func (l *RWLock) RUnlock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.readers <= 0 {
		panic("RUnlock without RLock")
	}
	l.readers--
	if l.readers == 0 {
		l.cond.Broadcast()
	}
}

func (l *RWLock) Lock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.waitingWriters++
	for l.writer || l.readers > 0 {
		l.cond.Wait()
	}
	l.waitingWriters--
	l.writer = true
}

func (l *RWLock) Unlock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.writer {
		panic("Unlock without Lock")
	}
	l.writer = false
	l.cond.Broadcast()
}
