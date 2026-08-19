package websocket

import (
	"encoding/json"
)

type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

func Encode(
	messageType string,
	data interface{},
) []byte {

	message, _ := json.Marshal(
		Message{
			Type: messageType,
			Data: data,
		},
	)

	return message
}
