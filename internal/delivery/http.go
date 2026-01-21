package delivery

import (
	"encoding/json"
	"net/http"
	"test-task/internal/usecase"
)

type Handler struct {
	usecase *usecase.ChatSummaryUseCase
}

func NewHandler(usecase *usecase.ChatSummaryUseCase) http.Handler {
	handler := &Handler{
		usecase: usecase,
	}

	return RequireUserIdMiddleware(handler)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	userId := r.URL.Query().Get("user_id")

	result, err := h.usecase.Execute(r.Context(), userId)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
