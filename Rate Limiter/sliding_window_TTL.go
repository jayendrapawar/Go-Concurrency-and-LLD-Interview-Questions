
package main

import (
    "sync"
    "time"
)

type Limiter struct {
    mu              sync.Mutex
    events          map[string][]time.Time
    limit           int
    window, idleTTL time.Duration
}

func NewSlidingWindowTTL(limit int, window, idleTTL time.Duration) *Limiter {
    if limit < 1 || window <= 0 || idleTTL <= 0 {
        panic("invalid limiter configuration")
    }

    return &Limiter{
        events:  make(map[string][]time.Time),
        limit:   limit,
        window:  window,
        idleTTL: idleTTL,
    }
}

func (l *Limiter) Allow(key string) bool {
    now := time.Now()
    cutoff := now.Add(-l.window)

    l.mu.Lock()
    defer l.mu.Unlock()

    ts := l.events[key]

    // Remove expired timestamps.
    i := 0
    for i < len(ts) && !ts[i].After(cutoff) {
        i++
    }

    ts = append(ts[:0], ts[i:]...)

    // Check rate limit.
    if len(ts) >= l.limit {
        l.events[key] = ts
        return false
    }

    l.events[key] = append(ts, now)
    return true
}

func (l *Limiter) Evict() int {
    now := time.Now()
    cutoff := now.Add(-l.window)

    l.mu.Lock()
    defer l.mu.Unlock()

    removed := 0

    for key, ts := range l.events {
        i := 0

        for i < len(ts) && !ts[i].After(cutoff) {
            i++
        }

        if i == len(ts) &&
            (len(ts) == 0 || now.Sub(ts[len(ts)-1]) >= l.idleTTL) {
            delete(l.events, key)
            removed++
        } else {
            l.events[key] = append(ts[:0], ts[i:]...)
        }
    }

    return removed
}

func (l *Limiter) Keys() int {
    l.mu.Lock()
    defer l.mu.Unlock()

    return len(l.events)
}
