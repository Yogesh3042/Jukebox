package vote

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type UserRepository interface {
	GetUserBySession(
		ctx context.Context,
		partyID uuid.UUID,
		sessionID string,
	) (uuid.UUID, error)
}

type RepositoryInterface interface {
	GetSongParty(
		ctx context.Context,
		songID uuid.UUID,
	) (uuid.UUID, error)

	UpsertVote(
		ctx context.Context,
		songID uuid.UUID,
		userID uuid.UUID,
		vote int,
	) error

	GetVoteScore(
		ctx context.Context,
		songID uuid.UUID,
	) (int64, error)
}

type Service struct {
	repository RepositoryInterface
	users      UserRepository
}

func NewService(
	repository RepositoryInterface,
	users UserRepository,
) *Service {
	return &Service{
		repository: repository,
		users:      users,
	}
}

type VoteRequest struct {
	SessionID string `json:"session_id"`
	Vote      int    `json:"vote"`
}

type VoteResponse struct {
	SongID    uuid.UUID `json:"song_id"`
	VoteScore int64     `json:"vote_score"`
}

func (s *Service) Vote(
	ctx context.Context,
	songID uuid.UUID,
	request VoteRequest,
) (*VoteResponse, error) {

	if request.SessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}

	if request.Vote != 1 && request.Vote != -1 {
		return nil, fmt.Errorf("vote must be 1 or -1")
	}

	partyID, err := s.repository.GetSongParty(
		ctx,
		songID,
	)

	if err != nil {
		return nil, err
	}

	userID, err := s.users.GetUserBySession(
		ctx,
		partyID,
		request.SessionID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"user is not part of this party",
		)
	}

	err = s.repository.UpsertVote(
		ctx,
		songID,
		userID,
		request.Vote,
	)

	if err != nil {
		return nil, err
	}

	score, err := s.repository.GetVoteScore(
		ctx,
		songID,
	)

	if err != nil {
		return nil, err
	}

	return &VoteResponse{
		SongID:    songID,
		VoteScore: score,
	}, nil
}
