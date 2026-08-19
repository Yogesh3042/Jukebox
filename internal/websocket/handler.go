package websocket

import (
	"net/http"
	"strings"
)

type Handler struct {
	Hub *Hub
}

func NewHandler(hub *Hub) *Handler {
	return &Handler{
		Hub: hub,
	}
}

func (h *Handler) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {

	partyCode := strings.TrimPrefix(
		r.URL.Path,
		"/ws/parties/",
	)

	partyCode = strings.Trim(
		partyCode,
		"/",
	)

	if partyCode == "" {
		http.Error(
			w,
			"party code required",
			http.StatusBadRequest,
		)
		return
	}

	client, err := Upgrade(
		w,
		r,
	)

	if err != nil {
		return
	}

	h.Hub.Register(
		partyCode,
		client,
	)

	defer func() {
		h.Hub.Unregister(
			partyCode,
			client,
		)

		client.Conn.Close()
	}()

	go client.WritePump()

	for {
		if _, _, err := client.Conn.ReadMessage(); err != nil {
			break
		}
	}
}
