package rickandmorty

import (
	"context"
	"encoding/json"
	"fmt"
	"imgBoard/internal/core/domain"
	"log/slog"
	"net/http"
)

type Character struct {
	Name   string `json:"name"`
	Avatar string `json:"image"`
}

type RickAndMortyService struct {
	logger *slog.Logger
}

func NewRickAndMortyService(logger *slog.Logger) *RickAndMortyService {
	return &RickAndMortyService{
		logger: logger,
	}
}

func (s *RickAndMortyService) GetCharacter(ctx context.Context, characterID int) (*domain.Character, error) {
	url := fmt.Sprintf("https://rickandmortyapi.com/api/character/%d", characterID)
	s.logger.Info("Fetching character", "characterID", characterID, "url", url)

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		s.logger.Error("Failed to fetch character", "characterID", characterID, "error", err)
		return nil, fmt.Errorf("failed to fetch character: %w", err)
	}
	defer resp.Body.Close()

	var character Character
	if err := json.NewDecoder(resp.Body).Decode(&character); err != nil {
		s.logger.Error("Failed to decode character", "characterID", characterID, "error", err)
		return nil, fmt.Errorf("failed to decode character: %w", err)
	}

	s.logger.Info("Successfully fetched character", "characterID", characterID, "name", character.Name)
	return &domain.Character{
		Name:   character.Name,
		Avatar: character.Avatar,
	}, nil
}
