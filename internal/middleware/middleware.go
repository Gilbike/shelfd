package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/Gilbike/shelfd/internal/core/api"
	"github.com/Gilbike/shelfd/internal/core/errs"
)

type contextKey string

const userIDKey contextKey = "userId"

func UserIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey).(int64)
	return id, ok
}

type CookieVerifier interface {
	VerifyCookie(ctx context.Context, sessionId string) (int64, error)
}

type Manager struct {
	cookieVerfier CookieVerifier
	cookieSecure  bool
}

func New(verifier CookieVerifier, cookieSecure bool) *Manager {
	return &Manager{
		cookieVerfier: verifier,
		cookieSecure:  cookieSecure,
	}
}

func (mw *Manager) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		loggingWriter := NewHttpWriter(w)

		next.ServeHTTP(loggingWriter, r)

		duration := time.Since(start)

		userAttrs := slog.Group("user", slog.String("ip", r.RemoteAddr))
		requestAttrs := slog.Group("request", slog.String("protocol", r.Proto), slog.String("method", r.Method), slog.String("URL", r.URL.Path))
		responseAttrs := slog.Group("response", slog.Duration("duration", duration), slog.Int("status", loggingWriter.Status()))

		slog.Info("Processed request", userAttrs, requestAttrs, responseAttrs)
	})
}

func (mw *Manager) WithSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(api.SessionCookieName)
		if err == nil {
			id, err := mw.cookieVerfier.VerifyCookie(r.Context(), cookie.Value)
			if err == nil {
				ctx := context.WithValue(r.Context(), userIDKey, id)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			//nolint:gosec // disable G124 // Safety: Secure option can be changed with a config variable that is safe by default. The option is for people that doesnt have access to https
			http.SetCookie(w, &http.Cookie{
				Name:     api.SessionCookieName,
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: api.SessionCookieHttpOnly,
				Secure:   mw.cookieSecure,
				SameSite: http.SameSiteLaxMode,
			})
		}

		next.ServeHTTP(w, r)
	})
}

func (mw *Manager) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserIDFromContext(r.Context()); !ok {
			api.Error(w, api.NewApiError(errs.ErrUnauthenticated))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (mw *Manager) RequireGuest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserIDFromContext(r.Context()); ok {
			api.Error(w, api.NewApiError(errs.ErrForbidden))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (mw *Manager) CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (mw *Manager) HelperSecure(handler func(w http.ResponseWriter, r *http.Request)) http.Handler {
	return mw.WithSession(mw.RequireAuth(http.HandlerFunc(handler)))
}
