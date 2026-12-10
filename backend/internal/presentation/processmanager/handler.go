// Package processmanager converts HTTP requests into Operation queries and responses.
package processmanager

import (
	"context"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// Handler serves Operation history and retry requests.
type Handler struct {
	queries *app.Queries
	retrier *app.Retrier
}

// NewHandler wires the Operation queries.
func NewHandler(queries *app.Queries) Handler { return Handler{queries: queries, retrier: nil} }

// WithRetry wires the retry use case to the same HTTP handler.
func (h Handler) WithRetry(retrier *app.Retrier) Handler {
	h.retrier = retrier

	return h
}

// ListOperations returns the borrower's Operation history.
func (h Handler) ListOperations(
	ctx context.Context,
	request openapi.ListOperationsRequestObject,
) (openapi.ListOperationsResponseObject, error) {
	views, err := h.queries.List(ctx, request.BorrowerId)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.Operation, 0, len(views))
	for index := range views {
		items = append(items, OperationDTO(&views[index]))
	}

	return openapi.ListOperations200JSONResponse{Items: items}, nil
}

// GetOperation returns the current progress of one Operation.
func (h Handler) GetOperation(
	ctx context.Context,
	request openapi.GetOperationRequestObject,
) (openapi.GetOperationResponseObject, error) {
	view, err := h.queries.Get(ctx, request.OperationId)
	if err != nil {
		return nil, err
	}

	return openapi.GetOperation200JSONResponse(OperationDTO(&view)), nil
}

// RetryOperation returns the accepted operation and its polling location.
func (h Handler) RetryOperation(
	ctx context.Context,
	request openapi.RetryOperationRequestObject,
) (openapi.RetryOperationResponseObject, error) {
	view, err := h.retrier.Retry(ctx, request.OperationId, request.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}

	return openapi.RetryOperation202JSONResponse{
		AcceptedJSONResponse: AcceptedOperation(&view),
	}, nil
}
