package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSide_String(t *testing.T) {
	assert.Equal(t, "BUY", SideBuy.String())
	assert.Equal(t, "SELL", SideSell.String())
	assert.Equal(t, "UNKNOWN", Side(0).String())
	assert.Equal(t, "UNKNOWN", Side(99).String())
}
