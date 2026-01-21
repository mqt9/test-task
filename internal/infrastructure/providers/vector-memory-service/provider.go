package vectormemoryservice

import (
	"context"
	"math/rand"
	"time"
)

type VectorMemory struct{}

func New() *VectorMemory {
	return &VectorMemory{}
}

func (m *VectorMemory) GetContext(ctx context.Context, userId string) (string, error) {
	time.Sleep(time.Duration(rand.Intn(300)) * time.Millisecond) // симуляция нестабильного сервиса
	return "vector context", nil
}
