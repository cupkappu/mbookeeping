package repository

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/social_service/internal/models"
)

// MockSocialRepository is a mock implementation for testing
type MockSocialRepository struct {
	mu            sync.RWMutex
	friendships   map[uuid.UUID]*models.Friendship
	friendshipIdx map[string]uuid.UUID // key: "tenant:user:friend" -> id
	groups        map[uuid.UUID]*models.AASplitGroup
	members       map[uuid.UUID]*models.AASplitMember
	memberIdx     map[string]uuid.UUID // key: "group:user" -> id
}

// NewMockSocialRepository creates a new mock repository
func NewMockSocialRepository() *MockSocialRepository {
	return &MockSocialRepository{
		friendships:   make(map[uuid.UUID]*models.Friendship),
		friendshipIdx: make(map[string]uuid.UUID),
		groups:        make(map[uuid.UUID]*models.AASplitGroup),
		members:       make(map[uuid.UUID]*models.AASplitMember),
		memberIdx:     make(map[string]uuid.UUID),
	}
}

// CreateFriendship creates a new friendship
func (r *MockSocialRepository) CreateFriendship(ctx context.Context, f *models.Friendship) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.friendships[f.ID] = f
	r.friendshipIdx[key(f.TenantID, f.UserID, f.FriendID)] = f.ID
	return nil
}

// GetFriendship gets a friendship by tenant, user, and friend
func (r *MockSocialRepository) GetFriendship(ctx context.Context, tenantID, userID, friendID uuid.UUID) (*models.Friendship, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if id, ok := r.friendshipIdx[key(tenantID, userID, friendID)]; ok {
		return r.friendships[id], nil
	}
	return nil, nil
}

// GetFriendshipByID gets a friendship by ID
func (r *MockSocialRepository) GetFriendshipByID(ctx context.Context, id uuid.UUID) (*models.Friendship, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.friendships[id], nil
}

func (r *MockSocialRepository) UpdateFriendshipStatus(ctx context.Context, id uuid.UUID, status models.FriendStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if f, ok := r.friendships[id]; ok {
		f.Status = status
		f.UpdatedAt = time.Now()
	}
	return nil
}

// ListFriends lists all accepted friends for a user
func (r *MockSocialRepository) ListFriends(ctx context.Context, tenantID, userID uuid.UUID) ([]*models.Friendship, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*models.Friendship
	for _, f := range r.friendships {
		if f.TenantID == tenantID && f.UserID == userID && f.Status == models.FriendStatusAccepted {
			result = append(result, f)
		}
	}
	return result, nil
}

// CreateAASplitGroup creates a new AA split group
func (r *MockSocialRepository) CreateAASplitGroup(ctx context.Context, g *models.AASplitGroup) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.groups[g.ID] = g
	return nil
}

// GetAASplitGroup gets an AA split group by ID
func (r *MockSocialRepository) GetAASplitGroup(ctx context.Context, tenantID, groupID uuid.UUID) (*models.AASplitGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if g, ok := r.groups[groupID]; ok && g.TenantID == tenantID {
		return g, nil
	}
	return nil, nil
}

// ListAASplitGroups lists all AA split groups for a tenant
func (r *MockSocialRepository) ListAASplitGroups(ctx context.Context, tenantID uuid.UUID) ([]*models.AASplitGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*models.AASplitGroup
	for _, g := range r.groups {
		if g.TenantID == tenantID {
			result = append(result, g)
		}
	}
	return result, nil
}

// AddAASplitMember adds a member to an AA split group
func (r *MockSocialRepository) AddAASplitMember(ctx context.Context, m *models.AASplitMember) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.members[m.ID] = m
	r.memberIdx[memberKey(m.GroupID, m.UserID)] = m.ID
	return nil
}

// ListAASplitMembers lists members of an AA split group
func (r *MockSocialRepository) ListAASplitMembers(ctx context.Context, groupID uuid.UUID) ([]*models.AASplitMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*models.AASplitMember
	for _, m := range r.members {
		if m.GroupID == groupID {
			result = append(result, m)
		}
	}
	return result, nil
}

func key(tenantID, userID, friendID uuid.UUID) string {
	return tenantID.String() + ":" + userID.String() + ":" + friendID.String()
}

func memberKey(groupID, userID uuid.UUID) string {
	return groupID.String() + ":" + userID.String()
}
