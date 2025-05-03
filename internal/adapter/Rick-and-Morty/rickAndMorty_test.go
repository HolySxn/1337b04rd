package rickandmorty

import (
	"context"
	"log/slog"
	"os"
	"testing"
)

func TestGetCahracter(t *testing.T) {
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	rickAndMortyService := NewRickAndMortyService(logger)

	id := 1
	character, err := rickAndMortyService.GetCharacter(ctx, id)
	if err != nil {
		t.Fatalf("Failed to get character: %v", err)
	}

	if character == nil {
		t.Fatal("Expected character to be non-nil")
	}
	if character.Name != "Rick Sanchez" {
		t.Errorf("Expected character name to be 'Rick Sanchez', got '%s'", character.Name)
	}
	if character.Avatar != "https://rickandmortyapi.com/api/character/avatar/1.jpeg" {
		t.Errorf("Expected character avatar to be 'https://rickandmortyapi.com/api/character/avatar/1.jpeg', got '%s'", character.Avatar)
	}
	t.Log(character)
}
