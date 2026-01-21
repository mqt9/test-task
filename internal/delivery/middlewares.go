package delivery

import "net/http"

func RequireUserIdMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userId := r.URL.Query().Get("user_id")
		if userId == "" {
			http.Error(w, "missing user_id", http.StatusBadRequest)
			return
		}

		next.ServeHTTP(w, r)
	})
}
