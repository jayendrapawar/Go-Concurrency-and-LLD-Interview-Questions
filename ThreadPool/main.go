package main

import (
	"fmt"
	"sync"
)

// Data structures: Fixed workers + buffered task channel + WaitGroup.

// Requirements:
// - Fixed number of workers.
// - Bounded task queue.
// - Concurrent execution.
// - Graceful shutdown.
// - No task execution while holding queue locks.

type ThreadPool struct {
	tasks chan func()
	wg    sync.WaitGroup
	once  sync.Once
}

func NewThreadPool(workers, queueSize int) *ThreadPool {
	if workers <= 0 || queueSize <= 0 {
		panic("workers and queue size must be positive")
	}

	p := &ThreadPool{
		tasks: make(chan func(), queueSize),
	}

	for i := 0; i < workers; i++ {
		p.wg.Add(1)

		go func(workerID int) {
			defer p.wg.Done()

			for task := range p.tasks {
				func() {
					defer func() {
						if r := recover(); r != nil {
							fmt.Println("Task panic:", r)
						}
					}()

					task()
				}()
			}
		}(i)
	}

	return p
}

func (p *ThreadPool) Submit(task func()) {
	if task == nil {
		return
	}

	p.tasks <- task
}

func (p *ThreadPool) Shutdown() {
	p.once.Do(func() {
		close(p.tasks)
		p.wg.Wait()
	})
}

func main() {
	pool := NewThreadPool(3, 5)

	for i := 1; i <= 10; i++ {
		n := i

		pool.Submit(func() {
			fmt.Println("Executing task:", n)
		})
	}

	pool.Shutdown()

	fmt.Println("Pool stopped")
}