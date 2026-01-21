package userservice

import (
	"context"
	"errors"
	"fmt"
	"test-task/internal/domain/models"
	"time"
)

type UserService struct {
	counter int
}

func New() *UserService {
	return &UserService{}
}

func (m *UserService) GetUser(ctx context.Context, userId string) (models.User, error) {
	time.Sleep(10 * time.Millisecond)
	m.counter++
	if m.counter >= 3 {
		m.counter = 0
		return models.User{}, errors.New("ошибка провайдера") //  вызываем ошибку на каждый 3 запрос
	}

	return models.User{ID: userId, Name: fmt.Sprintf("User_%s", userId)}, nil
}
