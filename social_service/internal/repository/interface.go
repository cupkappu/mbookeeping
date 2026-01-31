package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/mbookeeping/social_service/internal/models"
)

// SocialRepositoryInterface defines the interface for social data operations
type SocialRepositoryInterface interface {
	CreateFriendship(ctx context.Context, f *models.Friendship) error
	GetFriendship(ctx context.Context, tenantID, userID, friendID uuid.UUID) (*models.Friendship, error)
	GetFriendshipByID(ctx context.Context, id uuid.UUID) (*models.Friendship, error)
	UpdateFriendshipStatus(ctx context.Context, id uuid.UUID, status models.FriendStatus) error
	ListFriends(ctx context.Context, tenantID, userID uuid.UUID) ([]*models.Friendship, error)
	CreateAASplitGroup(ctx context.Context, g *models.AASplitGroup) error
	GetAASplitGroup(ctx context.Context, tenantID, groupID uuid.UUID) (*models.AASplitGroup, error)
	ListAASplitGroups(ctx context.Context, tenantID uuid.UUID) ([]*models.AASplitGroup, error)
	AddAASplitMember(ctx context.Context, m *models.AASplitMember) error
	ListAASplitMembers(ctx context.Context, groupID uuid.UUID) ([]*models.AASplitMember, error)
}
