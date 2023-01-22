package types

import "encoding/json"

// MessageType identifies the kind of message in the pubsub network.
type MessageType uint8

const (
	MsgTypeOrder        MessageType = 1
	MsgTypeMatchedOrder MessageType = 2
	MsgTypeSignature    MessageType = 3
	MsgTypeSettlement   MessageType = 4
)

// Envelope wraps all pubsub messages with metadata.
type Envelope struct {
	Type      MessageType     `json:"type"`
	Sender    string          `json:"sender"`
	Timestamp int64           `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
}

func MarshalEnvelope(e *Envelope) ([]byte, error) {
	return json.Marshal(e)
}

func UnmarshalEnvelope(data []byte) (*Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, err
	}
	return &e, nil
}
