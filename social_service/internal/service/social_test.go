package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/social_service/internal/models"
	"github.com/mbookeeping/social_service/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func mustParseUUID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		panic(err)
	}
	return id
}

func newTestSocialService() (*SocialService, *repository.MockSocialRepository) {
	logger := zap.NewNop()
	repo := repository.NewMockSocialRepository()
	svc := NewSocialService(repo, logger)
	return svc, repo
}

func TestAddFriend(t *testing.T) {
	svc, _ := newTestSocialService()
	ctx := context.Background()

	tenantID := mustParseUUID("11111111-1111-1111-1111-111111111111")
	userID := mustParseUUID("22222222-2222-2222-2222-222222222222")
	friendID := mustParseUUID("33333333-3333-3333-3333-333333333333")

	t.Run("add new friend", func(t *testing.T) {
		f, err := svc.AddFriend(ctx, tenantID, userID, AddFriendInput{FriendID: friendID})
		require.NoError(t, err)
		assert.NotNil(t, f)
		assert.Equal(t, tenantID, f.TenantID)
		assert.Equal(t, userID, f.UserID)
		assert.Equal(t, friendID, f.FriendID)
		assert.Equal(t, models.FriendStatusPending, f.Status)
		assert.NotEmpty(t, f.ID.String())
	})

	t.Run("friend already exists", func(t *testing.T) {
		_, err := svc.AddFriend(ctx, tenantID, userID, AddFriendInput{FriendID: friendID})
		assert.ErrorIs(t, err, ErrFriendshipExists)
	})
}

func TestAcceptFriend(t *testing.T) {
	svc, _ := newTestSocialService()
	ctx := context.Background()

	tenantID := mustParseUUID("11111111-1111-1111-1111-111111111111")
	userID := mustParseUUID("22222222-2222-2222-2222-222222222222")
	friendID := mustParseUUID("33333333-3333-3333-3333-333333333333")

	t.Run("accept friend request", func(t *testing.T) {
		// Create friendship first
		f, err := svc.AddFriend(ctx, tenantID, userID, AddFriendInput{FriendID: friendID})
		require.NoError(t, err)

		// Friend accepts the request
		accepted, err := svc.AcceptFriend(ctx, tenantID, friendID, f.ID)
		require.NoError(t, err)
		assert.Equal(t, models.FriendStatusAccepted, accepted.Status)
	})

	t.Run("friendship not found", func(t *testing.T) {
		randomID := uuid.New()
		_, err := svc.AcceptFriend(ctx, tenantID, userID, randomID)
		assert.ErrorIs(t, err, ErrFriendshipNotFound)
	})

	t.Run("not authorized to accept", func(t *testing.T) {
		// Create another friendship
		otherUserID := mustParseUUID("44444444-4444-4444-4444-444444444444")
		f, err := svc.AddFriend(ctx, tenantID, userID, AddFriendInput{FriendID: otherUserID})
		require.NoError(t, err)

		// Try to accept as the requester (not the friend)
		_, err = svc.AcceptFriend(ctx, tenantID, userID, f.ID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not authorized")
	})
}

func TestListFriends(t *testing.T) {
	svc, _ := newTestSocialService()
	ctx := context.Background()

	tenantID := mustParseUUID("11111111-1111-1111-1111-111111111111")
	userID := mustParseUUID("22222222-2222-2222-2222-222222222222")
	friend1ID := mustParseUUID("33333333-3333-3333-3333-333333333333")
	friend2ID := mustParseUUID("44444444-4444-4444-4444-444444444444")

	t.Run("list pending friends returns empty", func(t *testing.T) {
		// Add two friends (pending status)
		_, err := svc.AddFriend(ctx, tenantID, userID, AddFriendInput{FriendID: friend1ID})
		require.NoError(t, err)
		_, err = svc.AddFriend(ctx, tenantID, userID, AddFriendInput{FriendID: friend2ID})
		require.NoError(t, err)

		// ListFriends only returns ACCEPTED friends, so pending won't appear
		friends, err := svc.ListFriends(ctx, tenantID, userID)
		require.NoError(t, err)
		assert.Len(t, friends, 0)
	})

	t.Run("list accepted friends only", func(t *testing.T) {
		// Create another user for clean test
		svc2, _ := newTestSocialService()
		userID2 := mustParseUUID("55555555-5555-5555-5555-555555555555")
		friend3ID := mustParseUUID("66666666-6666-6666-6666-666666666666")

		// Accept one friend
		f, err := svc2.AddFriend(ctx, tenantID, userID2, AddFriendInput{FriendID: friend3ID})
		require.NoError(t, err)
		_, err = svc2.AcceptFriend(ctx, tenantID, friend3ID, f.ID)
		require.NoError(t, err)

		friends, err := svc2.ListFriends(ctx, tenantID, userID2)
		require.NoError(t, err)
		// Only accepted friends should be listed
		for _, f := range friends {
			assert.Equal(t, models.FriendStatusAccepted, f.Status)
		}
	})
}

func TestRemoveFriend(t *testing.T) {
	svc, _ := newTestSocialService()
	ctx := context.Background()

	tenantID := mustParseUUID("11111111-1111-1111-1111-111111111111")
	userID := mustParseUUID("22222222-2222-2222-2222-222222222222")
	friendID := mustParseUUID("33333333-3333-3333-3333-333333333333")

	t.Run("remove friend", func(t *testing.T) {
		// Create and accept friendship first
		f, err := svc.AddFriend(ctx, tenantID, userID, AddFriendInput{FriendID: friendID})
		require.NoError(t, err)
		_, err = svc.AcceptFriend(ctx, tenantID, friendID, f.ID)
		require.NoError(t, err)

		// Remove friend - changes status to BLOCKED
		err = svc.RemoveFriend(ctx, tenantID, userID, friendID)
		require.NoError(t, err)

		// ListFriends only returns ACCEPTED, so blocked friend won't appear
		friends, err := svc.ListFriends(ctx, tenantID, userID)
		require.NoError(t, err)
		assert.Len(t, friends, 0)
	})

	t.Run("remove non-existent friend", func(t *testing.T) {
		randomID := uuid.New()
		err := svc.RemoveFriend(ctx, tenantID, userID, randomID)
		assert.ErrorIs(t, err, ErrFriendshipNotFound)
	})
}

func TestAASplitGroup(t *testing.T) {
	svc, _ := newTestSocialService()
	ctx := context.Background()

	tenantID := mustParseUUID("11111111-1111-1111-1111-111111111111")
	ownerID := mustParseUUID("22222222-2222-2222-2222-222222222222")

	t.Run("create group", func(t *testing.T) {
		g, err := svc.CreateAASplitGroup(ctx, tenantID, ownerID, CreateAASplitGroupInput{Name: "Dinner Group"})
		require.NoError(t, err)
		assert.NotNil(t, g)
		assert.Equal(t, tenantID, g.TenantID)
		assert.Equal(t, "Dinner Group", g.Name)
		assert.Equal(t, ownerID, g.OwnerID)
		assert.NotEmpty(t, g.ID.String())
	})

	t.Run("get group", func(t *testing.T) {
		// Create group first
		created, err := svc.CreateAASplitGroup(ctx, tenantID, ownerID, CreateAASplitGroupInput{Name: "Lunch Group"})
		require.NoError(t, err)

		// Get group
		g, err := svc.GetAASplitGroup(ctx, tenantID, created.ID)
		require.NoError(t, err)
		assert.NotNil(t, g)
		assert.Equal(t, created.ID, g.ID)
	})

	t.Run("get non-existent group", func(t *testing.T) {
		randomID := uuid.New()
		g, err := svc.GetAASplitGroup(ctx, tenantID, randomID)
		assert.ErrorIs(t, err, ErrGroupNotFound)
		assert.Nil(t, g)
	})

	t.Run("list groups", func(t *testing.T) {
		svc2, _ := newTestSocialService()
		// Create multiple groups
		_, err := svc2.CreateAASplitGroup(ctx, tenantID, ownerID, CreateAASplitGroupInput{Name: "Group 1"})
		require.NoError(t, err)
		_, err = svc2.CreateAASplitGroup(ctx, tenantID, ownerID, CreateAASplitGroupInput{Name: "Group 2"})
		require.NoError(t, err)

		groups, err := svc2.ListAASplitGroups(ctx, tenantID)
		require.NoError(t, err)
		assert.Len(t, groups, 2)
	})
}

func TestAASplitMember(t *testing.T) {
	svc, _ := newTestSocialService()
	ctx := context.Background()

	tenantID := mustParseUUID("11111111-1111-1111-1111-111111111111")
	ownerID := mustParseUUID("22222222-2222-2222-2222-222222222222")
	memberID := mustParseUUID("33333333-3333-3333-3333-333333333333")
	nonOwnerID := mustParseUUID("44444444-4444-4444-4444-444444444444")

	t.Run("add member", func(t *testing.T) {
		// Create group first
		g, err := svc.CreateAASplitGroup(ctx, tenantID, ownerID, CreateAASplitGroupInput{Name: "Test Group"})
		require.NoError(t, err)

		// Add member
		err = svc.AddAASplitMember(ctx, tenantID, ownerID, AddAASplitMemberInput{
			GroupID: g.ID,
			UserID:  memberID,
		})
		require.NoError(t, err)

		// Verify member was added
		members, err := svc.ListAASplitMembers(ctx, tenantID, g.ID)
		require.NoError(t, err)
		assert.Len(t, members, 1)
		assert.Equal(t, memberID, members[0].UserID)
	})

	t.Run("non-owner cannot add member", func(t *testing.T) {
		// Create group first
		g, err := svc.CreateAASplitGroup(ctx, tenantID, ownerID, CreateAASplitGroupInput{Name: "Private Group"})
		require.NoError(t, err)

		// Try to add member as non-owner
		err = svc.AddAASplitMember(ctx, tenantID, nonOwnerID, AddAASplitMemberInput{
			GroupID: g.ID,
			UserID:  memberID,
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "only group owner")
	})

	t.Run("add member to non-existent group", func(t *testing.T) {
		randomID := uuid.New()
		err := svc.AddAASplitMember(ctx, tenantID, ownerID, AddAASplitMemberInput{
			GroupID: randomID,
			UserID:  memberID,
		})
		assert.ErrorIs(t, err, ErrGroupNotFound)
	})

	t.Run("list members", func(t *testing.T) {
		// Create group
		g, err := svc.CreateAASplitGroup(ctx, tenantID, ownerID, CreateAASplitGroupInput{Name: "Members Group"})
		require.NoError(t, err)

		// Add multiple members
		memberIDs := []uuid.UUID{
			mustParseUUID("55555555-5555-5555-5555-555555555555"),
			mustParseUUID("66666666-6666-6666-6666-666666666666"),
		}
		for _, mid := range memberIDs {
			err = svc.AddAASplitMember(ctx, tenantID, ownerID, AddAASplitMemberInput{
				GroupID: g.ID,
				UserID:  mid,
			})
			require.NoError(t, err)
		}

		// List members
		members, err := svc.ListAASplitMembers(ctx, tenantID, g.ID)
		require.NoError(t, err)
		assert.Len(t, members, 2)
	})
}

func TestFriendStatusConversion(t *testing.T) {
	tests := []struct {
		status models.FriendStatus
		want   string
	}{
		{models.FriendStatusPending, "PENDING"},
		{models.FriendStatusAccepted, "ACCEPTED"},
		{models.FriendStatusRejected, "REJECTED"},
		{models.FriendStatusBlocked, "BLOCKED"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, string(tt.status))
		})
	}
}

func TestServiceWithRealisticData(t *testing.T) {
	svc, _ := newTestSocialService()
	ctx := context.Background()

	tenantID := mustParseUUID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	userID := mustParseUUID("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")

	t.Run("full friend workflow", func(t *testing.T) {
		// 1. User sends friend request to friend1
		friend1ID := mustParseUUID("cccccccc-cccc-cccc-cccc-cccccccccccc")
		f1, err := svc.AddFriend(ctx, tenantID, userID, AddFriendInput{FriendID: friend1ID})
		require.NoError(t, err)
		assert.Equal(t, models.FriendStatusPending, f1.Status)

		// 2. User sends friend request to friend2
		friend2ID := mustParseUUID("dddddddd-dddd-dddd-dddd-dddddddddddd")
		_, err = svc.AddFriend(ctx, tenantID, userID, AddFriendInput{FriendID: friend2ID})
		require.NoError(t, err)

		// 3. friend1 accepts
		f1Accepted, err := svc.AcceptFriend(ctx, tenantID, friend1ID, f1.ID)
		require.NoError(t, err)
		assert.Equal(t, models.FriendStatusAccepted, f1Accepted.Status)

		// 4. List friends - should only show accepted
		friends, err := svc.ListFriends(ctx, tenantID, userID)
		require.NoError(t, err)
		assert.Len(t, friends, 1)
		assert.Equal(t, friend1ID, friends[0].FriendID)
	})
}

func TestAASplitGroupTimestamps(t *testing.T) {
	svc, _ := newTestSocialService()
	ctx := context.Background()

	tenantID := mustParseUUID("11111111-1111-1111-1111-111111111111")
	ownerID := mustParseUUID("22222222-2222-2222-2222-222222222222")

	before := time.Now()
	g, err := svc.CreateAASplitGroup(ctx, tenantID, ownerID, CreateAASplitGroupInput{Name: "Timed Group"})
	require.NoError(t, err)
	after := time.Now()

	assert.True(t, g.CreatedAt.After(before) || g.CreatedAt.Equal(before))
	assert.True(t, g.CreatedAt.Before(after) || g.CreatedAt.Equal(after))
	assert.Equal(t, g.CreatedAt, g.UpdatedAt)
}
