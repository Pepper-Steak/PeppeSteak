package httpapi

import (
	"context"

	actionhandler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/actionrequired"
	computehandler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	identityhandler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/identity"
	lendinghandler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
	publicationhandler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/publication"
)

// Server implements openapi.StrictServerInterface. Operations without a handler fall
// through to the embedded Unimplemented and answer 501. To add an operation, add a
// forwarding method below; the method set of the context handler is the real work.
type Server struct {
	openapi.Unimplemented

	handlers Handlers
}

// Handlers contains each context handler connected to the API server.
type Handlers struct {
	Identity                 *identityhandler.Handler
	Lending                  *lendinghandler.Handler
	Compute                  *computehandler.CatalogHandler
	Instances                computehandler.Handler
	Hosts                    *lendinghandler.HostHandler
	TemplateAdmin            *computehandler.TemplateAdminHandler
	VMQueries                computehandler.QueryHandler
	AdminInstances           computehandler.AdminHandler
	AdminEndpoints           publicationhandler.AdminHandler
	Publication              *publicationhandler.Handler
	PublicationRegistrations *publicationhandler.RegistrationHandler
	OperationQueries         processmanager.Handler
	ActionRequired           actionhandler.Handler
}

// NewServer collects the context handlers.
func NewServer(handlers Handlers) Server {
	return Server{Unimplemented: openapi.Unimplemented{}, handlers: handlers}
}

// AdminListActionRequired forwards the lender's action list query.
func (s Server) AdminListActionRequired(
	ctx context.Context,
	_ openapi.AdminListActionRequiredRequestObject,
) (openapi.AdminListActionRequiredResponseObject, error) {
	return s.handlers.ActionRequired.List(ctx)
}

// ListTemplates forwards the authenticated catalog request.
func (s Server) ListTemplates(
	ctx context.Context,
	request openapi.ListTemplatesRequestObject,
) (openapi.ListTemplatesResponseObject, error) {
	return s.handlers.Compute.ListTemplates(ctx, request)
}

// ListSizes forwards the authenticated catalog request.
func (s Server) ListSizes(
	ctx context.Context,
	request openapi.ListSizesRequestObject,
) (openapi.ListSizesResponseObject, error) {
	return s.handlers.Compute.ListSizes(ctx, request)
}

// CreateInstance routes the VM request to the compute context.
func (s Server) CreateInstance(
	ctx context.Context,
	r openapi.CreateInstanceRequestObject,
) (openapi.CreateInstanceResponseObject, error) {
	return s.handlers.Instances.CreateInstance(ctx, r)
}

// StartInstance routes the VM request to the compute context.
func (s Server) StartInstance(
	ctx context.Context,
	r openapi.StartInstanceRequestObject,
) (openapi.StartInstanceResponseObject, error) {
	return s.handlers.Instances.StartInstance(ctx, r)
}

// StopInstance routes the VM request to the compute context.
func (s Server) StopInstance(
	ctx context.Context,
	r openapi.StopInstanceRequestObject,
) (openapi.StopInstanceResponseObject, error) {
	return s.handlers.Instances.StopInstance(ctx, r)
}

// DeleteInstance routes the VM request to the compute context.
func (s Server) DeleteInstance(
	ctx context.Context,
	r openapi.DeleteInstanceRequestObject,
) (openapi.DeleteInstanceResponseObject, error) {
	return s.handlers.Instances.DeleteInstance(ctx, r)
}

// UpdateInstance routes the VM request to the compute context.
func (s Server) UpdateInstance(
	ctx context.Context,
	r openapi.UpdateInstanceRequestObject,
) (openapi.UpdateInstanceResponseObject, error) {
	return s.handlers.Instances.UpdateInstance(ctx, r)
}

// AdminListLendingInstances forwards to the compute admin handler.
func (s Server) AdminListLendingInstances(
	ctx context.Context,
	request openapi.AdminListLendingInstancesRequestObject,
) (openapi.AdminListLendingInstancesResponseObject, error) {
	return s.handlers.AdminInstances.AdminListLendingInstances(ctx, request)
}

// AdminListLendingEndpoints forwards to the publication admin handler.
func (s Server) AdminListLendingEndpoints(
	ctx context.Context,
	request openapi.AdminListLendingEndpointsRequestObject,
) (openapi.AdminListLendingEndpointsResponseObject, error) {
	return s.handlers.AdminEndpoints.AdminListLendingEndpoints(ctx, request)
}

// AdminDeleteInstance forwards to the compute admin handler.
func (s Server) AdminDeleteInstance(
	ctx context.Context,
	request openapi.AdminDeleteInstanceRequestObject,
) (openapi.AdminDeleteInstanceResponseObject, error) {
	return s.handlers.AdminInstances.AdminDeleteInstance(ctx, request)
}

// templatesOrUnwired returns a handler without a use case when none is connected, which answers 501.
func templatesOrUnwired(
	handler *computehandler.TemplateAdminHandler,
) *computehandler.TemplateAdminHandler {
	if handler == nil {
		return computehandler.NewTemplateAdminHandler(nil)
	}

	return handler
}

// AdminListTemplates forwards to the template management handler.
func (s Server) AdminListTemplates(
	ctx context.Context,
	request openapi.AdminListTemplatesRequestObject,
) (openapi.AdminListTemplatesResponseObject, error) {
	return templatesOrUnwired(s.handlers.TemplateAdmin).AdminListTemplates(ctx, request)
}

// AdminRegisterTemplate forwards to the template management handler.
func (s Server) AdminRegisterTemplate(
	ctx context.Context,
	request openapi.AdminRegisterTemplateRequestObject,
) (openapi.AdminRegisterTemplateResponseObject, error) {
	return templatesOrUnwired(s.handlers.TemplateAdmin).AdminRegisterTemplate(ctx, request)
}

// AdminUpdateTemplate forwards to the template management handler.
func (s Server) AdminUpdateTemplate(
	ctx context.Context,
	request openapi.AdminUpdateTemplateRequestObject,
) (openapi.AdminUpdateTemplateResponseObject, error) {
	return templatesOrUnwired(s.handlers.TemplateAdmin).AdminUpdateTemplate(ctx, request)
}

// AdminListComputeHosts forwards to the compute host handler.
func (s Server) AdminListComputeHosts(
	ctx context.Context,
	request openapi.AdminListComputeHostsRequestObject,
) (openapi.AdminListComputeHostsResponseObject, error) {
	return s.handlers.Hosts.AdminListComputeHosts(ctx, request)
}

// AdminUpdateComputeHost forwards to the compute host handler.
func (s Server) AdminUpdateComputeHost(
	ctx context.Context,
	request openapi.AdminUpdateComputeHostRequestObject,
) (openapi.AdminUpdateComputeHostResponseObject, error) {
	return s.handlers.Hosts.AdminUpdateComputeHost(ctx, request)
}

// ListInstances forwards to the compute query handler.
func (s Server) ListInstances(
	ctx context.Context,
	request openapi.ListInstancesRequestObject,
) (openapi.ListInstancesResponseObject, error) {
	return s.handlers.VMQueries.ListInstances(ctx, request)
}

// GetInstance forwards to the compute query handler.
func (s Server) GetInstance(
	ctx context.Context,
	request openapi.GetInstanceRequestObject,
) (openapi.GetInstanceResponseObject, error) {
	return s.handlers.VMQueries.GetInstance(ctx, request)
}

// GetInstanceConnection forwards to the compute query handler.
func (s Server) GetInstanceConnection(
	ctx context.Context,
	request openapi.GetInstanceConnectionRequestObject,
) (openapi.GetInstanceConnectionResponseObject, error) {
	return s.handlers.VMQueries.GetInstanceConnection(ctx, request)
}

// ListPublicNames forwards to the publication handler.
func (s Server) ListPublicNames(
	ctx context.Context,
	request openapi.ListPublicNamesRequestObject,
) (openapi.ListPublicNamesResponseObject, error) {
	return s.handlers.Publication.ListPublicNames(ctx, request)
}

// ListEndpoints forwards the published service list to the publication handler.
func (s Server) ListEndpoints(
	ctx context.Context,
	request openapi.ListEndpointsRequestObject,
) (openapi.ListEndpointsResponseObject, error) {
	return s.handlers.Publication.ListEndpoints(ctx, request)
}

// GetEndpoint forwards the published service detail to the publication handler.
func (s Server) GetEndpoint(
	ctx context.Context,
	request openapi.GetEndpointRequestObject,
) (openapi.GetEndpointResponseObject, error) {
	return s.handlers.Publication.GetEndpoint(ctx, request)
}

// CreateEndpoint forwards a Web publication request to the publication handler.
func (s Server) CreateEndpoint(
	ctx context.Context,
	request openapi.CreateEndpointRequestObject,
) (openapi.CreateEndpointResponseObject, error) {
	return s.handlers.PublicationRegistrations.CreateEndpoint(ctx, request)
}

// DeleteEndpoint forwards a Web publication removal request to the publication handler.
func (s Server) DeleteEndpoint(
	ctx context.Context,
	request openapi.DeleteEndpointRequestObject,
) (openapi.DeleteEndpointResponseObject, error) {
	return s.handlers.PublicationRegistrations.DeleteEndpoint(ctx, request)
}

// GetBorrowerLending forwards to the lending handler.
func (s Server) GetBorrowerLending(
	ctx context.Context,
	request openapi.GetBorrowerLendingRequestObject,
) (openapi.GetBorrowerLendingResponseObject, error) {
	return s.handlers.Lending.GetBorrowerLending(ctx, request)
}

// AdminListLendings forwards to the lending handler.
func (s Server) AdminListLendings(
	ctx context.Context,
	request openapi.AdminListLendingsRequestObject,
) (openapi.AdminListLendingsResponseObject, error) {
	return s.handlers.Lending.AdminListLendings(ctx, request)
}

// AdminGetLending forwards to the lending handler.
func (s Server) AdminGetLending(
	ctx context.Context,
	request openapi.AdminGetLendingRequestObject,
) (openapi.AdminGetLendingResponseObject, error) {
	return s.handlers.Lending.AdminGetLending(ctx, request)
}

// AdminCreateLending forwards to the lending handler.
func (s Server) AdminCreateLending(
	ctx context.Context,
	request openapi.AdminCreateLendingRequestObject,
) (openapi.AdminCreateLendingResponseObject, error) {
	return s.handlers.Lending.AdminCreateLending(ctx, request)
}

// AdminUpdateLending forwards to the lending handler.
func (s Server) AdminUpdateLending(
	ctx context.Context,
	request openapi.AdminUpdateLendingRequestObject,
) (openapi.AdminUpdateLendingResponseObject, error) {
	return s.handlers.Lending.AdminUpdateLending(ctx, request)
}

// AdminPauseLending forwards to the lending handler.
func (s Server) AdminPauseLending(
	ctx context.Context,
	request openapi.AdminPauseLendingRequestObject,
) (openapi.AdminPauseLendingResponseObject, error) {
	return s.handlers.Lending.AdminPauseLending(ctx, request)
}

// AdminResumeLending forwards to the lending handler.
func (s Server) AdminResumeLending(
	ctx context.Context,
	request openapi.AdminResumeLendingRequestObject,
) (openapi.AdminResumeLendingResponseObject, error) {
	return s.handlers.Lending.AdminResumeLending(ctx, request)
}

// AdminTerminateLending forwards to the lending handler.
func (s Server) AdminTerminateLending(
	ctx context.Context,
	request openapi.AdminTerminateLendingRequestObject,
) (openapi.AdminTerminateLendingResponseObject, error) {
	return s.handlers.Lending.AdminTerminateLending(ctx, request)
}

// ListOperations forwards the borrower history request.
func (s Server) ListOperations(
	ctx context.Context,
	request openapi.ListOperationsRequestObject,
) (openapi.ListOperationsResponseObject, error) {
	return s.handlers.OperationQueries.ListOperations(ctx, request)
}

// GetOperation forwards the shared polling request.
func (s Server) GetOperation(
	ctx context.Context,
	request openapi.GetOperationRequestObject,
) (openapi.GetOperationResponseObject, error) {
	return s.handlers.OperationQueries.GetOperation(ctx, request)
}

// RetryOperation forwards the retry request to the process manager.
func (s Server) RetryOperation(
	ctx context.Context,
	request openapi.RetryOperationRequestObject,
) (openapi.RetryOperationResponseObject, error) {
	return s.handlers.OperationQueries.RetryOperation(ctx, request)
}

// GetMe forwards to the identity handler.
func (s Server) GetMe(
	ctx context.Context,
	request openapi.GetMeRequestObject,
) (openapi.GetMeResponseObject, error) {
	return s.handlers.Identity.GetMe(ctx, request)
}

// ListSSHKeys forwards to the identity handler.
func (s Server) ListSSHKeys(
	ctx context.Context,
	request openapi.ListSSHKeysRequestObject,
) (openapi.ListSSHKeysResponseObject, error) {
	return s.handlers.Identity.ListSSHKeys(ctx, request)
}

// RegisterSSHKey forwards to the identity handler.
func (s Server) RegisterSSHKey(
	ctx context.Context,
	request openapi.RegisterSSHKeyRequestObject,
) (openapi.RegisterSSHKeyResponseObject, error) {
	return s.handlers.Identity.RegisterSSHKey(ctx, request)
}

// DeleteSSHKey forwards to the identity handler.
func (s Server) DeleteSSHKey(
	ctx context.Context,
	request openapi.DeleteSSHKeyRequestObject,
) (openapi.DeleteSSHKeyResponseObject, error) {
	return s.handlers.Identity.DeleteSSHKey(ctx, request)
}
