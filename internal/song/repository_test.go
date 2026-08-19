package song

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSongNullTimestampsMarshalAsNull(t *testing.T) {
	now := time.Now().UTC()
	startedAt := &now

	song := Song{
		ID:             uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		PartyID:        uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		YouTubeVideoID: "abc123",
		Title:          "Test Song",
		Status:         "queued",
		StartedAt:      startedAt,
		FinishedAt:     nil,
	}

	payload, err := json.Marshal(song)
	if err != nil {
		t.Fatalf("marshal song: %v", err)
	}

	if !contains(string(payload), "\"started_at\":\"") {
		t.Fatalf("expected started_at to be serialized: %s", payload)
	}

	if !contains(string(payload), "\"finished_at\":null") {
		t.Fatalf("expected finished_at to be null: %s", payload)
	}
}

func TestShouldAdvanceToQueuedSong(t *testing.T) {
	current := &Song{VoteScore: 0}
	queued := &Song{VoteScore: 2}
	if !shouldAdvanceToQueuedSong(current, queued) {
		t.Fatal("expected queued song to advance when it has more votes")
	}

	current = &Song{VoteScore: 2}
	queued = &Song{VoteScore: 1}
	if shouldAdvanceToQueuedSong(current, queued) {
		t.Fatal("expected no advance when queued song has fewer votes")
	}

	current = &Song{VoteScore: 0}
	queued = &Song{VoteScore: 0}
	if shouldAdvanceToQueuedSong(current, queued) {
		t.Fatal("expected no advance when votes are tied")
	}
}

func shouldAdvanceToQueuedSong(current *Song, queued *Song) bool {
	if current == nil {
		return queued != nil
	}
	if queued == nil {
		return false
	}
	return queued.VoteScore > current.VoteScore
}

func contains(value, want string) bool {
	return len(value) >= len(want) && (func() bool {
		for i := 0; i+len(want) <= len(value); i++ {
			if value[i:i+len(want)] == want {
				return true
			}
		}
		return false
	})()
}
