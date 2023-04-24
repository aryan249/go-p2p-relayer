package worker

import "sync"

// Pool manages a pool of goroutines with backpressure via a semaphore.
type Pool struct {
	sem chan struct{}
	wg  sync.WaitGroup
}

// NewPool creates a worker pool with the given max concurrency.
func NewPool(maxConcurrency int) *Pool {
	return &Pool{
		sem: make(chan struct{}, maxConcurrency),
	}
}

// Submit queues a task for execution. Blocks if max concurrency is reached.
func (p *Pool) Submit(task func()) {
	p.wg.Add(1)
	p.sem <- struct{}{} // acquire semaphore
	go func() {
		defer func() {
			<-p.sem // release semaphore
			p.wg.Done()
		}()
		task()
	}()
}

// Wait blocks until all submitted tasks complete.
func (p *Pool) Wait() {
	p.wg.Wait()
}

// Running returns the approximate number of currently running tasks.
func (p *Pool) Running() int {
	return len(p.sem)
}
// verified
