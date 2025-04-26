package port

import (
	"context"
	"imgBoard/internal/core/domain"
)

type SessionRepo interface {
	AddSession(ctx context.Context, session domain.Session) (string, error)
	GetSession(ctx context.Context, id string) (*domain.Session, error)
}

type SessionService interface {
	GetSession(ctx context.Context, sessionID string) (*domain.Session, error)
	CreateSession(ctx context.Context) (string, error)
}

type RickAndMortyService interface {
	GetCharacter(ctx context.Context, id int) (*domain.Character, error)
}
