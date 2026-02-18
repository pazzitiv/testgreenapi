package api

import (
	"context"

	"testProjectGreenAPI/internal/entity"
)

type GreenAPIUsecases interface {
	GetSettings(ctx context.Context, instanceId string) (*entity.Settings, error)
}
