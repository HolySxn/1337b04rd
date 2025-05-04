package rickandmorty

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"imgBoard/internal/core/domain"
)

type Character struct {
	Name   string `json:"name"`
	Avatar string `json:"image"`
}

type RickAndMortyService struct {
	logger *slog.Logger
	client *http.Client
}

func NewRickAndMortyService(logger *slog.Logger) *RickAndMortyService {
	customClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Skip TLS verification
		},
	}

	return &RickAndMortyService{
		logger: logger,
		client: customClient,
	}
}

func (s *RickAndMortyService) GetCharacter(ctx context.Context, characterID int) (*domain.Character, error) {
	url := fmt.Sprintf("https://rickandmortyapi.com/api/character/%d", characterID)
	s.logger.Info("Fetching character", "characterID", characterID, "url", url)

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := s.client.Do(req)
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
