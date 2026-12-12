package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/textproto"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// seedDevUsers creates fixed users for local development if they do not exist yet.
func seedDevUsers(ctx context.Context, users domain.Repository) error {
	seeds := []struct {
		id   domain.UserID
		role domain.Role
	}{
		{id: "dev-owner", role: domain.RoleOwner},
		{id: "dev-alice", role: domain.RoleBorrower},
		{id: "dev-bob", role: domain.RoleBorrower},
	}

	for _, seed := range seeds {
		_, err := users.FindByID(ctx, seed.id)
		if err == nil {
			continue
		}

		if !errors.Is(err, domain.ErrUserNotFound) {
			return fmt.Errorf("look up dev user %s: %w", seed.id, err)
		}

		user, err := domain.NewUser(seed.id, string(seed.id), seed.role)
		if err != nil {
			return fmt.Errorf("build dev user %s: %w", seed.id, err)
		}

		if seed.role == domain.RoleBorrower {
			user = user.WithPersonalInvitation()
		}

		err = users.Add(ctx, user)
		if err != nil {
			return fmt.Errorf("seed dev user %s: %w", seed.id, err)
		}
	}

	return nil
}

func requireDirectLoopback(next http.Handler) http.Handler {
	forwardedHeaders := []string{
		"Forwarded",
		"X-Forwarded-For",
		"X-Forwarded-Host",
		"X-Forwarded-Proto",
		"X-Real-IP",
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopback(r.RemoteAddr) || !isLoopback(r.Host) {
			http.NotFound(w, r)

			return
		}

		for _, name := range forwardedHeaders {
			if _, present := r.Header[textproto.CanonicalMIMEHeaderKey(name)]; present {
				http.NotFound(w, r)

				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
