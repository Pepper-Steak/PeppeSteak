package identity

import (
	"context"
	"errors"
	"net/http"
	"sync"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/system"
)

// DevSessions is a development-only login that stands in for the production IdPs (D-77).
// Anyone who can reach POST /dev/login/{userID} becomes that user, so main mounts it only
// when explicitly enabled and bound to a loopback address. Sessions live in memory.
type DevSessions struct {
	users         domain.Repository
	cookieName    string
	allowedOrigin string

	mu       sync.Mutex
	sessions map[string]appactor.Principal
}

// NewDevSessions creates an empty session store.
func NewDevSessions(users domain.Repository, cookieName, allowedOrigin string) *DevSessions {
	return &DevSessions{
		users:         users,
		cookieName:    cookieName,
		allowedOrigin: allowedOrigin,
		mu:            sync.Mutex{},
		sessions:      map[string]appactor.Principal{},
	}
}

// Authenticate implements the application SessionAuthenticator port.
func (d *DevSessions) Authenticate(_ context.Context, token string) (appactor.Principal, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	principal, ok := d.sessions[token]
	if !ok {
		return appactor.Principal{UserID: "", Role: ""}, apperror.Unauthenticated()
	}

	return principal, nil
}

// LoginHandler serves POST /dev/login/{userID}: it sets the session cookie for an existing user.
func (d *DevSessions) LoginHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /dev/login/{userID}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		if r.Header.Get("Origin") != d.allowedOrigin ||
			r.Header.Get("Sec-Fetch-Site") != "same-origin" {
			http.Error(w, "cross-origin requests are not allowed", http.StatusForbidden)

			return
		}

		user, err := d.users.FindByID(r.Context(), domain.UserID(r.PathValue("userID")))
		if errors.Is(err, domain.ErrUserNotFound) {
			http.NotFound(w, r)

			return
		}

		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)

			return
		}

		token := system.RandomToken()

		d.mu.Lock()
		d.sessions[token] = appactor.Principal{UserID: string(user.ID()), Role: string(user.Role())}
		d.mu.Unlock()

		http.SetCookie(w, &http.Cookie{
			Name:     d.cookieName,
			Value:    token,
			Path:     "/",
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		w.WriteHeader(http.StatusNoContent)
	})

	return mux
}
