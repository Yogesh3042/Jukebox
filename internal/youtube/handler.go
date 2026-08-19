package youtube

import (
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct {
	Client *Client
}

func NewHandler(client *Client) *Handler {
	return &Handler{
		Client: client,
	}
}

func (h *Handler) Search(
	w http.ResponseWriter,
	r *http.Request,
) {

	query := strings.TrimSpace(
		r.URL.Query().Get("q"),
	)

	if query == "" {
		http.Error(
			w,
			"q is required",
			http.StatusBadRequest,
		)
		return
	}

	results, err := h.Client.Search(
		r.Context(),
		query,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadGateway,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(
		map[string]interface{}{
			"results": results,
		},
	)
}
