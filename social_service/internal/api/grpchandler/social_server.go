package grpchandler

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/mbookeeping/social_service/api/proto/social"
	"github.com/mbookeeping/social_service/internal/models"
	"github.com/mbookeeping/social_service/internal/service"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// SocialServer implements the social gRPC service
type SocialServer struct {
	social.UnimplementedSocialServiceServer
	svc   *service.SocialService
	logger *zap.Logger
}

// NewSocialServer creates a new social gRPC server
func NewSocialServer(svc *service.SocialService, logger *zap.Logger) *SocialServer {
	return &SocialServer{
		svc:   svc,
		logger: logger,
	}
}

func (s *SocialServer) AddFriend(ctx context.Context, req *social.AddFriendRequest) (*social.AddFriendResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &social.AddFriendResponse{ErrorMessage: "invalid tenant_id"}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &social.AddFriendResponse{ErrorMessage: "invalid user_id"}, nil
	}

	friendID, err := uuid.Parse(req.FriendId)
	if err != nil {
		return &social.AddFriendResponse{ErrorMessage: "invalid friend_id"}, nil
	}

	f, err := s.svc.AddFriend(ctx, tenantID, userID, service.AddFriendInput{FriendID: friendID})
	if err != nil {
		s.logger.Error("failed to add friend", zap.Error(err))
		return &social.AddFriendResponse{ErrorMessage: err.Error()}, nil
	}

	return &social.AddFriendResponse{
		Friendship: friendshipToProto(f),
	}, nil
}

func (s *SocialServer) AcceptFriend(ctx context.Context, req *social.AcceptFriendRequest) (*social.AcceptFriendResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &social.AcceptFriendResponse{ErrorMessage: "invalid tenant_id"}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &social.AcceptFriendResponse{ErrorMessage: "invalid user_id"}, nil
	}

	friendshipID, err := uuid.Parse(req.FriendshipId)
	if err != nil {
		return &social.AcceptFriendResponse{ErrorMessage: "invalid friendship_id"}, nil
	}

	f, err := s.svc.AcceptFriend(ctx, tenantID, userID, friendshipID)
	if err != nil {
		s.logger.Error("failed to accept friend", zap.Error(err))
		return &social.AcceptFriendResponse{ErrorMessage: err.Error()}, nil
	}

	return &social.AcceptFriendResponse{
		Friendship: friendshipToProto(f),
	}, nil
}

func (s *SocialServer) ListFriends(ctx context.Context, req *social.ListFriendsRequest) (*social.ListFriendsResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &social.ListFriendsResponse{ErrorMessage: "invalid tenant_id"}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &social.ListFriendsResponse{ErrorMessage: "invalid user_id"}, nil
	}

	friends, err := s.svc.ListFriends(ctx, tenantID, userID)
	if err != nil {
		s.logger.Error("failed to list friends", zap.Error(err))
		return &social.ListFriendsResponse{ErrorMessage: err.Error()}, nil
	}

	protos := make([]*social.FriendshipProto, len(friends))
	for i, f := range friends {
		protos[i] = friendshipToProto(f)
	}

	return &social.ListFriendsResponse{
		Friendships: protos,
		TotalCount:  int32(len(friends)),
	}, nil
}

func (s *SocialServer) RemoveFriend(ctx context.Context, req *social.RemoveFriendRequest) (*social.RemoveFriendResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &social.RemoveFriendResponse{ErrorMessage: "invalid tenant_id"}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &social.RemoveFriendResponse{ErrorMessage: "invalid user_id"}, nil
	}

	friendID, err := uuid.Parse(req.FriendId)
	if err != nil {
		return &social.RemoveFriendResponse{ErrorMessage: "invalid friend_id"}, nil
	}

	err = s.svc.RemoveFriend(ctx, tenantID, userID, friendID)
	if err != nil {
		if errors.Is(err, service.ErrFriendshipNotFound) {
			return &social.RemoveFriendResponse{ErrorMessage: "friendship not found"}, nil
		}
		s.logger.Error("failed to remove friend", zap.Error(err))
		return &social.RemoveFriendResponse{ErrorMessage: err.Error()}, nil
	}

	return &social.RemoveFriendResponse{}, nil
}

func (s *SocialServer) CreateAASplitGroup(ctx context.Context, req *social.CreateAASplitGroupRequest) (*social.CreateAASplitGroupResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &social.CreateAASplitGroupResponse{ErrorMessage: "invalid tenant_id"}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &social.CreateAASplitGroupResponse{ErrorMessage: "invalid user_id"}, nil
	}

	g, err := s.svc.CreateAASplitGroup(ctx, tenantID, userID, service.CreateAASplitGroupInput{Name: req.Name})
	if err != nil {
		s.logger.Error("failed to create group", zap.Error(err))
		return &social.CreateAASplitGroupResponse{ErrorMessage: err.Error()}, nil
	}

	return &social.CreateAASplitGroupResponse{
		Group: groupToProto(g),
	}, nil
}

func (s *SocialServer) GetAASplitGroup(ctx context.Context, req *social.GetAASplitGroupRequest) (*social.GetAASplitGroupResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &social.GetAASplitGroupResponse{ErrorMessage: "invalid tenant_id"}, nil
	}

	groupID, err := uuid.Parse(req.GroupId)
	if err != nil {
		return &social.GetAASplitGroupResponse{ErrorMessage: "invalid group_id"}, nil
	}

	g, err := s.svc.GetAASplitGroup(ctx, tenantID, groupID)
	if err != nil {
		s.logger.Error("failed to get group", zap.Error(err))
		return &social.GetAASplitGroupResponse{ErrorMessage: err.Error()}, nil
	}
	if g == nil {
		return &social.GetAASplitGroupResponse{Found: false}, nil
	}

	return &social.GetAASplitGroupResponse{
		Group: groupToProto(g),
		Found: true,
	}, nil
}

func (s *SocialServer) ListAASplitGroups(ctx context.Context, req *social.ListAASplitGroupsRequest) (*social.ListAASplitGroupsResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &social.ListAASplitGroupsResponse{ErrorMessage: "invalid tenant_id"}, nil
	}

	groups, err := s.svc.ListAASplitGroups(ctx, tenantID)
	if err != nil {
		s.logger.Error("failed to list groups", zap.Error(err))
		return &social.ListAASplitGroupsResponse{ErrorMessage: err.Error()}, nil
	}

	protos := make([]*social.AASplitGroupProto, len(groups))
	for i, g := range groups {
		protos[i] = groupToProto(g)
	}

	return &social.ListAASplitGroupsResponse{
		Groups:     protos,
		TotalCount: int32(len(groups)),
	}, nil
}

func (s *SocialServer) AddAASplitMember(ctx context.Context, req *social.AddAASplitMemberRequest) (*social.AddAASplitMemberResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &social.AddAASplitMemberResponse{ErrorMessage: "invalid tenant_id"}, nil
	}

	requesterID, err := uuid.Parse(req.RequesterId)
	if err != nil {
		return &social.AddAASplitMemberResponse{ErrorMessage: "invalid requester_id"}, nil
	}

	groupID, err := uuid.Parse(req.GroupId)
	if err != nil {
		return &social.AddAASplitMemberResponse{ErrorMessage: "invalid group_id"}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &social.AddAASplitMemberResponse{ErrorMessage: "invalid user_id"}, nil
	}

	err = s.svc.AddAASplitMember(ctx, tenantID, requesterID, service.AddAASplitMemberInput{
		GroupID: groupID,
		UserID:  userID,
	})
	if err != nil {
		s.logger.Error("failed to add member", zap.Error(err))
		return &social.AddAASplitMemberResponse{ErrorMessage: err.Error()}, nil
	}

	return &social.AddAASplitMemberResponse{}, nil
}

func (s *SocialServer) ListAASplitMembers(ctx context.Context, req *social.ListAASplitMembersRequest) (*social.ListAASplitMembersResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &social.ListAASplitMembersResponse{ErrorMessage: "invalid tenant_id"}, nil
	}

	groupID, err := uuid.Parse(req.GroupId)
	if err != nil {
		return &social.ListAASplitMembersResponse{ErrorMessage: "invalid group_id"}, nil
	}

	members, err := s.svc.ListAASplitMembers(ctx, tenantID, groupID)
	if err != nil {
		s.logger.Error("failed to list members", zap.Error(err))
		return &social.ListAASplitMembersResponse{ErrorMessage: err.Error()}, nil
	}

	protos := make([]*social.AASplitMemberProto, len(members))
	for i, m := range members {
		protos[i] = memberToProto(m)
	}

	return &social.ListAASplitMembersResponse{
		Members:    protos,
		TotalCount: int32(len(members)),
	}, nil
}

func friendshipToProto(f *models.Friendship) *social.FriendshipProto {
	return &social.FriendshipProto{
		Id:        f.ID.String(),
		TenantId:  f.TenantID.String(),
		UserId:    f.UserID.String(),
		FriendId:  f.FriendID.String(),
		Status:    friendStatusToProto(f.Status),
		CreatedAt: timestamppb.New(f.CreatedAt),
		UpdatedAt: timestamppb.New(f.UpdatedAt),
	}
}

func friendStatusToProto(s models.FriendStatus) social.FriendStatusProto {
	switch s {
	case models.FriendStatusPending:
		return social.FriendStatusProto_PENDING
	case models.FriendStatusAccepted:
		return social.FriendStatusProto_ACCEPTED
	case models.FriendStatusRejected:
		return social.FriendStatusProto_REJECTED
	case models.FriendStatusBlocked:
		return social.FriendStatusProto_BLOCKED
	default:
		return social.FriendStatusProto_UNSPECIFIED
	}
}

func groupToProto(g *models.AASplitGroup) *social.AASplitGroupProto {
	return &social.AASplitGroupProto{
		Id:        g.ID.String(),
		TenantId:  g.TenantID.String(),
		Name:      g.Name,
		OwnerId:   g.OwnerID.String(),
		CreatedAt: timestamppb.New(g.CreatedAt),
		UpdatedAt: timestamppb.New(g.UpdatedAt),
	}
}

func memberToProto(m *models.AASplitMember) *social.AASplitMemberProto {
	return &social.AASplitMemberProto{
		Id:       m.ID.String(),
		GroupId:  m.GroupID.String(),
		UserId:   m.UserID.String(),
		JoinedAt: timestamppb.New(m.JoinedAt),
	}
}
