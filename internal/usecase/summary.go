package usecase

import (
	"context"
	"errors"
	"log"
	"sync"
	"test-task/internal/domain/models"
	"time"

	permissionsservice "test-task/internal/infrastructure/providers/permissions-service"
	userservice "test-task/internal/infrastructure/providers/user-service"
	vectormemoryservice "test-task/internal/infrastructure/providers/vector-memory-service"
)

type ChatSummaryUseCase struct {
	userSvc   *userservice.UserService
	permSvc   *permissionsservice.PermissionsService
	vectorSvc *vectormemoryservice.VectorMemory
}

func NewChatSummaryUseCase(
	u *userservice.UserService,
	p *permissionsservice.PermissionsService,
	v *vectormemoryservice.VectorMemory,
) *ChatSummaryUseCase {
	return &ChatSummaryUseCase{
		userSvc:   u,
		permSvc:   p,
		vectorSvc: v,
	}
}

func (uc *ChatSummaryUseCase) Execute(
	ctx context.Context,
	userID string,
) (*models.Summary, error) {

	ctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	var (
		wg         = sync.WaitGroup{}
		vectorDone = make(chan struct{})

		user      models.User
		hasAccess bool
		memory    string

		userErr error
		permErr error
	)
	wg.Add(2)

	go func() {
		defer wg.Done()
		u, err := uc.userSvc.GetUser(ctx, userID)
		if err != nil {
			log.Println("error:", err)
			userErr = err
			cancel()
			return
		}
		user = u
	}()

	go func() {
		defer wg.Done()
		ok, err := uc.permSvc.CheckAccess(ctx, userID)
		if err != nil {
			log.Println("error:", err)
			permErr = err
			cancel()
			return
		}
		hasAccess = ok
	}()

	go func() {
		defer close(vectorDone)
		data, _ := uc.vectorSvc.GetContext(ctx, userID)
		memory = data
	}()

	if err := waitOrTimeout(ctx, &wg); err != nil {
		if userErr == nil && permErr == nil {
			log.Println("error:", err)
		}
		return nil, err
	}

	if userErr != nil {
		return nil, userErr
	}
	if permErr != nil {
		return nil, permErr
	}

	// Подождем VectorMemory или пока не стукнет timeout:
	select {
	case <-vectorDone:
	case <-ctx.Done():
	}

	return &models.Summary{
		User:        user,
		HasAccess:   hasAccess,
		MemoryChunk: memory,
	}, nil
}

func waitOrTimeout(ctx context.Context, wg *sync.WaitGroup) error {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return errors.New("таймаут критических сервисов")
	}
}
