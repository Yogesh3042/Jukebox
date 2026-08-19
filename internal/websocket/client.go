package websocket

import (
	"net/http"
	"time"

	gws "github.com/gorilla/websocket"
)

type Client struct {
	Conn *gws.Conn
	Send chan []byte
}

var upgrader = gws.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func Upgrade(
	w http.ResponseWriter,
	r *http.Request,
) (*Client, error) {

	conn, err := upgrader.Upgrade(
		w,
		r,
		nil,
	)

	if err != nil {
		return nil, err
	}

	return &Client{
		Conn: conn,
		Send: make(chan []byte, 32),
	}, nil
}

func (c *Client) WritePump() {
	defer c.Conn.Close()

	for {
		select {
		case message, ok := <-c.Send:

			if !ok {
				return
			}

			c.Conn.SetWriteDeadline(
				time.Now().Add(10 * time.Second),
			)

			if err := c.Conn.WriteMessage(
				gws.TextMessage,
				message,
			); err != nil {
				return
			}
		}
	}
}
