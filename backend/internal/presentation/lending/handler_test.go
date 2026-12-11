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

	for _, call := range []func(context.Context) error{
		func(ctx context.Context) error {
			_, err := handler.GetBorrowerLending(ctx, openapi.GetBorrowerLendingRequestObject{})

			return err
		},
		func(ctx context.Context) error {
			_, err := handler.AdminListLendings(ctx, openapi.AdminListLendingsRequestObject{})

			return err
		},
		func(ctx context.Context) error {
			_, err := handler.AdminGetLending(ctx, openapi.AdminGetLendingRequestObject{})

			return err
		},
		func(ctx context.Context) error {
			_, err := handler.AdminCreateLending(ctx, openapi.AdminCreateLendingRequestObject{})

			return err
		},
		func(ctx context.Context) error {
			_, err := handler.AdminUpdateLending(ctx, openapi.AdminUpdateLendingRequestObject{})

			return err
		},
		func(ctx context.Context) error {
			_, err := handler.AdminPauseLending(ctx, openapi.AdminPauseLendingRequestObject{})

			return err
		},
		func(ctx context.Context) error {
			_, err := handler.AdminResumeLending(ctx, openapi.AdminResumeLendingRequestObject{})

			return err
		},
		func(ctx context.Context) error {
			_, err := handler.AdminTerminateLending(ctx, openapi.AdminTerminateLendingRequestObject{})

			return err
		},
	} {
		err := call(t.Context())

		appErr, ok := apperror.As(err)
		if !ok || appErr.Kind != apperror.KindUnauthenticated {
			t.Fatalf("authentication = %v", err)
		}
	}
}
