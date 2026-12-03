
package main

import (
	"fmt"
	"sync"
	"time"
)

type WorkerPool struct {
	jobs chan func()
	wg   sync.WaitGroup
}

func NewWorkerPool(workers int) *WorkerPool {
	if workers < 1 {
		panic("workers must be greater than zero")
	}

	p := &WorkerPool{
		jobs: make(chan func()),
	}

	for i := 0; i < workers; i++ {
		p.wg.Add(1)

		go func(id int) {
			defer p.wg.Done()

			for job := range p.jobs {
				fmt.Println("Worker", id, "executing job")
				job()
			}

			fmt.Println("Worker", id, "stopped")
		}(i + 1)
	}

	return p
}

func (p *WorkerPool) Submit(job func()) {
	p.jobs <- job
}

func (p *WorkerPool) Shutdown() {
	close(p.jobs)
	p.wg.Wait()
}

func main() {
	pool := NewWorkerPool(3)

	for i := 1; i <= 6; i++ {
		jobID := i

		pool.Submit(func() {
			fmt.Println("Processing job:", jobID)
			time.Sleep(time.Second)
			fmt.Println("Completed job:", jobID)
		})
	}

	fmt.Println("Shutting down worker pool...")
	pool.Shutdown()

	fmt.Println("Worker pool shutdown complete")
}
