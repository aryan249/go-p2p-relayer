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
	assert.Equal(t, env.Sender, decoded.Sender)
	assert.Equal(t, env.Timestamp, decoded.Timestamp)
}

func TestUnmarshalEnvelope_Invalid(t *testing.T) {
	_, err := UnmarshalEnvelope([]byte("not json"))
	assert.Error(t, err)
}

func TestUnmarshalEnvelope_PayloadPreserved(t *testing.T) {
	inner := map[string]string{"order_id": "123"}
	payload, _ := json.Marshal(inner)

	env := &Envelope{
		Type:    MsgTypeMatchedOrder,
		Payload: payload,
	}

	data, err := MarshalEnvelope(env)
	require.NoError(t, err)

	decoded, err := UnmarshalEnvelope(data)
	require.NoError(t, err)

	var result map[string]string
	require.NoError(t, json.Unmarshal(decoded.Payload, &result))
	assert.Equal(t, "123", result["order_id"])
}
