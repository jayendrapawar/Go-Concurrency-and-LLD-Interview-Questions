package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Interview explanation:
// - Maintain idle connections, active (in-use) leases, and in-flight connection creations.
// - Total connections = len(idle) + len(inUse) + creating <= maxConns.
// - Guard pool state with a mutex + FIFO waiter queue (buffered-1 channels) so callers wait
//   with context/deadline support and zero network I/O runs under the pool mutex.
// - Acquisition flow:
//   1. Pop a healthy idle connection (discarding expired/unhealthy ones).
//   2. Else if total < maxConns, reserve a creation slot (creating++) under lock and dial unlocked.
//      On dial error, release the reservation and wake the next waiter.
//   3. Else wait until a slot/conn becomes available, pool closes, or ctx expires.
// - Return flow:
//   - Lease provides exclusive ownership; Release() resets session state and returns or discards.
//   - Close() rejects new acquires, closes idle connections, and closes active leases on return.
//
// Follow-up: How do you detect connection leaks?
// - Track acquiredAt per active lease and report long holds via DetectLeaks(threshold),
//   without forcibly revoking or reusing a connection while a borrower may still use it.

var (
	ErrPoolClosed = errors.New("connection pool is closed")
)

// Conn represents a network or database connection managed by the pool.
type Conn interface {
	ID() int
	Ping(ctx context.Context) error
	Reset() error
	Close() error
}

type idleConn struct {
	conn     Conn
	idleFrom time.Time
}

// Lease grants exclusive ownership of a connection until Release or Discard is called.
type Lease struct {
	pool       *ConnPool
	conn       Conn
	acquiredAt time.Time
	once       sync.Once
}

// Conn returns the underlying connection while leased.
func (l *Lease) Conn() Conn {
	return l.conn
}

// Release resets session state and returns the connection to the pool (or discards if unhealthy).
func (l *Lease) Release() {
	l.once.Do(func() {
		l.pool.release(l, false)
	})
}

// Discard closes and removes the connection from the pool instead of returning it to idle.
func (l *Lease) Discard() {
	l.once.Do(func() {
		l.pool.release(l, true)
	})
}

// PoolConfig configures a ConnPool.
type PoolConfig struct {
	MaxConns    int
	MaxIdleTime time.Duration
	Dial        func(ctx context.Context) (Conn, error)
}

// PoolStats captures a snapshot of pool state.
type PoolStats struct {
	Idle     int
	InUse    int
	Creating int
	Waiters  int
	Closed   bool
}

// LeakInfo describes a lease held longer than the leak threshold.
type LeakInfo struct {
	ConnID   int
	HeldFor  time.Duration
	Borrowed time.Time
}

type ConnPool struct {
	mu          sync.Mutex
	maxConns    int
	maxIdleTime time.Duration
	dial        func(ctx context.Context) (Conn, error)

	idle      []idleConn
	inUse     map[*Lease]struct{}
	creating  int
	resetting int
	waiters   []chan struct{}
	closed    bool
}

func NewConnPool(cfg PoolConfig) (*ConnPool, error) {
	if cfg.MaxConns <= 0 {
		return nil, errors.New("MaxConns must be positive")
	}
	if cfg.Dial == nil {
		return nil, errors.New("Dial function is required")
	}
	return &ConnPool{
		maxConns:    cfg.MaxConns,
		maxIdleTime: cfg.MaxIdleTime,
		dial:        cfg.Dial,
		inUse:       make(map[*Lease]struct{}),
	}, nil
}

// Acquire returns an exclusive Lease to a healthy connection or fails on context timeout/close.
func (p *ConnPool) Acquire(ctx context.Context) (*Lease, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return nil, ErrPoolClosed
		}

		// 1. Try popping an idle connection (skip expired ones).
		if n := len(p.idle); n > 0 {
			ic := p.idle[n-1]
			p.idle = p.idle[:n-1]

			if p.maxIdleTime > 0 && time.Since(ic.idleFrom) > p.maxIdleTime {
				p.mu.Unlock()
				_ = ic.conn.Close()
				p.wakeOne()
				continue
			}

			// Reserve as in-use while pinging outside the lock so cap cannot be violated.
			lease := &Lease{pool: p, conn: ic.conn, acquiredAt: time.Now()}
			p.inUse[lease] = struct{}{}
			p.mu.Unlock()

			if err := ic.conn.Ping(ctx); err != nil {
				lease.Discard()
				continue
			}
			return lease, nil
		}

		// 2. If total capacity < maxConns, reserve a creation slot and dial outside the lock.
		total := len(p.idle) + len(p.inUse) + p.creating + p.resetting
		if total < p.maxConns {
			p.creating++
			p.mu.Unlock()

			conn, err := p.safeDial(ctx)

			p.mu.Lock()
			p.creating--
			if err != nil {
				p.wakeOneLocked()
				p.mu.Unlock()
				return nil, err
			}
			if p.closed {
				p.wakeAllLocked()
				p.mu.Unlock()
				_ = conn.Close()
				return nil, ErrPoolClosed
			}
			lease := &Lease{pool: p, conn: conn, acquiredAt: time.Now()}
			p.inUse[lease] = struct{}{}
			p.mu.Unlock()
			return lease, nil
		}

		// 3. At capacity: enqueue waiter channel and sleep until signaled or deadline expires.
		waitCh := make(chan struct{}, 1)
		p.waiters = append(p.waiters, waitCh)
		p.mu.Unlock()

		select {
		case <-waitCh:
			// Loop and re-evaluate admission.
		case <-ctx.Done():
			p.mu.Lock()
			removed := p.removeWaiterLocked(waitCh)
			if !removed {
				// Signal arrived concurrently right before ctx.Done(): pass wakeup along.
				select {
				case <-waitCh:
					p.wakeOneLocked()
				default:
				}
			}
			p.mu.Unlock()
			return nil, ctx.Err()
		}
	}
}

func (p *ConnPool) safeDial(ctx context.Context) (conn Conn, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("dial panic: %v", r)
		}
	}()
	return p.dial(ctx)
}

func (p *ConnPool) release(l *Lease, discard bool) {
	p.mu.Lock()
	delete(p.inUse, l)
	closed := p.closed
	if closed || discard {
		p.wakeOneLocked()
		p.mu.Unlock()
		_ = l.conn.Close()
		return
	}
	// Keep the connection counted against maxConns while Reset runs unlocked.
	p.resetting++
	p.mu.Unlock()

	err := l.conn.Reset()

	p.mu.Lock()
	p.resetting--
	if err != nil || p.closed {
		p.wakeOneLocked()
		p.mu.Unlock()
		_ = l.conn.Close()
		return
	}
	p.idle = append(p.idle, idleConn{conn: l.conn, idleFrom: time.Now()})
	p.wakeOneLocked()
	p.mu.Unlock()
}

func (p *ConnPool) removeWaiterLocked(target chan struct{}) bool {
	for i, ch := range p.waiters {
		if ch == target {
			p.waiters = append(p.waiters[:i], p.waiters[i+1:]...)
			return true
		}
	}
	return false
}

func (p *ConnPool) wakeOne() {
	p.mu.Lock()
	p.wakeOneLocked()
	p.mu.Unlock()
}

func (p *ConnPool) wakeOneLocked() {
	if len(p.waiters) == 0 {
		return
	}
	ch := p.waiters[0]
	p.waiters = p.waiters[1:]
	select {
	case ch <- struct{}{}:
	default:
	}
}

func (p *ConnPool) wakeAllLocked() {
	for _, ch := range p.waiters {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	p.waiters = nil
}

// Close rejects new acquisitions, closes all idle connections, and wakes waiting callers.
// Outstanding leases are closed when released.
func (p *ConnPool) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	idle := p.idle
	p.idle = nil
	p.wakeAllLocked()
	p.mu.Unlock()

	var firstErr error
	for _, ic := range idle {
		if err := ic.conn.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// DetectLeaks reports active leases held longer than threshold.
func (p *ConnPool) DetectLeaks(threshold time.Duration) []LeakInfo {
	now := time.Now()
	p.mu.Lock()
	defer p.mu.Unlock()

	var leaks []LeakInfo
	for l := range p.inUse {
		held := now.Sub(l.acquiredAt)
		if held >= threshold {
			leaks = append(leaks, LeakInfo{
				ConnID:   l.conn.ID(),
				HeldFor:  held,
				Borrowed: l.acquiredAt,
			})
		}
	}
	return leaks
}

func (p *ConnPool) Stats() PoolStats {
	p.mu.Lock()
	defer p.mu.Unlock()
	return PoolStats{
		Idle:     len(p.idle),
		InUse:    len(p.inUse),
		Creating: p.creating,
		Waiters:  len(p.waiters),
		Closed:   p.closed,
	}
}

// --- Demo mock connection ---

type mockConn struct {
	id     int
	closed atomic.Bool
}

func (m *mockConn) ID() int                        { return m.id }
func (m *mockConn) Ping(_ context.Context) error   { return nil }
func (m *mockConn) Reset() error                   { return nil }
func (m *mockConn) Close() error                   { m.closed.Store(true); return nil }

func main() {
	var nextID atomic.Int64
	pool, err := NewConnPool(PoolConfig{
		MaxConns:    2,
		MaxIdleTime: 5 * time.Second,
		Dial: func(ctx context.Context) (Conn, error) {
			time.Sleep(20 * time.Millisecond)
			return &mockConn{id: int(nextID.Add(1))}, nil
		},
	})
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	l1, _ := pool.Acquire(context.Background())
	l2, _ := pool.Acquire(context.Background())
	fmt.Printf("Acquired conn %d and conn %d (stats=%+v)\n", l1.Conn().ID(), l2.Conn().ID(), pool.Stats())

	// 3rd acquire times out while both connections are leased.
	shortCtx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	_, err = pool.Acquire(shortCtx)
	cancel()
	fmt.Printf("3rd acquire at capacity returned: %v\n", err)

	l1.Release()
	l3, err := pool.Acquire(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Printf("Reused released conn %d (total dialed=%d)\n", l3.Conn().ID(), nextID.Load())

	l2.Release()
	l3.Release()
}
