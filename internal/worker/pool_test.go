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
		pool.Submit(func() { count.Add(1) })
	}
	pool.Wait()
	assert.Equal(t, int64(100), count.Load())
}
