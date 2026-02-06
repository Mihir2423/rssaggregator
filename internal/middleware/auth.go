package middleware

import (
	"fmt"
	"net/http"

	"github.com/Mihir2423/rssaggregator/internal/auth"
	"github.com/Mihir2423/rssaggregator/internal/database"
	"github.com/Mihir2423/rssaggregator/pkg/response"
)

type AuthHandler = func(http.ResponseWriter, *http.Request, database.User)

type AuthMiddleware struct {
	DB *database.Queries
}

func NewAuthMiddleware(db *database.Queries) *AuthMiddleware {
	return &AuthMiddleware{DB: db}
}

func (m *AuthMiddleware) MiddlewareAuth(handler AuthHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetAPIKey(r.Header)
		if err != nil {
			response.RespondWithError(w, 403, fmt.Sprintf("Auth error: %v", err))
			return
		}
		user, err := m.DB.GetUserByAPIKey(r.Context(), apiKey)
		if err != nil {
			response.RespondWithError(w, 400, fmt.Sprintf("Couldn't get user %v", err))
			return
		}

		handler(w, r, user)
	}
}
