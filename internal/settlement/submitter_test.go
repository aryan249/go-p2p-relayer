package settlement

import (
	"context"
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestNewSubmitter(t *testing.T) {
	s := NewSubmitter(nil)
	assert.NotNil(t, s)
}
