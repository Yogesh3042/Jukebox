package party

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type PlaybackState struct {
	State           string    `json:"state"`
	PositionSeconds float64   `json:"position_seconds"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (r *Repository) GetPlaybackState(
	ctx context.Context,
	partyID uuid.UUID,
) (*PlaybackState, error) {

	var state PlaybackState

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			playback_state,
			playback_position_seconds,
			playback_updated_at
		FROM parties
		WHERE id = $1
		`,
		partyID,
	).Scan(
		&state.State,
		&state.PositionSeconds,
		&state.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("get playback state: %w", err)
	}

	return &state, nil
}

func (r *Repository) SetPlaybackState(
	ctx context.Context,
	partyID uuid.UUID,
	state string,
	position float64,
) (*PlaybackState, error) {

	if state != "playing" && state != "paused" {
		return nil, fmt.Errorf("invalid playback state")
	}

	now := time.Now().UTC()

	_, err := r.db.Exec(
		ctx,
		`
		UPDATE parties
		SET
			playback_state = $2,
			playback_position_seconds = $3,
			playback_updated_at = $4
		WHERE id = $1
		`,
		partyID,
		state,
		position,
		now,
	)

	if err != nil {
		return nil, fmt.Errorf("set playback state: %w", err)
	}

	return &PlaybackState{
		State:           state,
		PositionSeconds: position,
		UpdatedAt:       now,
	}, nil
}
