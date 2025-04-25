package service

import (
	"context"
	"imgBoard/internal/core/domain"
	"imgBoard/internal/port"
	"log/slog"
)

type SessionService struct {
	repo         port.SessionRepo
	rickandmorty port.RickAndMortyService
	logger       *slog.Logger
}

func NewSessionService(logger *slog.Logger, s port.SessionRepo, rickandmorty port.RickAndMortyService) *SessionService {
	return &SessionService{
		repo:   s,
		logger: logger,
		rickandmorty: rickandmorty,
	}
}

func (s *SessionService) CreateSession(ctx context.Context) (string, error) {
	s.rickandmorty.GetCharacter(ctx, id)

	s.logger.Debug("Creating new session",
		"id", "kldjfklsjf_33er",
		"name", "Rick",
		"avatar_id", 1)

	session := domain.Session{
		Name:     "Rick",
		AvatarID: "1",
	}

	id, err := s.repo.AddSession(ctx, session)
	if err != nil {
		s.logger.Error("Failed to create session", "error", err)
		return "", err
	}

	s.logger.Info("Session created")
	return id, nil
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
