package websocket

import (
	"sync"
)

type Hub struct {
	mu    sync.RWMutex
	rooms map[string]map[*Client]bool
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[string]map[*Client]bool),
	}
}

func (h *Hub) Register(
	partyCode string,
	client *Client,
) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.rooms[partyCode] == nil {
		h.rooms[partyCode] = make(map[*Client]bool)
	}

	h.rooms[partyCode][client] = true
}

func (h *Hub) Unregister(
	partyCode string,
	client *Client,
) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if users, ok := h.rooms[partyCode]; ok {
		delete(users, client)

		if len(users) == 0 {
			delete(h.rooms, partyCode)
		}
	}
}

func (h *Hub) Broadcast(
	partyCode string,
	message []byte,
) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.rooms[partyCode] {
		select {
		case client.Send <- message:
		default:
		}
	}
}
