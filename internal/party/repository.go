package party

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

type PartyDetails struct {
	PartyID   uuid.UUID
	PartyCode string
	Status    string
	UserCount int64
}

type PartyUser struct {
	UserID    uuid.UUID `json:"user_id"`
	Name      string    `json:"name"`
	IsCreator bool      `json:"is_creator"`
	JoinedAt  time.Time `json:"joined_at"`
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) CreateParty(
	ctx context.Context,
	partyCode string,
) (uuid.UUID, error) {

	var partyID uuid.UUID

	query := `
		INSERT INTO parties (party_code)
		VALUES ($1)
		RETURNING id
	`

	err := r.db.QueryRow(
		ctx,
		query,
		partyCode,
	).Scan(&partyID)

	if err != nil {
		return uuid.Nil, fmt.Errorf("create party: %w", err)
	}

	return partyID, nil
}

func (r *Repository) AddUser(
	ctx context.Context,
	partyID uuid.UUID,
	sessionID string,
	name string,
	isCreator bool,
) (uuid.UUID, error) {

	var userID uuid.UUID

	query := `
		INSERT INTO party_users (
			party_id,
			session_id,
			name,
			is_creator
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.db.QueryRow(
		ctx,
		query,
		partyID,
		sessionID,
		name,
		isCreator,
	).Scan(&userID)

	if err != nil {
		return uuid.Nil, fmt.Errorf("add party user: %w", err)
	}

	return userID, nil
}

func (r *Repository) FindPartyByCode(
	ctx context.Context,
	partyCode string,
) (uuid.UUID, error) {

	var partyID uuid.UUID

	query := `
		SELECT id
		FROM parties
		WHERE party_code = $1
	`

	err := r.db.QueryRow(
		ctx,
		query,
		partyCode,
	).Scan(&partyID)

	if err != nil {
		return uuid.Nil, fmt.Errorf("find party by code: %w", err)
	}

	return partyID, nil
}

func (r *Repository) GetPartyDetails(
	ctx context.Context,
	partyCode string,
) (*PartyDetails, error) {

	var party PartyDetails

	query := `
		SELECT
			p.id,
			p.party_code,
			p.status,
			COUNT(pu.id)::bigint AS user_count
		FROM parties p
		LEFT JOIN party_users pu
			ON pu.party_id = p.id
		WHERE p.party_code = $1
		GROUP BY
			p.id,
			p.party_code,
			p.status
	`

	err := r.db.QueryRow(
		ctx,
		query,
		partyCode,
	).Scan(
		&party.PartyID,
		&party.PartyCode,
		&party.Status,
		&party.UserCount,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"get party details: %w",
			err,
		)
	}

	return &party, nil
}
func (r *Repository) GetPartyUsers(
	ctx context.Context,
	partyID uuid.UUID,
) ([]PartyUser, error) {

	query := `
		SELECT
			id,
			name,
			is_creator,
			joined_at
		FROM party_users
		WHERE party_id = $1
		ORDER BY joined_at ASC
	`

	rows, err := r.db.Query(ctx, query, partyID)
	if err != nil {
		return nil, fmt.Errorf("get party users: %w", err)
	}
	defer rows.Close()

	var users []PartyUser

	for rows.Next() {
		var user PartyUser

		if err := rows.Scan(
			&user.UserID,
			&user.Name,
			&user.IsCreator,
			&user.JoinedAt,
		); err != nil {
			return nil, fmt.Errorf("scan party user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate party users: %w", err)
	}

	return users, nil
}

func (r *Repository) GetUserBySession(
	ctx context.Context,
	partyID uuid.UUID,
	sessionID string,
) (uuid.UUID, error) {

	var userID uuid.UUID

	query := `
		SELECT id
		FROM party_users
		WHERE party_id = $1
		AND session_id = $2
	`

	err := r.db.QueryRow(
		ctx,
		query,
		partyID,
		sessionID,
	).Scan(&userID)

	if err != nil {
		return uuid.Nil, fmt.Errorf(
			"user not found in party",
		)
	}

	return userID, nil
}

func (r *Repository) IsCreator(
	ctx context.Context,
	partyID uuid.UUID,
	sessionID string,
) (bool, error) {

	var isCreator bool

	err := r.db.QueryRow(
		ctx,
		`SELECT is_creator
		 FROM party_users
		 WHERE party_id = $1
		 AND session_id = $2`,
		partyID,
		sessionID,
	).Scan(&isCreator)

	if err != nil {
		return false, fmt.Errorf("user not found in party: %w", err)
	}

	return isCreator, nil
}
