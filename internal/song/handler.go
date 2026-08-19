package song

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

/*
NewHandlerWithPartyService is kept for compatibility with cmd/server/main.go.
The party service is no longer required by the song handler because the
song service already resolves party codes through PartyRepository.
*/
func NewHandlerWithPartyService(
	service *Service,
	_ interface{},
) *Handler {
	return NewHandler(service)
}

func (h *Handler) AddSong(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	partyCode := strings.TrimPrefix(
		r.URL.Path,
		"/api/parties/",
	)

	partyCode = strings.TrimSuffix(
		partyCode,
		"/songs",
	)

	partyCode = strings.TrimSpace(partyCode)

	var request AddSongRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(
			w,
			"invalid request body",
			http.StatusBadRequest,
		)
		return
	}

	result, err := h.service.AddSong(
		r.Context(),
		partyCode,
		request,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(result)
}

func (h *Handler) RemoveSong(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/parties/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 3 || parts[1] != "songs" {
		http.Error(w, "invalid song path", http.StatusBadRequest)
		return
	}

	songID, err := uuid.Parse(parts[2])
	if err != nil {
		http.Error(w, "invalid song_id", http.StatusBadRequest)
		return
	}

	var request struct {
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.RemoveSong(r.Context(), parts[0], songID, request.SessionID); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetQueue(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	partyCode := strings.TrimPrefix(
		r.URL.Path,
		"/api/parties/",
	)

	partyCode = strings.TrimSuffix(
		partyCode,
		"/queue",
	)

	partyCode = strings.TrimSpace(partyCode)

	queue, err := h.service.GetQueue(
		r.Context(),
		partyCode,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusNotFound,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	_ = json.NewEncoder(w).Encode(
		map[string]interface{}{
			"party_code": partyCode,
			"queue":      queue,
		},
	)
}

func (h *Handler) StartSong(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	partyCode := strings.TrimPrefix(
		r.URL.Path,
		"/api/parties/",
	)

	partyCode = strings.TrimSuffix(
		partyCode,
		"/play",
	)

	partyCode = strings.TrimSpace(
		partyCode,
	)

	var request struct {
		SongID string `json:"song_id"`
	}

	if err := json.NewDecoder(
		r.Body,
	).Decode(&request); err != nil {

		http.Error(
			w,
			"invalid request body",
			http.StatusBadRequest,
		)

		return
	}

	songID, err := uuid.Parse(
		request.SongID,
	)

	if err != nil {
		http.Error(
			w,
			"invalid song_id",
			http.StatusBadRequest,
		)
		return
	}

	result, err := h.service.StartSong(
		r.Context(),
		partyCode,
		songID,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	_ = json.NewEncoder(
		w,
	).Encode(result)
}

func (h *Handler) StartNext(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	partyCode := strings.TrimPrefix(
		r.URL.Path,
		"/api/parties/",
	)

	partyCode = strings.TrimSuffix(
		partyCode,
		"/next",
	)

	partyCode = strings.TrimSpace(partyCode)

	result, err := h.service.StartNext(
		r.Context(),
		partyCode,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	_ = json.NewEncoder(w).Encode(result)
}

func (h *Handler) CurrentSong(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	partyCode := strings.TrimPrefix(
		r.URL.Path,
		"/api/parties/",
	)

	partyCode = strings.TrimSuffix(
		partyCode,
		"/current",
	)

	partyCode = strings.TrimSpace(partyCode)

	result, err := h.service.CurrentSong(
		r.Context(),
		partyCode,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusNotFound,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	_ = json.NewEncoder(w).Encode(result)
}

type PlaybackRequest struct {
	SongID string `json:"song_id"`
	Action string `json:"action"`
}

func (h *Handler) Playback(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	partyCode := strings.TrimPrefix(
		r.URL.Path,
		"/api/parties/",
	)

	partyCode = strings.TrimSuffix(
		partyCode,
		"/playback",
	)

	partyCode = strings.TrimSpace(partyCode)

	var request PlaybackRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(
			w,
			"invalid request body",
			http.StatusBadRequest,
		)
		return
	}

	songID, err := uuid.Parse(request.SongID)

	if err != nil {
		http.Error(
			w,
			"invalid song_id",
			http.StatusBadRequest,
		)
		return
	}

	switch strings.ToLower(strings.TrimSpace(request.Action)) {
	case "pause":
		err = h.service.Pause(
			r.Context(),
			partyCode,
			songID,
		)

	case "resume", "play":
		err = h.service.Resume(
			r.Context(),
			partyCode,
			songID,
		)

	default:
		http.Error(
			w,
			"invalid playback action",
			http.StatusBadRequest,
		)
		return
	}

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	currentSong, err := h.service.CurrentSong(
		r.Context(),
		partyCode,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	_ = json.NewEncoder(w).Encode(
		currentSong,
	)
}
