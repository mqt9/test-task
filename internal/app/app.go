package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"test-task/internal/delivery"
	permissionsservice "test-task/internal/infrastructure/providers/permissions-service"
	userservice "test-task/internal/infrastructure/providers/user-service"
	vectormemoryservice "test-task/internal/infrastructure/providers/vector-memory-service"
	"time"

	"test-task/internal/usecase"
)

func Run() {
	permissionsService := permissionsservice.New()
	vectorMemoryService := vectormemoryservice.New()
	userService := userservice.New()

	chatUsecase := usecase.NewChatSummaryUseCase(
		userService,
		permissionsService,
		vectorMemoryService,
	)

	chatHandler := delivery.NewHandler(chatUsecase)

	server := &http.Server{
		Addr:    ":8080",
		Handler: chatHandler,
	}

	go func() {
		log.Println("Starting server on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server exited properly")
}
