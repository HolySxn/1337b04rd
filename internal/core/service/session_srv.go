package service

import (
	"context"
	"log/slog"

	"imgBoard/internal/core/domain"
	"imgBoard/internal/port"
)

type SessionService struct {
	repo            port.SessionRepo
	rickandmorty    port.RickAndMortyService
	characterPicker CharacterPicker
	logger          *slog.Logger
}

type CharacterPicker interface {
	GetNextID() int
}

func NewSessionService(
	logger *slog.Logger,
	s port.SessionRepo,
	rickandmorty port.RickAndMortyService,
	characterPicker CharacterPicker,
) *SessionService {
	return &SessionService{
		repo:            s,
		logger:          logger,
		rickandmorty:    rickandmorty,
		characterPicker: characterPicker,
	}
}

func (s *SessionService) CreateSession(ctx context.Context) (string, error) {
	charID := s.characterPicker.GetNextID()
	character, err := s.rickandmorty.GetCharacter(ctx, charID)
	slog.Debug("Getting character", "character", character)

	if err != nil {
		s.logger.Error("Failed to get character", "error", err)
		return "", err
	}

	s.logger.Debug("Creating new session")

	session := domain.Session{
		Name:      character.Name,
		AvatarURL: character.Avatar,
	}

	sessionID, err := s.repo.AddSession(ctx, session)
	if err != nil {
		s.logger.Error("Failed to create session", "error", err)
		return "", err
	}

	s.logger.Info("Session created")
	return sessionID, nil
}

func (s *SessionService) GetSession(ctx context.Context, sessionID string) (*domain.Session, error) {
	s.logger.Debug("Getting session",
		"session_id", sessionID)

	session, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		s.logger.Error("Failed to get session", "error", err)
		return nil, err
	}

	s.logger.Info("Session retrieved")
	return session, nil
}

func (s *SessionService) UpdateName(ctx context.Context, newName string) error {
	return s.repo.UpdateName(ctx, newName)
}
