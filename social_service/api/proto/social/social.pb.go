package social

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// FriendStatusProto represents friendship status
type FriendStatusProto int32

const (
	FriendStatusProto_UNSPECIFIED FriendStatusProto = 0
	FriendStatusProto_PENDING    FriendStatusProto = 1
	FriendStatusProto_ACCEPTED   FriendStatusProto = 2
	FriendStatusProto_REJECTED   FriendStatusProto = 3
	FriendStatusProto_BLOCKED    FriendStatusProto = 4
)

func (x FriendStatusProto) String() string {
	switch x {
	case FriendStatusProto_UNSPECIFIED:
		return "UNSPECIFIED"
	case FriendStatusProto_PENDING:
		return "PENDING"
	case FriendStatusProto_ACCEPTED:
		return "ACCEPTED"
	case FriendStatusProto_REJECTED:
		return "REJECTED"
	case FriendStatusProto_BLOCKED:
		return "BLOCKED"
	default:
		return "UNKNOWN"
	}
}

func (FriendStatusProto) Descriptor() protoreflect.EnumDescriptor {
	return nil
}

func (FriendStatusProto) Type() protoreflect.EnumType {
	return nil
}

func (x FriendStatusProto) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

// FriendshipProto represents a friendship
type FriendshipProto struct {
	Id        string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	TenantId  string                 `protobuf:"bytes,2,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	UserId    string                 `protobuf:"bytes,3,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	FriendId  string                 `protobuf:"bytes,4,opt,name=friend_id,json=friendId,proto3" json:"friend_id,omitempty"`
	Status    FriendStatusProto      `protobuf:"varint,5,opt,name=status,proto3,enum=social.FriendStatusProto" json:"status,omitempty"`
	CreatedAt *timestamppb.Timestamp `protobuf:"bytes,6,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt *timestamppb.Timestamp `protobuf:"bytes,7,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
}

func (x *FriendshipProto) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *FriendshipProto) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

// AddFriendRequest
type AddFriendRequest struct {
	TenantId string `protobuf:"bytes,1,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	UserId   string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	FriendId string `protobuf:"bytes,3,opt,name=friend_id,json=friendId,proto3" json:"friend_id,omitempty"`
}

func (x *AddFriendRequest) GetTenantId() string {
	if x != nil {
		return x.TenantId
	}
	return ""
}

// AddFriendResponse
type AddFriendResponse struct {
	Friendship   *FriendshipProto `protobuf:"bytes,1,opt,name=friendship,proto3" json:"friendship,omitempty"`
	ErrorMessage string           `protobuf:"bytes,2,opt,name=error_message,json=errorMessage,proto3" json:"error_message,omitempty"`
}

// AcceptFriendRequest
type AcceptFriendRequest struct {
	TenantId     string `protobuf:"bytes,1,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	UserId       string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	FriendshipId string `protobuf:"bytes,3,opt,name=friendship_id,json=friendshipId,proto3" json:"friendship_id,omitempty"`
}

// AcceptFriendResponse
type AcceptFriendResponse struct {
	Friendship   *FriendshipProto `protobuf:"bytes,1,opt,name=friendship,proto3" json:"friendship,omitempty"`
	ErrorMessage string           `protobuf:"bytes,2,opt,name=error_message,json=errorMessage,proto3" json:"error_message,omitempty"`
}

// ListFriendsRequest
type ListFriendsRequest struct {
	TenantId string `protobuf:"bytes,1,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	UserId   string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
}

// ListFriendsResponse
type ListFriendsResponse struct {
	Friendships  []*FriendshipProto `protobuf:"bytes,1,rep,name=friendships,proto3" json:"friendships,omitempty"`
	TotalCount   int32              `protobuf:"varint,2,opt,name=total_count,json=totalCount,proto3" json:"total_count,omitempty"`
	ErrorMessage string             `protobuf:"bytes,3,opt,name=error_message,json=errorMessage,proto3" json:"error_message,omitempty"`
}

// RemoveFriendRequest
type RemoveFriendRequest struct {
	TenantId string `protobuf:"bytes,1,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	UserId   string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	FriendId string `protobuf:"bytes,3,opt,name=friend_id,json=friendId,proto3" json:"friend_id,omitempty"`
}

// RemoveFriendResponse
type RemoveFriendResponse struct {
	ErrorMessage string `protobuf:"bytes,1,opt,name=error_message,json=errorMessage,proto3" json:"error_message,omitempty"`
}

// AASplitGroupProto
type AASplitGroupProto struct {
	Id        string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	TenantId  string                 `protobuf:"bytes,2,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	Name      string                 `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
	OwnerId   string                 `protobuf:"bytes,4,opt,name=owner_id,json=ownerId,proto3" json:"owner_id,omitempty"`
	CreatedAt *timestamppb.Timestamp `protobuf:"bytes,5,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt *timestamppb.Timestamp `protobuf:"bytes,6,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
}

// CreateAASplitGroupRequest
type CreateAASplitGroupRequest struct {
	TenantId string `protobuf:"bytes,1,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	UserId   string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	Name     string `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
}

// CreateAASplitGroupResponse
type CreateAASplitGroupResponse struct {
	Group        *AASplitGroupProto `protobuf:"bytes,1,opt,name=group,proto3" json:"group,omitempty"`
	ErrorMessage string             `protobuf:"bytes,2,opt,name=error_message,json=errorMessage,proto3" json:"error_message,omitempty"`
}

// GetAASplitGroupRequest
type GetAASplitGroupRequest struct {
	TenantId string `protobuf:"bytes,1,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	GroupId  string `protobuf:"bytes,2,opt,name=group_id,json=groupId,proto3" json:"group_id,omitempty"`
}

// GetAASplitGroupResponse
type GetAASplitGroupResponse struct {
	Group        *AASplitGroupProto `protobuf:"bytes,1,opt,name=group,proto3" json:"group,omitempty"`
	Found        bool               `protobuf:"varint,2,opt,name=found,proto3" json:"found,omitempty"`
	ErrorMessage string             `protobuf:"bytes,3,opt,name=error_message,json=errorMessage,proto3" json:"error_message,omitempty"`
}

// ListAASplitGroupsRequest
type ListAASplitGroupsRequest struct {
	TenantId string `protobuf:"bytes,1,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
}

// ListAASplitGroupsResponse
type ListAASplitGroupsResponse struct {
	Groups       []*AASplitGroupProto `protobuf:"bytes,1,rep,name=groups,proto3" json:"groups,omitempty"`
	TotalCount   int32                `protobuf:"varint,2,opt,name=total_count,json=totalCount,proto3" json:"total_count,omitempty"`
	ErrorMessage string               `protobuf:"bytes,3,opt,name=error_message,json=errorMessage,proto3" json:"error_message,omitempty"`
}

// AddAASplitMemberRequest
type AddAASplitMemberRequest struct {
	TenantId    string `protobuf:"bytes,1,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	RequesterId string `protobuf:"bytes,2,opt,name=requester_id,json=requesterId,proto3" json:"requester_id,omitempty"`
	GroupId     string `protobuf:"bytes,3,opt,name=group_id,json=groupId,proto3" json:"group_id,omitempty"`
	UserId      string `protobuf:"bytes,4,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
}

// AddAASplitMemberResponse
type AddAASplitMemberResponse struct {
	ErrorMessage string `protobuf:"bytes,1,opt,name=error_message,json=errorMessage,proto3" json:"error_message,omitempty"`
}

// AASplitMemberProto
type AASplitMemberProto struct {
	Id        string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	GroupId   string                 `protobuf:"bytes,2,opt,name=group_id,json=groupId,proto3" json:"group_id,omitempty"`
	UserId    string                 `protobuf:"bytes,3,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	JoinedAt  *timestamppb.Timestamp `protobuf:"bytes,4,opt,name=joined_at,json=joinedAt,proto3" json:"joined_at,omitempty"`
}

// ListAASplitMembersRequest
type ListAASplitMembersRequest struct {
	TenantId string `protobuf:"bytes,1,opt,name=tenant_id,json=tenantId,proto3" json:"tenant_id,omitempty"`
	GroupId  string `protobuf:"bytes,2,opt,name=group_id,json=groupId,proto3" json:"group_id,omitempty"`
}

// ListAASplitMembersResponse
type ListAASplitMembersResponse struct {
	Members     []*AASplitMemberProto `protobuf:"bytes,1,rep,name=members,proto3" json:"members,omitempty"`
	TotalCount  int32                 `protobuf:"varint,2,opt,name=total_count,json=totalCount,proto3" json:"total_count,omitempty"`
	ErrorMessage string               `protobuf:"bytes,3,opt,name=error_message,json=errorMessage,proto3" json:"error_message,omitempty"`
}
