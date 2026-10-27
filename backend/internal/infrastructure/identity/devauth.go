package identity

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// DevSessions is a development-only login that stands in for OIDC until the IdP is chosen (Q-01).
// Anyone who can reach POST /dev/login/{userID} becomes that user, so main mounts it only
// when explicitly enabled and bound to a loopback address. Sessions live in memory.
type DevSessions struct {
	users      domain.Repository
	cookieName string

	mu       sync.Mutex
	sessions map[string]app.Principal
}

// NewDevSessions creates an empty session store.
func NewDevSessions(users domain.Repository, cookieName string) *DevSessions {
	return &DevSessions{
		users:      users,
		cookieName: cookieName,
		mu:         sync.Mutex{},
		sessions:   map[string]app.Principal{},
	}
}

// Authenticate implements app.SessionAuthenticator.
func (d *DevSessions) Authenticate(_ context.Context, token string) (app.Principal, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	principal, ok := d.sessions[token]
	if !ok {
		return app.Principal{UserID: "", Role: ""}, apperror.Unauthenticated()
	}

	return principal, nil
}

// LoginHandler serves POST /dev/login/{userID}: it sets the session cookie for an existing user.
func (d *DevSessions) LoginHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /dev/login/{userID}", func(w http.ResponseWriter, r *http.Request) {
		user, err := d.users.FindByID(r.Context(), domain.UserID(r.PathValue("userID")))
		if errors.Is(err, domain.ErrUserNotFound) {
			http.NotFound(w, r)

			return
		}

		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)

			return
		}

		token := randomHex()

		d.mu.Lock()
		d.sessions[token] = app.Principal{UserID: string(user.ID()), Role: string(user.Role())}
		d.mu.Unlock()

		http.SetCookie(w, &http.Cookie{
			Name:     d.cookieName,
			Value:    token,
			Path:     "/",
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
	})

	return mux
}
