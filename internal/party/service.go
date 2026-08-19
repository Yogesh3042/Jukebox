package party

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/google/uuid"
	"github.com/yogesh3042/jukebox/internal/song"
)

const partyCodeLength = 6

const partyCodeCharacters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

type Service struct {
	repository     *Repository
	songRepository *song.Repository
}

func NewService(
	repository *Repository,
	songRepository *song.Repository,
) *Service {
	return &Service{
		repository:     repository,
		songRepository: songRepository,
	}
}

type CreatePartyResult struct {
	PartyID   uuid.UUID `json:"party_id"`
	PartyCode string    `json:"party_code"`
	UserID    uuid.UUID `json:"user_id"`
	SessionID string    `json:"session_id"`
	Name      string    `json:"name"`
	IsCreator bool      `json:"is_creator"`
}

type JoinPartyRequest struct {
	PartyCode string `json:"party_code"`
	Name      string `json:"name"`
}

type PartyDetailsResponse struct {
	PartyID     uuid.UUID   `json:"party_id"`
	PartyCode   string      `json:"party_code"`
	Status      string      `json:"status"`
	UserCount   int64       `json:"user_count"`
	Users       []PartyUser `json:"users"`
	CurrentSong *song.Song  `json:"current_song"`
	Queue       []song.Song `json:"queue"`
}

func (s *Service) CreateParty(
	ctx context.Context,
	name string,
) (*CreatePartyResult, error) {

	name = strings.TrimSpace(name)

	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	partyCode, err := generatePartyCode()
	if err != nil {
		return nil, err
	}

	partyID, err := s.repository.CreateParty(
		ctx,
		partyCode,
	)
	if err != nil {
		return nil, err
	}

	sessionID := uuid.NewString()

	userID, err := s.repository.AddUser(
		ctx,
		partyID,
		sessionID,
		name,
		true,
	)
	if err != nil {
		return nil, err
	}

	return &CreatePartyResult{
		PartyID:   partyID,
		PartyCode: partyCode,
		UserID:    userID,
		SessionID: sessionID,
		Name:      name,
		IsCreator: true,
	}, nil
}

func (s *Service) JoinParty(
	ctx context.Context,
	partyCode string,
	name string,
) (*CreatePartyResult, error) {

	partyCode = strings.ToUpper(
		strings.TrimSpace(partyCode),
	)

	name = strings.TrimSpace(name)

	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	if len(partyCode) != partyCodeLength {
		return nil, fmt.Errorf("invalid party code")
	}

	party, err := s.repository.GetPartyDetails(
		ctx,
		partyCode,
	)
	if err != nil {
		return nil, fmt.Errorf("party not found")
	}

	sessionID := uuid.NewString()

	userID, err := s.repository.AddUser(
		ctx,
		party.PartyID,
		sessionID,
		name,
		false,
	)
	if err != nil {
		return nil, err
	}

	return &CreatePartyResult{
		PartyID:   party.PartyID,
		PartyCode: partyCode,
		UserID:    userID,
		SessionID: sessionID,
		Name:      name,
		IsCreator: false,
	}, nil
}

func (s *Service) GetPartyDetails(
	ctx context.Context,
	partyCode string,
) (*PartyDetailsResponse, error) {

	partyCode = strings.ToUpper(
		strings.TrimSpace(partyCode),
	)

	partyDetails, err := s.repository.GetPartyDetails(
		ctx,
		partyCode,
	)
	if err != nil {
		return nil, fmt.Errorf("party not found")
	}

	users, err := s.repository.GetPartyUsers(
		ctx,
		partyDetails.PartyID,
	)
	if err != nil {
		return nil, err
	}

	currentSong, err := s.songRepository.GetCurrentSong(
		ctx,
		partyDetails.PartyID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"get current song: %w",
			err,
		)
	}

	queue, err := s.songRepository.GetQueue(
		ctx,
		partyDetails.PartyID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"get queue: %w",
			err,
		)
	}

	return &PartyDetailsResponse{
		PartyID:     partyDetails.PartyID,
		PartyCode:   partyDetails.PartyCode,
		Status:      partyDetails.Status,
		UserCount:   partyDetails.UserCount,
		Users:       users,
		CurrentSong: currentSong,
		Queue:       queue,
	}, nil
}
func (s *Service) CanToggle(
	ctx context.Context,
	partyCode string,
	sessionID string,
) (bool, error) {

	partyCode = strings.ToUpper(strings.TrimSpace(partyCode))

	party, err := s.repository.GetPartyDetails(
		ctx,
		partyCode,
	)
	if err != nil {
		return false, fmt.Errorf("party not found")
	}

	return s.repository.IsCreator(
		ctx,
		party.PartyID,
		sessionID,
	)
}

func generatePartyCode() (string, error) {

	var builder strings.Builder

	for i := 0; i < partyCodeLength; i++ {

		index, err := rand.Int(
			rand.Reader,
			big.NewInt(int64(len(partyCodeCharacters))),
		)
		if err != nil {
			return "", fmt.Errorf(
				"generate party code: %w",
				err,
			)
		}

		builder.WriteByte(
			partyCodeCharacters[index.Int64()],
		)
	}

	return builder.String(), nil
}
