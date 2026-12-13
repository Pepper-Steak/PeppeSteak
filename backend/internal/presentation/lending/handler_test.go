package lending_test

import (
	"context"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

func TestHandlerRequiresPrincipal(t *testing.T) {
	t.Parallel()

	handler := lending.NewHandler(app.NewService(nil, nil, nil, nil, nil))

	for _, testCase := range []struct {
		name string
		call func(context.Context) error
	}{
		{name: "borrower get", call: func(ctx context.Context) error {
			_, err := handler.GetBorrowerLending(ctx, openapi.GetBorrowerLendingRequestObject{})

			return err
		}},
		{name: "admin list", call: func(ctx context.Context) error {
			_, err := handler.AdminListLendings(ctx, openapi.AdminListLendingsRequestObject{})

			return err
		}},
		{name: "admin get", call: func(ctx context.Context) error {
			_, err := handler.AdminGetLending(ctx, openapi.AdminGetLendingRequestObject{})

			return err
		}},
		{name: "admin create", call: func(ctx context.Context) error {
			_, err := handler.AdminCreateLending(ctx, openapi.AdminCreateLendingRequestObject{})

			return err
		}},
		{name: "admin update", call: func(ctx context.Context) error {
			_, err := handler.AdminUpdateLending(ctx, openapi.AdminUpdateLendingRequestObject{})

			return err
		}},
		{name: "admin pause", call: func(ctx context.Context) error {
			_, err := handler.AdminPauseLending(ctx, openapi.AdminPauseLendingRequestObject{})

			return err
		}},
		{name: "admin resume", call: func(ctx context.Context) error {
			_, err := handler.AdminResumeLending(ctx, openapi.AdminResumeLendingRequestObject{})

			return err
		}},
		{name: "admin terminate", call: func(ctx context.Context) error {
			_, err := handler.AdminTerminateLending(ctx, openapi.AdminTerminateLendingRequestObject{})

			return err
		}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := testCase.call(t.Context())

			appErr, ok := apperror.As(err)
			if !ok || appErr.Kind != apperror.KindUnauthenticated {
				t.Fatalf("authentication = %v", err)
			}
		})
	}
}
