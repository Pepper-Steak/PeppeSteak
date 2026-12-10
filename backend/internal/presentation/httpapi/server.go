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

	instances     computehandler.Handler
	identity      *identityhandler.Handler
	lending       *lendinghandler.Handler
	hosts         *lendinghandler.HostHandler
	compute       *computehandler.CatalogHandler
	templateAdmin *computehandler.TemplateAdminHandler
	vmQueries     computehandler.QueryHandler
	adminVMs      computehandler.AdminHandler
	publication   *publicationhandler.Handler
	registrations *publicationhandler.RegistrationHandler
	operations    processmanager.Handler
	actions       actionhandler.Handler
}

// NewServer collects the context handlers.
func NewServer(
	identity *identityhandler.Handler,
	lending *lendinghandler.Handler,
	compute *computehandler.CatalogHandler,
	instances computehandler.Handler,
) Server {
	return Server{
		Unimplemented: openapi.Unimplemented{},
		identity:      identity,
		lending:       lending,
		hosts:         nil,
		compute:       compute,
		templateAdmin: nil,
		instances:     instances,
		vmQueries:     computehandler.QueryHandler{},
		adminVMs:      computehandler.AdminHandler{},
		publication:   nil,
		registrations: nil,
		operations:    processmanager.Handler{},
		actions:       actionhandler.Handler{},
	}
}

// WithActionRequired wires the lender's action list handler.
func (s Server) WithActionRequired(handler actionhandler.Handler) Server {
	s.actions = handler

	return s
}

// AdminListActionRequired forwards the lender's action list query.
func (s Server) AdminListActionRequired(
	ctx context.Context,
	_ openapi.AdminListActionRequiredRequestObject,
) (openapi.AdminListActionRequiredResponseObject, error) {
	return s.actions.List(ctx)
}

// ListTemplates forwards the authenticated catalog request.
func (s Server) ListTemplates(
	ctx context.Context,
	request openapi.ListTemplatesRequestObject,
) (openapi.ListTemplatesResponseObject, error) {
	return s.compute.ListTemplates(ctx, request)
}

// ListSizes forwards the authenticated catalog request.
func (s Server) ListSizes(
	ctx context.Context,
	request openapi.ListSizesRequestObject,
) (openapi.ListSizesResponseObject, error) {
	return s.compute.ListSizes(ctx, request)
}

// CreateInstance routes the VM request to the compute context.
func (s Server) CreateInstance(
	ctx context.Context,
	r openapi.CreateInstanceRequestObject,
) (openapi.CreateInstanceResponseObject, error) {
	return s.instances.CreateInstance(ctx, r)
}

// StartInstance routes the VM request to the compute context.
func (s Server) StartInstance(
	ctx context.Context,
	r openapi.StartInstanceRequestObject,
) (openapi.StartInstanceResponseObject, error) {
	return s.instances.StartInstance(ctx, r)
}

// StopInstance routes the VM request to the compute context.
func (s Server) StopInstance(
	ctx context.Context,
	r openapi.StopInstanceRequestObject,
) (openapi.StopInstanceResponseObject, error) {
	return s.instances.StopInstance(ctx, r)
}

// DeleteInstance routes the VM request to the compute context.
func (s Server) DeleteInstance(
	ctx context.Context,
	r openapi.DeleteInstanceRequestObject,
) (openapi.DeleteInstanceResponseObject, error) {
	return s.instances.DeleteInstance(ctx, r)
}

// UpdateInstance routes the VM request to the compute context.
func (s Server) UpdateInstance(
	ctx context.Context,
	r openapi.UpdateInstanceRequestObject,
) (openapi.UpdateInstanceResponseObject, error) {
	return s.instances.UpdateInstance(ctx, r)
}

// WithVMQueries connects the read-only VM endpoints.
func (s Server) WithVMQueries(handler computehandler.QueryHandler) Server {
	s.vmQueries = handler

	return s
}

// WithAdminInstances connects the lender's VM list and deletion endpoints.
func (s Server) WithAdminInstances(handler computehandler.AdminHandler) Server {
	s.adminVMs = handler

	return s
}

// WithTemplateAdmin connects the lender's template management API.
func (s Server) WithTemplateAdmin(handler *computehandler.TemplateAdminHandler) Server {
	s.templateAdmin = handler

	return s
}

// AdminListLendingInstances forwards to the compute admin handler.
func (s Server) AdminListLendingInstances(
	ctx context.Context,
	request openapi.AdminListLendingInstancesRequestObject,
) (openapi.AdminListLendingInstancesResponseObject, error) {
	return s.adminVMs.AdminListLendingInstances(ctx, request)
}

// AdminDeleteInstance forwards to the compute admin handler.
func (s Server) AdminDeleteInstance(
	ctx context.Context,
	request openapi.AdminDeleteInstanceRequestObject,
) (openapi.AdminDeleteInstanceResponseObject, error) {
	return s.adminVMs.AdminDeleteInstance(ctx, request)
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
	return templatesOrUnwired(s.templateAdmin).AdminListTemplates(ctx, request)
}

// AdminRegisterTemplate forwards to the template management handler.
func (s Server) AdminRegisterTemplate(
	ctx context.Context,
	request openapi.AdminRegisterTemplateRequestObject,
) (openapi.AdminRegisterTemplateResponseObject, error) {
	return templatesOrUnwired(s.templateAdmin).AdminRegisterTemplate(ctx, request)
}

// AdminUpdateTemplate forwards to the template management handler.
func (s Server) AdminUpdateTemplate(
	ctx context.Context,
	request openapi.AdminUpdateTemplateRequestObject,
) (openapi.AdminUpdateTemplateResponseObject, error) {
	return templatesOrUnwired(s.templateAdmin).AdminUpdateTemplate(ctx, request)
}

// WithPublication connects the publication query handler at startup.
func (s Server) WithPublication(handler *publicationhandler.Handler) Server {
	s.publication = handler

	return s
}

// WithPublicationRegistrations connects the Web publication acceptance API.
func (s Server) WithPublicationRegistrations(
	handler *publicationhandler.RegistrationHandler,
) Server {
	s.registrations = handler

	return s
}

// WithComputeHosts connects the lender's compute host capacity API.
func (s Server) WithComputeHosts(handler *lendinghandler.HostHandler) Server {
	s.hosts = handler

	return s
}

// AdminListComputeHosts forwards to the compute host handler.
func (s Server) AdminListComputeHosts(
	ctx context.Context,
	request openapi.AdminListComputeHostsRequestObject,
) (openapi.AdminListComputeHostsResponseObject, error) {
	return s.hosts.AdminListComputeHosts(ctx, request)
}

// AdminUpdateComputeHost forwards to the compute host handler.
func (s Server) AdminUpdateComputeHost(
	ctx context.Context,
	request openapi.AdminUpdateComputeHostRequestObject,
) (openapi.AdminUpdateComputeHostResponseObject, error) {
	return s.hosts.AdminUpdateComputeHost(ctx, request)
}

// ListInstances forwards to the compute query handler.
func (s Server) ListInstances(
	ctx context.Context,
	request openapi.ListInstancesRequestObject,
) (openapi.ListInstancesResponseObject, error) {
	return s.vmQueries.ListInstances(ctx, request)
}

// GetInstance forwards to the compute query handler.
func (s Server) GetInstance(
	ctx context.Context,
	request openapi.GetInstanceRequestObject,
) (openapi.GetInstanceResponseObject, error) {
	return s.vmQueries.GetInstance(ctx, request)
}

// GetInstanceConnection forwards to the compute query handler.
func (s Server) GetInstanceConnection(
	ctx context.Context,
	request openapi.GetInstanceConnectionRequestObject,
) (openapi.GetInstanceConnectionResponseObject, error) {
	return s.vmQueries.GetInstanceConnection(ctx, request)
}

// ListPublicNames forwards to the publication handler.
func (s Server) ListPublicNames(
	ctx context.Context,
	request openapi.ListPublicNamesRequestObject,
) (openapi.ListPublicNamesResponseObject, error) {
	return s.publication.ListPublicNames(ctx, request)
}

// ListEndpoints forwards the published service list to the publication handler.
func (s Server) ListEndpoints(
	ctx context.Context,
	request openapi.ListEndpointsRequestObject,
) (openapi.ListEndpointsResponseObject, error) {
	return s.publication.ListEndpoints(ctx, request)
}

// GetEndpoint forwards the published service detail to the publication handler.
func (s Server) GetEndpoint(
	ctx context.Context,
	request openapi.GetEndpointRequestObject,
) (openapi.GetEndpointResponseObject, error) {
	return s.publication.GetEndpoint(ctx, request)
}

// CreateEndpoint forwards a Web publication request to the publication handler.
func (s Server) CreateEndpoint(
	ctx context.Context,
	request openapi.CreateEndpointRequestObject,
) (openapi.CreateEndpointResponseObject, error) {
	return s.registrations.CreateEndpoint(ctx, request)
}

// DeleteEndpoint forwards a Web publication removal request to the publication handler.
func (s Server) DeleteEndpoint(
	ctx context.Context,
	request openapi.DeleteEndpointRequestObject,
) (openapi.DeleteEndpointResponseObject, error) {
	return s.registrations.DeleteEndpoint(ctx, request)
}

// GetBorrowerLending forwards to the lending handler.
func (s Server) GetBorrowerLending(
	ctx context.Context,
	request openapi.GetBorrowerLendingRequestObject,
) (openapi.GetBorrowerLendingResponseObject, error) {
	return s.lending.GetBorrowerLending(ctx, request)
}

// AdminListLendings forwards to the lending handler.
func (s Server) AdminListLendings(
	ctx context.Context,
	request openapi.AdminListLendingsRequestObject,
) (openapi.AdminListLendingsResponseObject, error) {
	return s.lending.AdminListLendings(ctx, request)
}

// AdminGetLending forwards to the lending handler.
func (s Server) AdminGetLending(
	ctx context.Context,
	request openapi.AdminGetLendingRequestObject,
) (openapi.AdminGetLendingResponseObject, error) {
	return s.lending.AdminGetLending(ctx, request)
}

// AdminCreateLending forwards to the lending handler.
func (s Server) AdminCreateLending(
	ctx context.Context,
	request openapi.AdminCreateLendingRequestObject,
) (openapi.AdminCreateLendingResponseObject, error) {
	return s.lending.AdminCreateLending(ctx, request)
}

// AdminUpdateLending forwards to the lending handler.
func (s Server) AdminUpdateLending(
	ctx context.Context,
	request openapi.AdminUpdateLendingRequestObject,
) (openapi.AdminUpdateLendingResponseObject, error) {
	return s.lending.AdminUpdateLending(ctx, request)
}

// AdminPauseLending forwards to the lending handler.
func (s Server) AdminPauseLending(
	ctx context.Context,
	request openapi.AdminPauseLendingRequestObject,
) (openapi.AdminPauseLendingResponseObject, error) {
	return s.lending.AdminPauseLending(ctx, request)
}

// AdminResumeLending forwards to the lending handler.
func (s Server) AdminResumeLending(
	ctx context.Context,
	request openapi.AdminResumeLendingRequestObject,
) (openapi.AdminResumeLendingResponseObject, error) {
	return s.lending.AdminResumeLending(ctx, request)
}

// AdminTerminateLending forwards to the lending handler.
func (s Server) AdminTerminateLending(
	ctx context.Context,
	request openapi.AdminTerminateLendingRequestObject,
) (openapi.AdminTerminateLendingResponseObject, error) {
	return s.lending.AdminTerminateLending(ctx, request)
}

// WithOperationQueries wires the shared Operation HTTP handler.
func (s Server) WithOperationQueries(handler processmanager.Handler) Server {
	s.operations = handler

	return s
}

// ListOperations forwards the borrower history request.
func (s Server) ListOperations(
	ctx context.Context,
	request openapi.ListOperationsRequestObject,
) (openapi.ListOperationsResponseObject, error) {
	return s.operations.ListOperations(ctx, request)
}

// GetOperation forwards the shared polling request.
func (s Server) GetOperation(
	ctx context.Context,
	request openapi.GetOperationRequestObject,
) (openapi.GetOperationResponseObject, error) {
	return s.operations.GetOperation(ctx, request)
}

// RetryOperation forwards the retry request to the process manager.
func (s Server) RetryOperation(
	ctx context.Context,
	request openapi.RetryOperationRequestObject,
) (openapi.RetryOperationResponseObject, error) {
	return s.operations.RetryOperation(ctx, request)
}

// GetMe forwards to the identity handler.
func (s Server) GetMe(
	ctx context.Context,
	request openapi.GetMeRequestObject,
) (openapi.GetMeResponseObject, error) {
	return s.identity.GetMe(ctx, request)
}

// ListSSHKeys forwards to the identity handler.
func (s Server) ListSSHKeys(
	ctx context.Context,
	request openapi.ListSSHKeysRequestObject,
) (openapi.ListSSHKeysResponseObject, error) {
	return s.identity.ListSSHKeys(ctx, request)
}

// RegisterSSHKey forwards to the identity handler.
func (s Server) RegisterSSHKey(
	ctx context.Context,
	request openapi.RegisterSSHKeyRequestObject,
) (openapi.RegisterSSHKeyResponseObject, error) {
	return s.identity.RegisterSSHKey(ctx, request)
}

// DeleteSSHKey forwards to the identity handler.
func (s Server) DeleteSSHKey(
	ctx context.Context,
	request openapi.DeleteSSHKeyRequestObject,
) (openapi.DeleteSSHKeyResponseObject, error) {
	return s.identity.DeleteSSHKey(ctx, request)
}
