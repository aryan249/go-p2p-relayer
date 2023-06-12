package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarshalUnmarshalEnvelope(t *testing.T) {
	payload, _ := json.Marshal(map[string]string{"key": "value"})
	env := &Envelope{
		Type:      MsgTypeOrder,
		Sender:    "peer-123",
		Timestamp: 1234567890,
		Payload:   payload,
	}

	data, err := MarshalEnvelope(env)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	decoded, err := UnmarshalEnvelope(data)
	require.NoError(t, err)
	assert.Equal(t, env.Type, decoded.Type)
}
