package types

type MessageType uint8

const (
	MsgTypeOrder        MessageType = 1
	MsgTypeMatchedOrder MessageType = 2
	MsgTypeSignature    MessageType = 3
	MsgTypeSettlement   MessageType = 4
)
