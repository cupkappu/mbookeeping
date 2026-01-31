package models

import (
	"time"

	"github.com/google/uuid"
)

// FriendStatus represents the status of a friend request
type FriendStatus string

const (
	FriendStatusPending  FriendStatus = "PENDING"
	FriendStatusAccepted FriendStatus = "ACCEPTED"
	FriendStatusRejected FriendStatus = "REJECTED"
	FriendStatusBlocked  FriendStatus = "BLOCKED"
)

// Friendship represents a friend relationship between two users
type Friendship struct {
	ID         uuid.UUID    `json:"id" db:"id"`
	TenantID   uuid.UUID    `json:"tenant_id" db:"tenant_id"`
	UserID     uuid.UUID    `json:"user_id" db:"user_id"`       // The user who owns this friendship
	FriendID   uuid.UUID    `json:"friend_id" db:"friend_id"`   // The friend
	Status     FriendStatus `json:"status" db:"status"`
	CreatedAt  time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at" db:"updated_at"`
}

// AASplitGroup represents a group for AA expense splitting
type AASplitGroup struct {
	ID        uuid.UUID `json:"id" db:"id"`
	TenantID  uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Name      string    `json:"name" db:"name"`
	OwnerID   uuid.UUID `json:"owner_id" db:"owner_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// AASplitMember represents a member of an AA split group
type AASplitMember struct {
	ID         uuid.UUID    `json:"id" db:"id"`
	GroupID    uuid.UUID    `json:"group_id" db:"group_id"`
	UserID     uuid.UUID    `json:"user_id" db:"user_id"`
	JoinedAt   time.Time    `json:"joined_at" db:"joined_at"`
}
