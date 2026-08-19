package song

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type Song struct {
	ID                      uuid.UUID  `json:"id"`
	PartyID                 uuid.UUID  `json:"party_id"`
	YouTubeVideoID          string     `json:"youtube_video_id"`
	Title                   string     `json:"title"`
	ThumbnailURL            string     `json:"thumbnail_url"`
	DurationSeconds         int        `json:"duration_seconds"`
	Status                  string     `json:"status"`
	AddedBy                 uuid.UUID  `json:"added_by"`
	CreatedAt               time.Time  `json:"created_at"`
	StartedAt               *time.Time `json:"started_at,omitempty"`
	FinishedAt              *time.Time `json:"finished_at"`
	PausedAt                *time.Time `json:"paused_at,omitempty"`
	PlaybackPositionSeconds float64    `json:"playback_position_seconds"`
	VoteScore               int64      `json:"vote_score"`
}

func (r *Repository) CreateSong(
	ctx context.Context,
	partyID uuid.UUID,
	videoID string,
	title string,
	thumbnailURL string,
	durationSeconds int,
	addedBy uuid.UUID,
) (*Song, error) {

	var song Song

	query := `
		INSERT INTO songs (
			party_id,
			youtube_video_id,
			title,
			thumbnail_url,
			duration_seconds,
			status,
			added_by
		)
		VALUES ($1, $2, $3, $4, $5, 'queued', $6)
		RETURNING
			id,
			party_id,
			youtube_video_id,
			title,
			thumbnail_url,
			duration_seconds,
			status,
			added_by,
			created_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		partyID,
		videoID,
		title,
		thumbnailURL,
		durationSeconds,
		addedBy,
	).Scan(
		&song.ID,
		&song.PartyID,
		&song.YouTubeVideoID,
		&song.Title,
		&song.ThumbnailURL,
		&song.DurationSeconds,
		&song.Status,
		&song.AddedBy,
		&song.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create song: %w", err)
	}

	return &song, nil
}

func (r *Repository) GetQueue(
	ctx context.Context,
	partyID uuid.UUID,
) ([]Song, error) {

	query := `
		SELECT
			s.id,
			s.party_id,
			s.youtube_video_id,
			s.title,
			s.thumbnail_url,
			s.duration_seconds,
			s.status,
			s.added_by,
			s.created_at,
			COALESCE(SUM(v.vote), 0) AS vote_score
		FROM songs s
		LEFT JOIN votes v
			ON v.song_id = s.id
		WHERE s.party_id = $1
		  AND s.status = 'queued'
		GROUP BY
			s.id,
			s.party_id,
			s.youtube_video_id,
			s.title,
			s.thumbnail_url,
			s.duration_seconds,
			s.status,
			s.added_by,
			s.created_at
		ORDER BY
			vote_score DESC,
			s.created_at ASC
	`

	rows, err := r.db.Query(ctx, query, partyID)
	if err != nil {
		return nil, fmt.Errorf("get queue: %w", err)
	}
	defer rows.Close()

	songs := make([]Song, 0)

	for rows.Next() {
		var song Song

		err := rows.Scan(
			&song.ID,
			&song.PartyID,
			&song.YouTubeVideoID,
			&song.Title,
			&song.ThumbnailURL,
			&song.DurationSeconds,
			&song.Status,
			&song.AddedBy,
			&song.CreatedAt,
			&song.VoteScore,
		)

		if err != nil {
			return nil, fmt.Errorf("scan song: %w", err)
		}

		songs = append(songs, song)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate songs: %w", err)
	}

	return songs, nil
}

func (r *Repository) RemoveQueuedSong(
	ctx context.Context,
	partyID uuid.UUID,
	songID uuid.UUID,
) error {
	result, err := r.db.Exec(
		ctx,
		`DELETE FROM songs
		 WHERE id = $1
		 AND party_id = $2
		 AND status = 'queued'`,
		songID,
		partyID,
	)
	if err != nil {
		return fmt.Errorf("remove queued song: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("song cannot be removed")
	}
	return nil
}

func (r *Repository) GetCurrentSong(
	ctx context.Context,
	partyID uuid.UUID,
) (*Song, error) {

	var song Song

	query := `
		SELECT
			s.id,
			s.party_id,
			s.youtube_video_id,
			s.title,
			s.thumbnail_url,
			s.duration_seconds,
			s.status,
			s.added_by,
			s.created_at,
			s.started_at,
			s.paused_at,

			CASE
				WHEN s.status = 'paused'
					THEN EXTRACT(EPOCH FROM (s.paused_at - s.started_at))
				WHEN s.status = 'playing'
					THEN EXTRACT(EPOCH FROM (NOW() - s.started_at))
				ELSE 0
			END AS playback_position,

			COALESCE(SUM(v.vote), 0) AS vote_score

		FROM songs s

		LEFT JOIN votes v
			ON v.song_id = s.id

		WHERE s.party_id = $1
		  AND s.status IN ('playing', 'paused')

		GROUP BY
			s.id,
			s.party_id,
			s.youtube_video_id,
			s.title,
			s.thumbnail_url,
			s.duration_seconds,
			s.status,
			s.added_by,
			s.created_at,
			s.started_at,
			s.paused_at

		ORDER BY s.started_at DESC
		LIMIT 1
	`

	err := r.db.QueryRow(
		ctx,
		query,
		partyID,
	).Scan(
		&song.ID,
		&song.PartyID,
		&song.YouTubeVideoID,
		&song.Title,
		&song.ThumbnailURL,
		&song.DurationSeconds,
		&song.Status,
		&song.AddedBy,
		&song.CreatedAt,
		&song.StartedAt,
		&song.PausedAt,
		&song.PlaybackPositionSeconds,
		&song.VoteScore,
	)

	if err != nil {
		return nil, nil
	}

	return &song, nil
}

func (r *Repository) StartSong(
	ctx context.Context,
	partyID uuid.UUID,
	songID uuid.UUID,
) (*Song, error) {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin playback transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(
		ctx,
		`
		UPDATE songs
		SET
			status = 'played',
			finished_at = NOW(),
			paused_at = NULL
		WHERE party_id = $1
		  AND status IN ('playing', 'paused')
		`,
		partyID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"finish current song: %w",
			err,
		)
	}

	var song Song

	err = tx.QueryRow(
		ctx,
		`
		UPDATE songs
		SET
			status = 'playing',
			started_at = NOW(),
			paused_at = NULL,
			finished_at = NULL
		WHERE id = $1
		  AND party_id = $2
		  AND status = 'queued'
		RETURNING
			id,
			party_id,
			youtube_video_id,
			title,
			thumbnail_url,
			duration_seconds,
			status,
			added_by,
			created_at,
			started_at,
			paused_at,
			0::double precision,
			0::bigint
		`,
		songID,
		partyID,
	).Scan(
		&song.ID,
		&song.PartyID,
		&song.YouTubeVideoID,
		&song.Title,
		&song.ThumbnailURL,
		&song.DurationSeconds,
		&song.Status,
		&song.AddedBy,
		&song.CreatedAt,
		&song.StartedAt,
		&song.PausedAt,
		&song.PlaybackPositionSeconds,
		&song.VoteScore,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"start selected song: %w",
			err,
		)
	}

	_, err = tx.Exec(
		ctx,
		`
		INSERT INTO songs (
			party_id,
			youtube_video_id,
			title,
			thumbnail_url,
			duration_seconds,
			status,
			added_by
		)
		VALUES ($1, $2, $3, $4, $5, 'queued', $6)
		`,
		song.PartyID,
		song.YouTubeVideoID,
		song.Title,
		song.ThumbnailURL,
		song.DurationSeconds,
		song.AddedBy,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"requeue selected song: %w",
			err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf(
			"commit selected song: %w",
			err,
		)
	}

	return &song, nil
}

func (r *Repository) StartNextSong(
	ctx context.Context,
	partyID uuid.UUID,
) (*Song, error) {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin playback transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Finish current song, if any.
	_, err = tx.Exec(
		ctx,
		`
		UPDATE songs
		SET
			status = 'played',
			finished_at = NOW(),
			paused_at = NULL
		WHERE party_id = $1
		  AND status = 'playing'
		`,
		partyID,
	)
	if err != nil {
		return nil, fmt.Errorf("finish current song: %w", err)
	}

	// Pick the highest-voted queued song.
	var songID uuid.UUID

	err = tx.QueryRow(
		ctx,
		`
		SELECT s.id
		FROM songs s
		WHERE s.party_id = $1
		  AND s.status = 'queued'
		ORDER BY
			(
				SELECT COALESCE(SUM(v.vote), 0)
				FROM votes v
				WHERE v.song_id = s.id
			) DESC,
			s.created_at ASC
		LIMIT 1
		FOR UPDATE
		`,
		partyID,
	).Scan(&songID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no queued songs")
		}
		return nil, fmt.Errorf("find next queued song: %w", err)
	}

	// Mark selected song as playing.
	_, err = tx.Exec(
		ctx,
		`
		UPDATE songs
		SET
			status = 'playing',
			started_at = NOW(),
			paused_at = NULL,
			finished_at = NULL
		WHERE id = $1
		`,
		songID,
	)
	if err != nil {
		return nil, fmt.Errorf("start song: %w", err)
	}

	var song Song

	err = tx.QueryRow(
		ctx,
		`
		SELECT
			s.id,
			s.party_id,
			s.youtube_video_id,
			s.title,
			s.thumbnail_url,
			s.duration_seconds,
			s.status,
			s.added_by,
			s.created_at,
			COALESCE(
				(
					SELECT SUM(v.vote)
					FROM votes v
					WHERE v.song_id = s.id
				),
				0
			) AS vote_score
		FROM songs s
		WHERE s.id = $1
		`,
		songID,
	).Scan(
		&song.ID,
		&song.PartyID,
		&song.YouTubeVideoID,
		&song.Title,
		&song.ThumbnailURL,
		&song.DurationSeconds,
		&song.Status,
		&song.AddedBy,
		&song.CreatedAt,
		&song.VoteScore,
	)
	if err != nil {
		return nil, fmt.Errorf("load started song: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit playback: %w", err)
	}

	return &song, nil
}

func (r *Repository) PauseCurrentSong(
	ctx context.Context,
	partyID uuid.UUID,
	songID uuid.UUID,
) error {

	result, err := r.db.Exec(
		ctx,
		`
		UPDATE songs
		SET
			status = 'paused',
			paused_at = NOW()
		WHERE id = $1
		  AND party_id = $2
		  AND status = 'playing'
		`,
		songID,
		partyID,
	)

	if err != nil {
		return fmt.Errorf("pause song: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("song is not currently playing")
	}

	return nil
}

func (r *Repository) ResumeCurrentSong(
	ctx context.Context,
	partyID uuid.UUID,
	songID uuid.UUID,
) error {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin resume transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var startedAt time.Time
	var pausedAt time.Time

	fmt.Printf("START NEXT partyID=%s\n", partyID)
	err = tx.QueryRow(
		ctx,
		`
		SELECT
			started_at,
			paused_at
		FROM songs
		WHERE id = $1
		  AND party_id = $2
		  AND status = 'paused'
		FOR UPDATE
		`,
		songID,
		partyID,
	).Scan(
		&startedAt,
		&pausedAt,
	)

	if err != nil {
		return fmt.Errorf("song is not paused")
	}

	pausedDuration := pausedAt.Sub(startedAt)

	newStartedAt := time.Now().Add(-pausedDuration)

	_, err = tx.Exec(
		ctx,
		`
		UPDATE songs
		SET
			status = 'playing',
			started_at = $1,
			paused_at = NULL
		WHERE id = $2
		  AND party_id = $3
		`,
		newStartedAt,
		songID,
		partyID,
	)

	if err != nil {
		return fmt.Errorf("resume song: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit resume: %w", err)
	}

	return nil
}
