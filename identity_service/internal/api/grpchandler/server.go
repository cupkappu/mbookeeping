package grpchandler

import (
	"context"
	"errors"

	"identity_service/api/proto/identity"
	"identity_service/internal/models"
	"identity_service/internal/repository"
	"identity_service/internal/service"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// IdentityServer implements the identity gRPC service
type IdentityServer struct {
	identity.UnimplementedIdentityServiceServer
	userRepo    *repository.UserRepository
	tenantRepo  *repository.TenantRepository
	jwtService  *service.JWTService
	bcryptCost  int
	logger      *zap.Logger
}

// NewIdentityServer creates a new identity gRPC server
func NewIdentityServer(
	userRepo *repository.UserRepository,
	tenantRepo *repository.TenantRepository,
	jwtService *service.JWTService,
	bcryptCost int,
	logger *zap.Logger,
) *IdentityServer {
	return &IdentityServer{
		userRepo:   userRepo,
		tenantRepo: tenantRepo,
		jwtService: jwtService,
		bcryptCost: bcryptCost,
		logger:     logger,
	}
}

// Register creates a new user account
func (s *IdentityServer) Register(ctx context.Context, req *identity.RegisterRequest) (*identity.RegisterResponse, error) {
	// Create tenant first
	tenantName := req.TenantName
	if tenantName == "" {
		tenantName = req.Email
	}
	tenant := models.NewTenant(tenantName)

	if err := s.tenantRepo.Create(tenant); err != nil {
		s.logger.Error("failed to create tenant", zap.Error(err))
		return nil, errors.New("failed to create tenant")
	}

	// Hash password
	passwordHash, err := service.HashPassword(req.Password, s.bcryptCost)
	if err != nil {
		s.logger.Error("failed to hash password", zap.Error(err))
		return nil, errors.New("failed to process password")
	}

	// Create user
	user := models.NewUser(req.Email, passwordHash, tenant.ID)

	if err := s.userRepo.Create(user); err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return nil, errors.New("failed to create user")
	}

	// Generate token
	token, err := s.jwtService.GenerateToken(user.ID, user.TenantID, user.Email)
	if err != nil {
		s.logger.Error("failed to generate token", zap.Error(err))
		return nil, errors.New("failed to generate token")
	}

	s.logger.Info("user registered", zap.String("user_id", user.ID), zap.String("email", user.Email))

	return &identity.RegisterResponse{
		User:  userToProto(user),
		Token: token,
	}, nil
}

// Login authenticates a user and returns a JWT token
func (s *IdentityServer) Login(ctx context.Context, req *identity.LoginRequest) (*identity.LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, errors.New("invalid credentials")
		}
		s.logger.Error("failed to get user", zap.Error(err))
		return nil, errors.New("login failed")
	}

	if user.Status != models.UserStatusActive {
		return nil, errors.New("account is not active")
	}

	if err := service.CheckPassword(req.Password, user.PasswordHash); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := s.jwtService.GenerateToken(user.ID, user.TenantID, user.Email)
	if err != nil {
		s.logger.Error("failed to generate token", zap.Error(err))
		return nil, errors.New("failed to generate token")
	}

	s.logger.Info("user logged in", zap.String("user_id", user.ID), zap.String("email", user.Email))

	return &identity.LoginResponse{
		User:  userToProto(user),
		Token: token,
	}, nil
}

// ValidateToken validates a JWT token and returns user info
func (s *IdentityServer) ValidateToken(ctx context.Context, req *identity.ValidateTokenRequest) (*identity.ValidateTokenResponse, error) {
	claims, err := s.jwtService.ValidateToken(req.Token)
	if err != nil {
		return &identity.ValidateTokenResponse{
			Valid:        false,
			ErrorMessage: err.Error(),
		}, nil
	}

	user, err := s.userRepo.GetByID(claims.UserID)
	if err != nil {
		return &identity.ValidateTokenResponse{
			Valid:        false,
			ErrorMessage: "user not found",
		}, nil
	}

	return &identity.ValidateTokenResponse{
		Valid: true,
		User:  userToProto(user),
	}, nil
}

// GetUserByID retrieves a user by their ID
func (s *IdentityServer) GetUserByID(ctx context.Context, req *identity.GetUserByIDRequest) (*identity.GetUserByIDResponse, error) {
	user, err := s.userRepo.GetByID(req.UserId)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return &identity.GetUserByIDResponse{
				User:  nil,
				Found: false,
			}, nil
		}
		s.logger.Error("failed to get user", zap.Error(err))
		return nil, errors.New("failed to get user")
	}

	return &identity.GetUserByIDResponse{
		User:  userToProto(user),
		Found: true,
	}, nil
}

// GetUserByEmail retrieves a user by their email
func (s *IdentityServer) GetUserByEmail(ctx context.Context, req *identity.GetUserByEmailRequest) (*identity.GetUserByEmailResponse, error) {
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return &identity.GetUserByEmailResponse{
				User:  nil,
				Found: false,
			}, nil
		}
		s.logger.Error("failed to get user", zap.Error(err))
		return nil, errors.New("failed to get user")
	}

	return &identity.GetUserByEmailResponse{
		User:  userToProto(user),
		Found: true,
	}, nil
}

// userToProto converts a User model to proto message
func userToProto(user *models.User) *identity.User {
	return &identity.User{
		Id:        user.ID,
		TenantId:  user.TenantID,
		Email:     user.Email,
		Status:    string(user.Status),
		CreatedAt: timestamppb.New(user.CreatedAt),
		UpdatedAt: timestamppb.New(user.UpdatedAt),
	}
}
