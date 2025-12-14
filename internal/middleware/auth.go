package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"task-managements-system/internal/config"
	"task-managements-system/internal/utils"
)

type Middleware struct {
	App    *config.Config
	Logger *slog.Logger
}

func NewMiddleware(app *config.Config, logger *slog.Logger) *Middleware {
	return &Middleware{
		App:    app,
		Logger: logger,
	}
}

func (m *Middleware) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := m.App.Auth.GetTokenFromHeader(r)
		if err != nil {
			m.Logger.Error(err.Error())
			utils.ErrorJSON(w, errors.New("unauthorized - no token"), http.StatusUnauthorized)
			return
		}

		claims, err := m.App.Auth.ValidateToken(token)
		if err != nil {
			m.Logger.Error(err.Error())
			utils.ErrorJSON(w, errors.New("unauthorized - invalid token"), http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), "userID", claims.ID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
