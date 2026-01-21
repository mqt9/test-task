package permissionsservice

import (
	"context"
	"math/rand"
	"time"
)

type PermissionsService struct{}

func New() *PermissionsService {
	return &PermissionsService{}
}

func (m *PermissionsService) CheckAccess(ctx context.Context, userId string) (bool, error) {
	time.Sleep(time.Duration(rand.Intn(250)) * time.Millisecond) // симуляция нестабильного сервиса
	return true, nil
}
