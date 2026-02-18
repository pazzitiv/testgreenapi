package usecase

import (
	"context"
	"fmt"

	"testProjectGreenAPI/internal/entity"
)

func NewGreenAPIInteractor() *greenAPIInteractor {
	return &greenAPIInteractor{}
}

type greenAPIInteractor struct {
}

func (g *greenAPIInteractor) GetSettings(ctx context.Context, instanceId string) (*entity.Settings, error) {
	if instanceId == "" {
		return nil, fmt.Errorf("greenAPIInteractor.GetSettings: %w", ErrInvalidRequest)
	}

	return &entity.Settings{
		Setting1: "settings 1",
		Setting2: "settings 2",
	}, nil
}
