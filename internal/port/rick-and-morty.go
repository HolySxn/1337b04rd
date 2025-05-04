package port

import (
	"context"

	"imgBoard/internal/core/domain"
)

type RickAndMortyService interface {
	GetCharacter(ctx context.Context, id int) (*domain.Character, error)
}
