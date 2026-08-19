package vote

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type Vote struct {
	ID        uuid.UUID `json:"id"`
	SongID    uuid.UUID `json:"song_id"`
	UserID    uuid.UUID `json:"user_id"`
	Vote      int       `json:"vote"`
	CreatedAt string    `json:"created_at"`
}

func (r *Repository) GetSongParty(
	ctx context.Context,
	songID uuid.UUID,
) (uuid.UUID, error) {

	var partyID uuid.UUID

	err := r.db.QueryRow(
		ctx,
		`SELECT party_id FROM songs WHERE id = $1`,
		songID,
	).Scan(&partyID)

	if err != nil {
		return uuid.Nil, fmt.Errorf("song not found")
	}

	return partyID, nil
}

func (r *Repository) UpsertVote(
	ctx context.Context,
	songID uuid.UUID,
	userID uuid.UUID,
	voteValue int,
) error {

	_, err := r.db.Exec(
		ctx,
		`
		INSERT INTO votes (
			song_id,
			user_id,
			vote
		)
		VALUES ($1, $2, $3)
		ON CONFLICT (song_id, user_id)
		DO UPDATE SET
			vote = EXCLUDED.vote
		`,
		songID,
		userID,
		voteValue,
	)

	if err != nil {
		return fmt.Errorf("save vote: %w", err)
	}

	return nil
}

func (r *Repository) GetVoteScore(
	ctx context.Context,
	songID uuid.UUID,
) (int64, error) {

	var score int64

	err := r.db.QueryRow(
		ctx,
		`
		SELECT COALESCE(SUM(vote), 0)
		FROM votes
		WHERE song_id = $1
		`,
		songID,
	).Scan(&score)

	if err != nil {
		return 0, fmt.Errorf("get vote score: %w", err)
	}

	return score, nil
}
