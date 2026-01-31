package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/social_service/internal/models"
	"github.com/mbookeeping/social_service/internal/repository"
	"go.uber.org/zap"
)

var (
	ErrFriendshipNotFound = errors.New("friendship not found")
	ErrFriendshipExists   = errors.New("friendship already exists")
	ErrGroupNotFound      = errors.New("group not found")
)

// SocialService handles social feature business logic
type SocialService struct {
	repo   repository.SocialRepositoryInterface
	logger *zap.Logger
}

// NewSocialService creates a new social service
func NewSocialService(repo repository.SocialRepositoryInterface, logger *zap.Logger) *SocialService {
	return &SocialService{
		repo:   repo,
		logger: logger,
	}
}

// AddFriendInput represents input for adding a friend
type AddFriendInput struct {
	FriendID uuid.UUID
}

// AddFriend adds a new friend (sends friend request)
func (s *SocialService) AddFriend(ctx context.Context, tenantID, userID uuid.UUID, input AddFriendInput) (*models.Friendship, error) {
	// Check if friendship already exists
	existing, err := s.repo.GetFriendship(ctx, tenantID, userID, input.FriendID)
	if err != nil {
		return nil, fmt.Errorf("failed to check friendship: %w", err)
	}
	if existing != nil {
		return nil, ErrFriendshipExists
	}

	now := time.Now()
	f := &models.Friendship{
		ID:        uuid.New(),
		TenantID:  tenantID,
		UserID:    userID,
		FriendID:  input.FriendID,
		Status:    models.FriendStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.CreateFriendship(ctx, f); err != nil {
		return nil, fmt.Errorf("failed to create friendship: %w", err)
	}

	return f, nil
}

// AcceptFriend accepts a friend request
func (s *SocialService) AcceptFriend(ctx context.Context, tenantID, userID, friendshipID uuid.UUID) (*models.Friendship, error) {
	f, err := s.repo.GetFriendshipByID(ctx, friendshipID)
	if err != nil {
		return nil, fmt.Errorf("failed to get friendship: %w", err)
	}
	if f == nil || f.TenantID != tenantID {
		return nil, ErrFriendshipNotFound
	}

	// Verify user is the friend (not the owner)
	if f.FriendID != userID {
		return nil, errors.New("not authorized to accept this friendship")
	}

	if err := s.repo.UpdateFriendshipStatus(ctx, f.ID, models.FriendStatusAccepted); err != nil {
		return nil, fmt.Errorf("failed to accept friendship: %w", err)
	}

	f.Status = models.FriendStatusAccepted
	return f, nil
}

// ListFriends lists all friends for a user
func (s *SocialService) ListFriends(ctx context.Context, tenantID, userID uuid.UUID) ([]*models.Friendship, error) {
	return s.repo.ListFriends(ctx, tenantID, userID)
}

// RemoveFriend removes a friend
func (s *SocialService) RemoveFriend(ctx context.Context, tenantID, userID, friendID uuid.UUID) error {
	f, err := s.repo.GetFriendship(ctx, tenantID, userID, friendID)
	if err != nil {
		return fmt.Errorf("failed to get friendship: %w", err)
	}
	if f == nil {
		return ErrFriendshipNotFound
	}

	return s.repo.UpdateFriendshipStatus(ctx, f.ID, models.FriendStatusBlocked)
}

// CreateAASplitGroupInput represents input for creating an AA split group
type CreateAASplitGroupInput struct {
	Name string
}

// CreateAASplitGroup creates a new AA split group
func (s *SocialService) CreateAASplitGroup(ctx context.Context, tenantID, ownerID uuid.UUID, input CreateAASplitGroupInput) (*models.AASplitGroup, error) {
	now := time.Now()
	g := &models.AASplitGroup{
		ID:        uuid.New(),
		TenantID:  tenantID,
		Name:      input.Name,
		OwnerID:   ownerID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.CreateAASplitGroup(ctx, g); err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	return g, nil
}

// GetAASplitGroup retrieves an AA split group
func (s *SocialService) GetAASplitGroup(ctx context.Context, tenantID, groupID uuid.UUID) (*models.AASplitGroup, error) {
	g, err := s.repo.GetAASplitGroup(ctx, tenantID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get group: %w", err)
	}
	if g == nil {
		return nil, ErrGroupNotFound
	}
	return g, nil
}

// ListAASplitGroups lists AA split groups for a tenant
func (s *SocialService) ListAASplitGroups(ctx context.Context, tenantID uuid.UUID) ([]*models.AASplitGroup, error) {
	return s.repo.ListAASplitGroups(ctx, tenantID)
}

// AddAASplitMemberInput represents input for adding a member to AA split group
type AddAASplitMemberInput struct {
	GroupID uuid.UUID
	UserID  uuid.UUID
}

// AddAASplitMember adds a member to an AA split group
func (s *SocialService) AddAASplitMember(ctx context.Context, tenantID, requesterID uuid.UUID, input AddAASplitMemberInput) error {
	// Verify group exists
	g, err := s.repo.GetAASplitGroup(ctx, tenantID, input.GroupID)
	if err != nil {
		return fmt.Errorf("failed to get group: %w", err)
	}
	if g == nil {
		return ErrGroupNotFound
	}

	// Only owner can add members
	if g.OwnerID != requesterID {
		return errors.New("only group owner can add members")
	}

	m := &models.AASplitMember{
		ID:       uuid.New(),
		GroupID:  input.GroupID,
		UserID:   input.UserID,
		JoinedAt: time.Now(),
	}

	return s.repo.AddAASplitMember(ctx, m)
}

// ListAASplitMembers lists members of an AA split group
func (s *SocialService) ListAASplitMembers(ctx context.Context, tenantID, groupID uuid.UUID) ([]*models.AASplitMember, error) {
	return s.repo.ListAASplitMembers(ctx, groupID)
}
