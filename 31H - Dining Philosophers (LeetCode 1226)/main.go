package main

import (
	"fmt"
	"sync"
	"time"
)

type Table struct {
	mu    sync.Mutex
	forks [5]bool
}

func (t *Table) Eat(id int) {
	left := id
	right := (id + 1) % 5

	t.mu.Lock()

	// Wait until both forks are available.
	for t.forks[left] || t.forks[right] {
		t.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		t.mu.Lock()
	}

	t.forks[left] = true
	t.forks[right] = true

	t.mu.Unlock()

	fmt.Println("Eating:", id)
	time.Sleep(100 * time.Millisecond)

	t.mu.Lock()
	t.forks[left] = false
	t.forks[right] = false
	t.mu.Unlock()
}

func main() {
	table := &Table{}
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			table.Eat(id)
		}(i)
	}

	wg.Wait()
}