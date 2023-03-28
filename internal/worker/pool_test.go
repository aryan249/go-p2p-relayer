package worker

import (
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPool_Submit(t *testing.T) {
	pool := NewPool(5)

	var count atomic.Int64
	for i := 0; i < 100; i++ {
		pool.Submit(func() {
			count.Add(1)
		})
	}

	pool.Wait()
	assert.Equal(t, int64(100), count.Load())
}

func TestPool_Backpressure(t *testing.T) {
	pool := NewPool(2)

	var maxConcurrent atomic.Int64
	var current atomic.Int64
	done := make(chan struct{})

	for i := 0; i < 10; i++ {
		pool.Submit(func() {
			cur := current.Add(1)
			for {
				old := maxConcurrent.Load()
				if cur <= old || maxConcurrent.CompareAndSwap(old, cur) {
					break
				}
			}
			current.Add(-1)
		})
	}

	go func() {
		pool.Wait()
		close(done)
	}()

	<-done
	assert.LessOrEqual(t, maxConcurrent.Load(), int64(2))
}

func TestPool_Running(t *testing.T) {
	pool := NewPool(10)
	assert.Equal(t, 0, pool.Running())
}
