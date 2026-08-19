package song

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type PartyRepository interface {
	FindPartyByCode(
		ctx context.Context,
		partyCode string,
	) (uuid.UUID, error)
}

type Service struct {
	repository      *Repository
	partyRepository PartyRepository
}

func NewService(
	repository *Repository,
	partyRepository PartyRepository,
) *Service {
	return &Service{
		repository:      repository,
		partyRepository: partyRepository,
	}
}

type AddSongRequest struct {
	VideoID         string `json:"video_id"`
	Title           string `json:"title"`
	ThumbnailURL    string `json:"thumbnail_url"`
	DurationSeconds int    `json:"duration_seconds"`
	SessionID       string `json:"session_id"`
}

func (s *Service) RemoveSong(
	ctx context.Context,
	partyCode string,
	songID uuid.UUID,
	sessionID string,
) error {
	partyCode = strings.ToUpper(strings.TrimSpace(partyCode))
	if partyCode == "" || sessionID == "" {
		return fmt.Errorf("party code and session_id are required")
	}

	partyID, err := s.partyRepository.FindPartyByCode(ctx, partyCode)
	if err != nil {
		return fmt.Errorf("party not found")
	}

	if _, err := s.findUserBySession(ctx, partyID, sessionID); err != nil {
		return err
	}

	return s.repository.RemoveQueuedSong(ctx, partyID, songID)
}

func (s *Service) AddSong(
	ctx context.Context,
	partyCode string,
	request AddSongRequest,
) (*Song, error) {

	partyCode = strings.ToUpper(strings.TrimSpace(partyCode))

	if partyCode == "" {
		return nil, fmt.Errorf("party code is required")
	}

	partyID, err := s.partyRepository.FindPartyByCode(
		ctx,
		partyCode,
	)

	if err != nil {
		return nil, fmt.Errorf("party not found")
	}

	if request.VideoID == "" {
		return nil, fmt.Errorf("video_id is required")
	}

	if request.Title == "" {
		return nil, fmt.Errorf("title is required")
	}

	if request.SessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}

	userID, err := s.findUserBySession(
		ctx,
		partyID,
		request.SessionID,
	)

	if err != nil {
		return nil, err
	}

	return s.repository.CreateSong(
		ctx,
		partyID,
		request.VideoID,
		request.Title,
		request.ThumbnailURL,
		request.DurationSeconds,
		userID,
	)
}

func (s *Service) GetQueue(
	ctx context.Context,
	partyCode string,
) ([]Song, error) {

	partyCode = strings.ToUpper(strings.TrimSpace(partyCode))

	partyID, err := s.partyRepository.FindPartyByCode(
		ctx,
		partyCode,
	)

	if err != nil {
		return nil, fmt.Errorf("party not found")
	}

	return s.repository.GetQueue(
		ctx,
		partyID,
	)
}

func (s *Service) StartSong(
	ctx context.Context,
	partyCode string,
	songID uuid.UUID,
) (*Song, error) {

	partyCode = strings.ToUpper(
		strings.TrimSpace(partyCode),
	)

	if partyCode == "" {
		return nil, fmt.Errorf(
			"party code is required",
		)
	}

	partyID, err := s.partyRepository.FindPartyByCode(
		ctx,
		partyCode,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"party not found",
		)
	}

	return s.repository.StartSong(
		ctx,
		partyID,
		songID,
	)
}

func (s *Service) StartNext(
	ctx context.Context,
	partyCode string,
) (*Song, error) {

	partyCode = strings.ToUpper(strings.TrimSpace(partyCode))

	partyID, err := s.partyRepository.FindPartyByCode(
		ctx,
		partyCode,
	)

	if err != nil {
		return nil, fmt.Errorf("party not found")
	}

	return s.repository.StartNextSong(
		ctx,
		partyID,
	)
}

func (s *Service) CurrentSong(
	ctx context.Context,
	partyCode string,
) (*Song, error) {

	partyCode = strings.ToUpper(strings.TrimSpace(partyCode))

	partyID, err := s.partyRepository.FindPartyByCode(
		ctx,
		partyCode,
	)

	if err != nil {
		return nil, fmt.Errorf("party not found")
	}

	return s.repository.GetCurrentSong(
		ctx,
		partyID,
	)
}

func (s *Service) Pause(
	ctx context.Context,
	partyCode string,
	songID uuid.UUID,
) error {

	partyCode = strings.ToUpper(strings.TrimSpace(partyCode))

	partyID, err := s.partyRepository.FindPartyByCode(
		ctx,
		partyCode,
	)

	if err != nil {
		return fmt.Errorf("party not found")
	}

	return s.repository.PauseCurrentSong(
		ctx,
		partyID,
		songID,
	)
}

func (s *Service) Resume(
	ctx context.Context,
	partyCode string,
	songID uuid.UUID,
) error {

	partyCode = strings.ToUpper(strings.TrimSpace(partyCode))

	partyID, err := s.partyRepository.FindPartyByCode(
		ctx,
		partyCode,
	)

	if err != nil {
		return fmt.Errorf("party not found")
	}

	return s.repository.ResumeCurrentSong(
		ctx,
		partyID,
		songID,
	)
}

type userRepository interface {
	GetUserBySession(
		ctx context.Context,
		partyID uuid.UUID,
		sessionID string,
	) (uuid.UUID, error)
}

func (s *Service) findUserBySession(
	ctx context.Context,
	partyID uuid.UUID,
	sessionID string,
) (uuid.UUID, error) {

	repo, ok := s.partyRepository.(userRepository)

	if !ok {
		return uuid.Nil, fmt.Errorf(
			"party repository does not support user lookup",
		)
	}

	return repo.GetUserBySession(
		ctx,
		partyID,
		sessionID,
	)
}
