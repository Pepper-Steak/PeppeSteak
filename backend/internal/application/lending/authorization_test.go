package lending_test

import (
	"testing"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
)

func TestAuthorizationEveryUseCase(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		caller appactor.Principal
		code   string
	}{
		{name: "empty", code: "auth.unauthenticated"},
		{name: "deleted", caller: appactor.Principal{UserID: "deleted", Role: "owner"}, code: "auth.unauthenticated"},
		{
			name: "borrower forged role",
			caller: appactor.Principal{
				UserID: "alice",
				Role:   "owner",
			},
			code: "auth.owner_required",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env := newFixture()

			for _, useCase := range []struct {
				name string
				call func() error
			}{
				{name: "list", call: func() error {
					_, err := env.service.List(t.Context(), test.caller)

					return err
				}},
				{name: "get", call: func() error {
					_, err := env.service.Get(t.Context(), test.caller, "missing")

					return err
				}},
				{name: "create", call: func() error {
					_, err := env.service.Create(t.Context(), test.caller, env.command)

					return err
				}},
				{name: "update", call: func() error {
					_, err := env.service.Update(t.Context(), test.caller, "missing", app.UpdateCommand{})

					return err
				}},
				{name: "pause", call: func() error {
					_, err := env.service.RequestStateChange(
						t.Context(), test.caller, "missing", "test-key", app.Pause,
					)

					return err
				}},
				{name: "resume", call: func() error {
					_, err := env.service.RequestStateChange(
						t.Context(), test.caller, "missing", "test-key", app.Resume,
					)

					return err
				}},
				{name: "terminate", call: func() error {
					_, err := env.service.RequestStateChange(
						t.Context(), test.caller, "missing", "test-key", app.Terminate,
					)

					return err
				}},
			} {
				t.Run(useCase.name, func(t *testing.T) {
					assertCode(t, useCase.call(), test.code)
				})
			}
		})
	}
}
