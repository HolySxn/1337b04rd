package rickandmorty

import (
	"context"
	"encoding/json"
	"fmt"
	"imgBoard/internal/core/domain"
	"net/http"
)

type Character struct {
	Name   string `json:"name"`
	Avatar string `json:"image"`
}

type RickAndMortyService struct {}

func NewRickAndMortyService() *RickAndMortyService {
	return &RickAndMortyService{}
}

func (s *RickAndMortyService) GetCharacter(ctx context.Context, characterID int) (*domain.Character, error) {
	url := fmt.Sprintf("https://rickandmortyapi.com/api/character/%d", characterID)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch character: %w", err)
	}
	defer resp.Body.Close()

	var character Character
	if err := json.NewDecoder(resp.Body).Decode(&character); err != nil {
		return nil, fmt.Errorf("failed to decode character: %w", err)
	}

	return &domain.Character{
		Name:   character.Name,
		Avatar: character.Avatar,
	}, nil
}
