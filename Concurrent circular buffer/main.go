package main

import (
	"fmt"
	"sync/atomic"
)

// Data structures: Fixed array + atomic read/write indexes.
// - Producer owns the write index.
// - Consumer owns the read index.
// - Producer checks whether the next write position equals read.
// - Consumer checks whether read equals write.
// - Atomic publication ensures the other goroutine sees the updated index.
// Complexity: Push O(1), Pop O(1), space O(capacity).

// Critical concurrency constraint: Exactly one producer and one consumer.

type RingBuffer struct {
	buffer []int
	read   atomic.Uint64
	write  atomic.Uint64
}

func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		panic("capacity must be positive")
	}

	// One extra slot distinguishes full from empty.
	return &RingBuffer{
		buffer: make([]int, capacity+1),
	}
}

func (r *RingBuffer) Push(value int) bool {
	write := r.write.Load()

	next := (write + 1) % uint64(len(r.buffer))

	if next == r.read.Load() {
		return false
	}

	r.buffer[write] = value

	// Publish the value after writing it.
	r.write.Store(next)

	return true
}

func (r *RingBuffer) Pop() (int, bool) {
	read := r.read.Load()

	if read == r.write.Load() {
		return 0, false
	}

	value := r.buffer[read]

	r.read.Store((read + 1) % uint64(len(r.buffer)))

	return value, true
}

func main() {
	r := NewRingBuffer(3)

	r.Push(10)
	r.Push(20)
	r.Push(30)

	fmt.Println(r.Push(40)) // false: full

	fmt.Println(r.Pop()) // 10 true
	fmt.Println(r.Pop()) // 20 true

	fmt.Println(r.Push(40)) // true
}