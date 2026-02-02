package grpchandler

import (
	"context"

	pb "admin_service/api/proto/admin"
	"admin_service/internal/models"
	"admin_service/internal/repository"
	"admin_service/internal/service"

	"go.uber.org/zap"
)

// AdminServer implements the AdminService gRPC server
type AdminServer struct {
	pb.UnimplementedAdminServiceServer
	roleRepo       repository.RoleRepositoryInterface
	tenantRepo     repository.TenantRepositoryInterface
	permissionRepo repository.PermissionRepositoryInterface
	auditRepo      repository.AuditLogRepositoryInterface
	rbacService    *service.RBACService
	tenantService  *service.TenantService
	auditService   *service.AuditService
	logger         *zap.Logger
}

// NewAdminServer creates a new AdminServer
func NewAdminServer(
	roleRepo repository.RoleRepositoryInterface,
	tenantRepo repository.TenantRepositoryInterface,
	permissionRepo repository.PermissionRepositoryInterface,
	auditRepo repository.AuditLogRepositoryInterface,
	logger *zap.Logger,
) *AdminServer {
	return &AdminServer{
		roleRepo:       roleRepo,
		tenantRepo:     tenantRepo,
		permissionRepo: permissionRepo,
		auditRepo:      auditRepo,
		rbacService:    service.NewRBACService(roleRepo, permissionRepo, logger),
		tenantService:  service.NewTenantService(tenantRepo, logger),
		auditService:   service.NewAuditService(auditRepo, logger),
		logger:         logger,
	}
}

// NewServer is an alias for NewAdminServer for convenience
func NewServer(
	rbacService *service.RBACService,
	tenantService *service.TenantService,
	auditService *service.AuditService,
	logger *zap.Logger,
) *AdminServer {
	return &AdminServer{
		rbacService:   rbacService,
		tenantService: tenantService,
		auditService:  auditService,
		logger:        logger,
	}
}

// ListRoles returns a list of roles
func (s *AdminServer) ListRoles(ctx context.Context, req *pb.ListRolesRequest) (*pb.ListRolesResponse, error) {
	roles, err := s.rbacService.ListRoles(req.TenantId)
	if err != nil {
		return nil, err
	}

	pbRoles := make([]*pb.Role, len(roles))
	for i, role := range roles {
		pbRoles[i] = roleToProto(role)
	}

	return &pb.ListRolesResponse{
		Roles: pbRoles,
		Total: int32(len(pbRoles)),
	}, nil
}

// CreateRole creates a new role
func (s *AdminServer) CreateRole(ctx context.Context, req *pb.CreateRoleRequest) (*pb.Role, error) {
	role, err := s.rbacService.CreateRole(req.Code, req.Name, req.Description, req.TenantId)
	if err != nil {
		return nil, err
	}

	return roleToProto(role), nil
}

// GetRole returns a role by ID
func (s *AdminServer) GetRole(ctx context.Context, req *pb.GetRoleRequest) (*pb.Role, error) {
	role, err := s.rbacService.GetRole(req.Id)
	if err != nil {
		return nil, err
	}

	return roleToProto(role), nil
}

// UpdateRole updates a role
func (s *AdminServer) UpdateRole(ctx context.Context, req *pb.UpdateRoleRequest) (*pb.Role, error) {
	err := s.rbacService.UpdateRole(req.Id, req.Name, req.Description)
	if err != nil {
		return nil, err
	}

	return s.GetRole(ctx, &pb.GetRoleRequest{Id: req.Id})
}

// DeleteRole deletes a role
func (s *AdminServer) DeleteRole(ctx context.Context, req *pb.DeleteRoleRequest) (*pb.DeleteRoleResponse, error) {
	err := s.rbacService.DeleteRole(req.Id)
	return &pb.DeleteRoleResponse{Success: err == nil}, err
}

// AssignRolePermissions assigns permissions to a role
func (s *AdminServer) AssignRolePermissions(ctx context.Context, req *pb.AssignRolePermissionsRequest) (*pb.AssignRolePermissionsResponse, error) {
	err := s.rbacService.AssignPermissions(req.RoleId, req.Permissions)
	return &pb.AssignRolePermissionsResponse{Success: err == nil}, err
}

// CheckPermission checks if a role has a specific permission
func (s *AdminServer) CheckPermission(ctx context.Context, req *pb.CheckPermissionRequest) (*pb.CheckPermissionResponse, error) {
	allowed, err := s.rbacService.HasPermission(req.RoleId, req.Resource, req.Action)
	return &pb.CheckPermissionResponse{Allowed: allowed}, err
}

// ListTenants returns a list of tenants
func (s *AdminServer) ListTenants(ctx context.Context, req *pb.ListTenantsRequest) (*pb.ListTenantsResponse, error) {
	tenants, err := s.tenantService.ListTenants()
	if err != nil {
		return nil, err
	}

	pbTenants := make([]*pb.Tenant, len(tenants))
	for i, tenant := range tenants {
		pbTenants[i] = tenantToProto(tenant)
	}

	return &pb.ListTenantsResponse{
		Tenants: pbTenants,
		Total:   int32(len(pbTenants)),
	}, nil
}

// CreateTenant creates a new tenant
func (s *AdminServer) CreateTenant(ctx context.Context, req *pb.CreateTenantRequest) (*pb.Tenant, error) {
	tenant, err := s.tenantService.Create(req.Name, models.TenantPlan(req.Plan))
	if err != nil {
		return nil, err
	}

	return tenantToProto(tenant), nil
}

// GetTenant returns a tenant by ID
func (s *AdminServer) GetTenant(ctx context.Context, req *pb.GetTenantRequest) (*pb.Tenant, error) {
	tenant, err := s.tenantService.GetTenant(req.Id)
	if err != nil {
		return nil, err
	}

	return tenantToProto(tenant), nil
}

// UpdateTenant updates a tenant
func (s *AdminServer) UpdateTenant(ctx context.Context, req *pb.UpdateTenantRequest) (*pb.Tenant, error) {
	err := s.tenantService.UpdateTenant(req.Id, req.Name)
	if err != nil {
		return nil, err
	}

	return s.GetTenant(ctx, &pb.GetTenantRequest{Id: req.Id})
}

// ChangeTenantStatus changes a tenant's status
func (s *AdminServer) ChangeTenantStatus(ctx context.Context, req *pb.ChangeTenantStatusRequest) (*pb.Tenant, error) {
	err := s.tenantService.ChangeTenantStatus(req.Id, models.TenantStatus(req.Status))
	if err != nil {
		return nil, err
	}

	return s.GetTenant(ctx, &pb.GetTenantRequest{Id: req.Id})
}

// ListAuditLogs returns audit logs
func (s *AdminServer) ListAuditLogs(ctx context.Context, req *pb.ListAuditLogsRequest) (*pb.ListAuditLogsResponse, error) {
	var logs []*models.AuditLog
	var err error

	if req.UserId != "" {
		logs, err = s.auditService.GetAuditLogsByUser(req.UserId, int(req.Limit), int(req.Offset))
	} else {
		logs, err = s.auditService.GetAuditLogs(req.TenantId, int(req.Limit), int(req.Offset))
	}

	if err != nil {
		return nil, err
	}

	pbLogs := make([]*pb.AuditEntry, len(logs))
	for i, log := range logs {
		pbLogs[i] = auditLogToProto(log)
	}

	return &pb.ListAuditLogsResponse{
		Entries: pbLogs,
		Total:   int32(len(pbLogs)),
	}, nil
}

// CreateAuditEntry creates an audit log entry
func (s *AdminServer) CreateAuditEntry(ctx context.Context, req *pb.CreateAuditEntryRequest) (*pb.AuditEntry, error) {
	err := s.auditService.LogAction(req.UserId, req.TenantId, models.AuditAction(req.Action), req.Resource, req.ResourceId)
	if err != nil {
		return nil, err
	}

	return &pb.AuditEntry{
		UserId:     req.UserId,
		TenantId:   req.TenantId,
		Action:     req.Action,
		Resource:   req.Resource,
		ResourceId: req.ResourceId,
	}, nil
}

// Helper functions
func roleToProto(role *models.Role) *pb.Role {
	return &pb.Role{
		Id:          role.ID,
		Code:        role.Code,
		Name:        role.Name,
		Description: role.Description,
		TenantId:    role.TenantID,
		Status:      string(role.Status),
		Permissions: role.Permissions,
	}
}

func tenantToProto(tenant *models.Tenant) *pb.Tenant {
	return &pb.Tenant{
		Id:     tenant.ID,
		Name:   tenant.Name,
		Plan:   string(tenant.Plan),
		Status: string(tenant.Status),
		Settings: &pb.TenantSettings{
			MaxUsers:          int32(tenant.Settings.MaxUsers),
			MaxStorage:        tenant.Settings.MaxStorage,
			AllowCustomDomain: tenant.Settings.AllowCustomDomain,
		},
	}
}

func auditLogToProto(log *models.AuditLog) *pb.AuditEntry {
	return &pb.AuditEntry{
		Id:         log.ID,
		UserId:     log.UserID,
		TenantId:   log.TenantID,
		Action:     string(log.Action),
		Resource:   log.Resource,
		ResourceId: log.ResourceID,
		OldValue:   log.OldValue,
		NewValue:   log.NewValue,
		IpAddress:  log.IPAddress,
		UserAgent:  log.UserAgent,
	}
}
