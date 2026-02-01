package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/social_service/internal/models"
	_ "github.com/lib/pq"
)

// SocialRepository handles database operations for social features
type SocialRepository struct {
	db          *sql.DB
	tablePrefix string
}

// NewSocialRepository creates a new social repository
func NewSocialRepository(db *sql.DB, tablePrefix string) *SocialRepository {
	return &SocialRepository{
		db:          db,
		tablePrefix: tablePrefix,
	}
}

func (r *SocialRepository) tableName(name string) string {
	return r.tablePrefix + name
}

// InitSchema creates the required tables
func (r *SocialRepository) InitSchema(ctx context.Context) error {
	friendshipsTable := r.tableName("friendships")
	groupsTable := r.tableName("aa_split_groups")
	membersTable := r.tableName("aa_split_members")

	// Create friendships table
	friendshipsSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id UUID PRIMARY KEY,
			tenant_id UUID NOT NULL,
			user_id UUID NOT NULL,
			friend_id UUID NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			UNIQUE(tenant_id, user_id, friend_id)
		)
	`, friendshipsTable)

	_, err := r.db.ExecContext(ctx, friendshipsSQL)
	if err != nil {
		return fmt.Errorf("failed to create friendships table: %w", err)
	}

	// Create AA split groups table
	groupsSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id UUID PRIMARY KEY,
			tenant_id UUID NOT NULL,
			name VARCHAR(255) NOT NULL,
			owner_id UUID NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`, groupsTable)

	_, err = r.db.ExecContext(ctx, groupsSQL)
	if err != nil {
		return fmt.Errorf("failed to create groups table: %w", err)
	}

	// Create AA split members table
	membersSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id UUID PRIMARY KEY,
			group_id UUID NOT NULL REFERENCES %s(id),
			user_id UUID NOT NULL,
			joined_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			UNIQUE(group_id, user_id)
		)
	`, membersTable, groupsTable)

	_, err = r.db.ExecContext(ctx, membersSQL)
	if err != nil {
		return fmt.Errorf("failed to create members table: %w", err)
	}

	// Create indexes
	indexSQL := fmt.Sprintf(`
		CREATE INDEX IF NOT EXISTS idx_%sfriendships_tenant ON %s(tenant_id);
		CREATE INDEX IF NOT EXISTS idx_%sfriendships_user ON %s(user_id);
		CREATE INDEX IF NOT EXISTS idx_%sfriendships_friend ON %s(friend_id);
		CREATE INDEX IF NOT EXISTS idx_%sgroups_tenant ON %s(tenant_id);
		CREATE INDEX IF NOT EXISTS idx_%smembers_group ON %s(group_id);
	`, r.tablePrefix, friendshipsTable,
		r.tablePrefix, friendshipsTable,
		r.tablePrefix, friendshipsTable,
		r.tablePrefix, groupsTable,
		r.tablePrefix, membersTable)

	_, err = r.db.ExecContext(ctx, indexSQL)
	if err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

// CreateFriendship creates a new friendship
func (r *SocialRepository) CreateFriendship(ctx context.Context, f *models.Friendship) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, user_id, friend_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, r.tableName("friendships"))

	_, err := r.db.ExecContext(ctx, query,
		f.ID, f.TenantID, f.UserID, f.FriendID, f.Status, f.CreatedAt, f.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create friendship: %w", err)
	}

	return nil
}

// GetFriendship retrieves a friendship by user and friend
func (r *SocialRepository) GetFriendship(ctx context.Context, tenantID, userID, friendID uuid.UUID) (*models.Friendship, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, user_id, friend_id, status, created_at, updated_at
		FROM %s
		WHERE tenant_id = $1 AND ((user_id = $2 AND friend_id = $3) OR (user_id = $3 AND friend_id = $2))
	`, r.tableName("friendships"))

	var f models.Friendship
	err := r.db.QueryRowContext(ctx, query, tenantID, userID, friendID).Scan(
		&f.ID, &f.TenantID, &f.UserID, &f.FriendID, &f.Status, &f.CreatedAt, &f.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get friendship: %w", err)
	}

	return &f, nil
}

// GetFriendshipByID retrieves a friendship by ID
func (r *SocialRepository) GetFriendshipByID(ctx context.Context, id uuid.UUID) (*models.Friendship, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, user_id, friend_id, status, created_at, updated_at
		FROM %s WHERE id = $1
	`, r.tableName("friendships"))

	var f models.Friendship
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&f.ID, &f.TenantID, &f.UserID, &f.FriendID, &f.Status, &f.CreatedAt, &f.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get friendship by ID: %w", err)
	}

	return &f, nil
}

// ListFriends lists all friends for a user
func (r *SocialRepository) ListFriends(ctx context.Context, tenantID, userID uuid.UUID) ([]*models.Friendship, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, user_id, friend_id, status, created_at, updated_at
		FROM %s
		WHERE tenant_id = $1 AND user_id = $2 AND status = 'ACCEPTED'
		ORDER BY updated_at DESC
	`, r.tableName("friendships"))

	rows, err := r.db.QueryContext(ctx, query, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list friends: %w", err)
	}
	defer rows.Close()

	var friendships []*models.Friendship
	for rows.Next() {
		var f models.Friendship
		err := rows.Scan(
			&f.ID, &f.TenantID, &f.UserID, &f.FriendID, &f.Status, &f.CreatedAt, &f.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan friendship: %w", err)
		}
		friendships = append(friendships, &f)
	}

	return friendships, nil
}

// UpdateFriendshipStatus updates the status of a friendship
func (r *SocialRepository) UpdateFriendshipStatus(ctx context.Context, id uuid.UUID, status models.FriendStatus) error {
	query := fmt.Sprintf(`
		UPDATE %s SET status = $1, updated_at = $2 WHERE id = $3
	`, r.tableName("friendships"))

	_, err := r.db.ExecContext(ctx, query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update friendship status: %w", err)
	}

	return nil
}

// CreateAASplitGroup creates a new AA split group
func (r *SocialRepository) CreateAASplitGroup(ctx context.Context, g *models.AASplitGroup) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, name, owner_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, r.tableName("aa_split_groups"))

	_, err := r.db.ExecContext(ctx, query,
		g.ID, g.TenantID, g.Name, g.OwnerID, g.CreatedAt, g.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create group: %w", err)
	}

	return nil
}

// GetAASplitGroup retrieves an AA split group by ID
func (r *SocialRepository) GetAASplitGroup(ctx context.Context, tenantID, id uuid.UUID) (*models.AASplitGroup, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, name, owner_id, created_at, updated_at
		FROM %s WHERE id = $1 AND tenant_id = $2
	`, r.tableName("aa_split_groups"))

	var g models.AASplitGroup
	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&g.ID, &g.TenantID, &g.Name, &g.OwnerID, &g.CreatedAt, &g.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get group: %w", err)
	}

	return &g, nil
}

// ListAASplitGroups lists AA split groups for a tenant
func (r *SocialRepository) ListAASplitGroups(ctx context.Context, tenantID uuid.UUID) ([]*models.AASplitGroup, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, name, owner_id, created_at, updated_at
		FROM %s WHERE tenant_id = $1 ORDER BY created_at DESC
	`, r.tableName("aa_split_groups"))

	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list groups: %w", err)
	}
	defer rows.Close()

	var groups []*models.AASplitGroup
	for rows.Next() {
		var g models.AASplitGroup
		err := rows.Scan(
			&g.ID, &g.TenantID, &g.Name, &g.OwnerID, &g.CreatedAt, &g.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, &g)
	}

	return groups, nil
}

// AddAASplitMember adds a member to an AA split group
func (r *SocialRepository) AddAASplitMember(ctx context.Context, m *models.AASplitMember) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (id, group_id, user_id, joined_at)
		VALUES ($1, $2, $3, $4)
	`, r.tableName("aa_split_members"))

	_, err := r.db.ExecContext(ctx, query, m.ID, m.GroupID, m.UserID, m.JoinedAt)
	if err != nil {
		return fmt.Errorf("failed to add member: %w", err)
	}

	return nil
}

// ListAASplitMembers lists members of an AA split group
func (r *SocialRepository) ListAASplitMembers(ctx context.Context, groupID uuid.UUID) ([]*models.AASplitMember, error) {
	query := fmt.Sprintf(`
		SELECT id, group_id, user_id, joined_at
		FROM %s WHERE group_id = $1 ORDER BY joined_at ASC
	`, r.tableName("aa_split_members"))

	rows, err := r.db.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to list members: %w", err)
	}
	defer rows.Close()

	var members []*models.AASplitMember
	for rows.Next() {
		var m models.AASplitMember
		err := rows.Scan(&m.ID, &m.GroupID, &m.UserID, &m.JoinedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}
		members = append(members, &m)
	}

	return members, nil
}
