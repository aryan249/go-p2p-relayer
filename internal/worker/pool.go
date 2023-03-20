package worker

import "sync"

type Pool struct {
	sem chan struct{}
	wg  sync.WaitGroup
}

func NewPool(maxConcurrency int) *Pool {
	return &Pool{
		sem: make(chan struct{}, maxConcurrency),
	}
}
