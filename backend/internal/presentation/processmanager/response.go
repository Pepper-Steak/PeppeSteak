package processmanager

import (
	"net/url"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// AcceptedOperation returns the original acceptance and its polling location.
func AcceptedOperation(view *app.OperationView) openapi.AcceptedJSONResponse {
	location := "/api/v1/operations/" + url.PathEscape(view.ID)

	return openapi.AcceptedJSONResponse{
		Headers: openapi.AcceptedResponseHeaders{Location: &location},
		Body:    OperationDTO(view),
	}
}

// OperationDTO converts an Operation snapshot into its public representation.
func OperationDTO(view *app.OperationView) openapi.Operation {
	steps := make([]openapi.OperationStep, 0, len(view.Steps))
	for _, step := range view.Steps {
		steps = append(steps, openapi.OperationStep{
			Name:   openapi.OperationStepName(step.Name),
			Status: openapi.OperationStepStatus(step.Status),
		})
	}

	var requestedBy *string
	if view.RequestedBy != "" {
		requestedBy = &view.RequestedBy
	}

	var failure *openapi.OperationFailure
	if view.Failure != nil {
		failure = &openapi.OperationFailure{
			Step: openapi.OperationStepName(view.Failure.Step),
			Code: view.Failure.Code,
		}
	}

	return openapi.Operation{
		Id:   view.ID,
		Kind: openapi.OperationKind(view.Kind),
		Target: openapi.OperationTarget{
			Type: openapi.OperationTargetType(view.TargetType),
			Id:   view.TargetID,
		},
		Borrower: openapi.BorrowerRef{
			Kind: openapi.BorrowerKind(view.Borrower.Kind),
			Id:   view.Borrower.ID,
		},
		LendingId:   view.LendingID,
		RequestedBy: requestedBy,
		Status:      openapi.OperationStatus(view.Status),
		Steps:       steps,
		Failure:     failure,
		CreatedAt:   view.CreatedAt,
		UpdatedAt:   view.UpdatedAt,
	}
}
