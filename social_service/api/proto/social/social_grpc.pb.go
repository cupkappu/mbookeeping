package social

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SocialServiceClient is the client API for SocialService service
type SocialServiceClient interface {
	AddFriend(ctx context.Context, in *AddFriendRequest, opts ...grpc.CallOption) (*AddFriendResponse, error)
	AcceptFriend(ctx context.Context, in *AcceptFriendRequest, opts ...grpc.CallOption) (*AcceptFriendResponse, error)
	ListFriends(ctx context.Context, in *ListFriendsRequest, opts ...grpc.CallOption) (*ListFriendsResponse, error)
	RemoveFriend(ctx context.Context, in *RemoveFriendRequest, opts ...grpc.CallOption) (*RemoveFriendResponse, error)
	CreateAASplitGroup(ctx context.Context, in *CreateAASplitGroupRequest, opts ...grpc.CallOption) (*CreateAASplitGroupResponse, error)
	GetAASplitGroup(ctx context.Context, in *GetAASplitGroupRequest, opts ...grpc.CallOption) (*GetAASplitGroupResponse, error)
	ListAASplitGroups(ctx context.Context, in *ListAASplitGroupsRequest, opts ...grpc.CallOption) (*ListAASplitGroupsResponse, error)
	AddAASplitMember(ctx context.Context, in *AddAASplitMemberRequest, opts ...grpc.CallOption) (*AddAASplitMemberResponse, error)
	ListAASplitMembers(ctx context.Context, in *ListAASplitMembersRequest, opts ...grpc.CallOption) (*ListAASplitMembersResponse, error)
}

type socialServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewSocialServiceClient(cc grpc.ClientConnInterface) SocialServiceClient {
	return &socialServiceClient{cc}
}

func (c *socialServiceClient) AddFriend(ctx context.Context, in *AddFriendRequest, opts ...grpc.CallOption) (*AddFriendResponse, error) {
	out := new(AddFriendResponse)
	err := c.cc.Invoke(ctx, "/social.SocialService/AddFriend", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *socialServiceClient) AcceptFriend(ctx context.Context, in *AcceptFriendRequest, opts ...grpc.CallOption) (*AcceptFriendResponse, error) {
	out := new(AcceptFriendResponse)
	err := c.cc.Invoke(ctx, "/social.SocialService/AcceptFriend", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *socialServiceClient) ListFriends(ctx context.Context, in *ListFriendsRequest, opts ...grpc.CallOption) (*ListFriendsResponse, error) {
	out := new(ListFriendsResponse)
	err := c.cc.Invoke(ctx, "/social.SocialService/ListFriends", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *socialServiceClient) RemoveFriend(ctx context.Context, in *RemoveFriendRequest, opts ...grpc.CallOption) (*RemoveFriendResponse, error) {
	out := new(RemoveFriendResponse)
	err := c.cc.Invoke(ctx, "/social.SocialService/RemoveFriend", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *socialServiceClient) CreateAASplitGroup(ctx context.Context, in *CreateAASplitGroupRequest, opts ...grpc.CallOption) (*CreateAASplitGroupResponse, error) {
	out := new(CreateAASplitGroupResponse)
	err := c.cc.Invoke(ctx, "/social.SocialService/CreateAASplitGroup", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *socialServiceClient) GetAASplitGroup(ctx context.Context, in *GetAASplitGroupRequest, opts ...grpc.CallOption) (*GetAASplitGroupResponse, error) {
	out := new(GetAASplitGroupResponse)
	err := c.cc.Invoke(ctx, "/social.SocialService/GetAASplitGroup", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *socialServiceClient) ListAASplitGroups(ctx context.Context, in *ListAASplitGroupsRequest, opts ...grpc.CallOption) (*ListAASplitGroupsResponse, error) {
	out := new(ListAASplitGroupsResponse)
	err := c.cc.Invoke(ctx, "/social.SocialService/ListAASplitGroups", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *socialServiceClient) AddAASplitMember(ctx context.Context, in *AddAASplitMemberRequest, opts ...grpc.CallOption) (*AddAASplitMemberResponse, error) {
	out := new(AddAASplitMemberResponse)
	err := c.cc.Invoke(ctx, "/social.SocialService/AddAASplitMember", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *socialServiceClient) ListAASplitMembers(ctx context.Context, in *ListAASplitMembersRequest, opts ...grpc.CallOption) (*ListAASplitMembersResponse, error) {
	out := new(ListAASplitMembersResponse)
	err := c.cc.Invoke(ctx, "/social.SocialService/ListAASplitMembers", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// SocialServiceServer is the server API for SocialService service
type SocialServiceServer interface {
	AddFriend(context.Context, *AddFriendRequest) (*AddFriendResponse, error)
	AcceptFriend(context.Context, *AcceptFriendRequest) (*AcceptFriendResponse, error)
	ListFriends(context.Context, *ListFriendsRequest) (*ListFriendsResponse, error)
	RemoveFriend(context.Context, *RemoveFriendRequest) (*RemoveFriendResponse, error)
	CreateAASplitGroup(context.Context, *CreateAASplitGroupRequest) (*CreateAASplitGroupResponse, error)
	GetAASplitGroup(context.Context, *GetAASplitGroupRequest) (*GetAASplitGroupResponse, error)
	ListAASplitGroups(context.Context, *ListAASplitGroupsRequest) (*ListAASplitGroupsResponse, error)
	AddAASplitMember(context.Context, *AddAASplitMemberRequest) (*AddAASplitMemberResponse, error)
	ListAASplitMembers(context.Context, *ListAASplitMembersRequest) (*ListAASplitMembersResponse, error)
	mustEmbedUnimplementedSocialServiceServer()
}

// UnimplementedSocialServiceServer must be embedded to have forward compatible implementations
type UnimplementedSocialServiceServer struct{}

func (UnimplementedSocialServiceServer) AddFriend(context.Context, *AddFriendRequest) (*AddFriendResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method AddFriend not implemented")
}

func (UnimplementedSocialServiceServer) AcceptFriend(context.Context, *AcceptFriendRequest) (*AcceptFriendResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method AcceptFriend not implemented")
}

func (UnimplementedSocialServiceServer) ListFriends(context.Context, *ListFriendsRequest) (*ListFriendsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListFriends not implemented")
}

func (UnimplementedSocialServiceServer) RemoveFriend(context.Context, *RemoveFriendRequest) (*RemoveFriendResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method RemoveFriend not implemented")
}

func (UnimplementedSocialServiceServer) CreateAASplitGroup(context.Context, *CreateAASplitGroupRequest) (*CreateAASplitGroupResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CreateAASplitGroup not implemented")
}

func (UnimplementedSocialServiceServer) GetAASplitGroup(context.Context, *GetAASplitGroupRequest) (*GetAASplitGroupResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetAASplitGroup not implemented")
}

func (UnimplementedSocialServiceServer) ListAASplitGroups(context.Context, *ListAASplitGroupsRequest) (*ListAASplitGroupsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListAASplitGroups not implemented")
}

func (UnimplementedSocialServiceServer) AddAASplitMember(context.Context, *AddAASplitMemberRequest) (*AddAASplitMemberResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method AddAASplitMember not implemented")
}

func (UnimplementedSocialServiceServer) ListAASplitMembers(context.Context, *ListAASplitMembersRequest) (*ListAASplitMembersResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListAASplitMembers not implemented")
}

func (UnimplementedSocialServiceServer) mustEmbedUnimplementedSocialServiceServer() {}

// UnsafeSocialServiceServer may be embedded to opt out of forward compatibility for this service
type UnsafeSocialServiceServer interface {
	mustEmbedUnimplementedSocialServiceServer()
}

func RegisterSocialServiceServer(s grpc.ServiceRegistrar, srv SocialServiceServer) {
	s.RegisterService(&SocialService_ServiceDesc, srv)
}

func _SocialService_AddFriend_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AddFriendRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SocialServiceServer).AddFriend(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/social.SocialService/AddFriend",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SocialServiceServer).AddFriend(ctx, req.(*AddFriendRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SocialService_AcceptFriend_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AcceptFriendRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SocialServiceServer).AcceptFriend(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/social.SocialService/AcceptFriend",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SocialServiceServer).AcceptFriend(ctx, req.(*AcceptFriendRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SocialService_ListFriends_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListFriendsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SocialServiceServer).ListFriends(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/social.SocialService/ListFriends",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SocialServiceServer).ListFriends(ctx, req.(*ListFriendsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SocialService_RemoveFriend_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RemoveFriendRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SocialServiceServer).RemoveFriend(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/social.SocialService/RemoveFriend",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SocialServiceServer).RemoveFriend(ctx, req.(*RemoveFriendRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SocialService_CreateAASplitGroup_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreateAASplitGroupRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SocialServiceServer).CreateAASplitGroup(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/social.SocialService/CreateAASplitGroup",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SocialServiceServer).CreateAASplitGroup(ctx, req.(*CreateAASplitGroupRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SocialService_GetAASplitGroup_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetAASplitGroupRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SocialServiceServer).GetAASplitGroup(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/social.SocialService/GetAASplitGroup",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SocialServiceServer).GetAASplitGroup(ctx, req.(*GetAASplitGroupRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SocialService_ListAASplitGroups_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListAASplitGroupsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SocialServiceServer).ListAASplitGroups(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/social.SocialService/ListAASplitGroups",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SocialServiceServer).ListAASplitGroups(ctx, req.(*ListAASplitGroupsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SocialService_AddAASplitMember_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AddAASplitMemberRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SocialServiceServer).AddAASplitMember(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/social.SocialService/AddAASplitMember",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SocialServiceServer).AddAASplitMember(ctx, req.(*AddAASplitMemberRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SocialService_ListAASplitMembers_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListAASplitMembersRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SocialServiceServer).ListAASplitMembers(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/social.SocialService/ListAASplitMembers",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SocialServiceServer).ListAASplitMembers(ctx, req.(*ListAASplitMembersRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// SocialService_ServiceDesc is the grpc.ServiceDesc for SocialService service
var SocialService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "social.SocialService",
	HandlerType: (*SocialServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "AddFriend", Handler: _SocialService_AddFriend_Handler},
		{MethodName: "AcceptFriend", Handler: _SocialService_AcceptFriend_Handler},
		{MethodName: "ListFriends", Handler: _SocialService_ListFriends_Handler},
		{MethodName: "RemoveFriend", Handler: _SocialService_RemoveFriend_Handler},
		{MethodName: "CreateAASplitGroup", Handler: _SocialService_CreateAASplitGroup_Handler},
		{MethodName: "GetAASplitGroup", Handler: _SocialService_GetAASplitGroup_Handler},
		{MethodName: "ListAASplitGroups", Handler: _SocialService_ListAASplitGroups_Handler},
		{MethodName: "AddAASplitMember", Handler: _SocialService_AddAASplitMember_Handler},
		{MethodName: "ListAASplitMembers", Handler: _SocialService_ListAASplitMembers_Handler},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "api/proto/social.proto",
}
