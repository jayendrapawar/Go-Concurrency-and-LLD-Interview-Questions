package main

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

// Interview explanation:
// - Allocate finds a free block.
// - Split the block if there is excess space.
// - Free returns the block to the free list.
// - Coalescing merges adjacent free blocks.
// - Mutex protects allocation metadata.
// Complexity:
// - First-fit allocation O(n)
// - Free O(n) in this implementation because it sorts and merges blocks.

// Follow-up: What is fragmentation?
// - Internal fragmentation: unused bytes inside an allocated block.
// - External fragmentation: free memory exists but is split 
//   into small noncontiguous blocks.

type Block struct {
	Offset int
	Size   int
}

type Allocator struct {
	mu     sync.Mutex
	memory []byte
	free   []Block
	used   map[int]int
}

func NewAllocator(size int) *Allocator {
	if size <= 0 {
		panic("invalid arena size")
	}

	return &Allocator{
		memory: make([]byte, size),
		free:   []Block{{0, size}},
		used:   make(map[int]int),
	}
}

func align(size int) int {
	return (size + 7) &^ 7
}

func (a *Allocator) Malloc(size int) (int, error) {
	if size <= 0 || size > int(^uint(0)>>1)-7 {
		return 0, errors.New("invalid allocation size")
	}

	size = align(size)

	a.mu.Lock()
	defer a.mu.Unlock()

	for i, block := range a.free {
		if block.Size < size {
			continue
		}

		offset := block.Offset

		if block.Size == size {
			a.free = append(a.free[:i], a.free[i+1:]...)
		} else {
			a.free[i].Offset += size
			a.free[i].Size -= size
		}

		a.used[offset] = size

		return offset, nil
	}

	return 0, errors.New("out of memory")
}

func (a *Allocator) Free(offset int) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	size, exists := a.used[offset]

	if !exists {
		return errors.New("invalid or double free")
	}

	delete(a.used, offset)

	a.free = append(a.free, Block{offset, size})

	sort.Slice(a.free, func(i, j int) bool {
		return a.free[i].Offset < a.free[j].Offset
	})

	// Merge adjacent free blocks.
	merged := make([]Block, 0, len(a.free))

	for _, block := range a.free {
		n := len(merged)

		if n > 0 &&
			merged[n-1].Offset+merged[n-1].Size == block.Offset {
			merged[n-1].Size += block.Size
		} else {
			merged = append(merged, block)
		}
	}

	a.free = merged

	return nil
}

func (a *Allocator) Write(offset int, data []byte) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	size, ok := a.used[offset]

	if !ok || len(data) > size {
		return errors.New("invalid allocation or data too large")
	}

	copy(a.memory[offset:offset+size], data)
	return nil
}

func (a *Allocator) Read(offset int) ([]byte, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	size, ok := a.used[offset]

	if !ok {
		return nil, errors.New("invalid allocation")
	}

	return append([]byte(nil), a.memory[offset:offset+size]...), nil
}

func main() {
	a := NewAllocator(1024)

	ptr, err := a.Malloc(100)
	if err != nil {
		panic(err)
	}

	a.Write(ptr, []byte("Hello allocator"))

	data, _ := a.Read(ptr)
	fmt.Println(string(data))

	fmt.Println(a.Free(ptr))
}