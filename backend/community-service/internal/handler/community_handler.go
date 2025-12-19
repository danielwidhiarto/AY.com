package handler

import (
	"context"
	"time"

	pb "community-service/genproto/community"
	"community-service/internal/model"
	"community-service/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type CommunityHandler struct {
	pb.UnimplementedCommunityServiceServer
	Service service.CommunityService
}

// === COMMUNITY ===

func (h *CommunityHandler) CreateCommunity(ctx context.Context, req *pb.CreateCommunityRequest) (*pb.CommunityResponse, error) {
	input := &model.CreateCommunityInput{
		Name:        req.Name,
		Description: req.Description,
		LogoURL:     req.LogoUrl,
		BannerURL:   req.BannerUrl,
		Rules:       req.Rules,
		Categories:  req.Categories,
		CreatorID:   req.CreatorId,
	}

	community, err := h.Service.CreateCommunity(ctx, input)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create failed: %v", err)
	}
	return &pb.CommunityResponse{Community: toProtoCommunity(community)}, nil
}

func (h *CommunityHandler) GetCommunityDetail(ctx context.Context, req *pb.CommunityId) (*pb.CommunityResponse, error) {
	community, err := h.Service.GetCommunityDetail(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get detail failed: %v", err)
	}
	return &pb.CommunityResponse{Community: toProtoCommunity(community)}, nil
}

func (h *CommunityHandler) ApproveCommunity(ctx context.Context, req *pb.ApproveCommunityRequest) (*emptypb.Empty, error) {
	err := h.Service.ApproveCommunity(ctx, req.CommunityId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "approve failed: %v", err)
	}
	return &emptypb.Empty{}, nil
}

func (h *CommunityHandler) RejectCommunity(ctx context.Context, req *pb.RejectCommunityRequest) (*emptypb.Empty, error) {
	err := h.Service.RejectCommunity(ctx, req.CommunityId, req.Reason)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "reject failed: %v", err)
	}
	return &emptypb.Empty{}, nil
}

func (h *CommunityHandler) GetUserCommunities(ctx context.Context, req *pb.UserId) (*pb.CommunitiesResponse, error) {
	communities, err := h.Service.GetUserCommunities(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get user communities failed: %v", err)
	}
	return &pb.CommunitiesResponse{Communities: toProtoCommunities(communities)}, nil
}

func (h *CommunityHandler) GetAvailableCommunities(ctx context.Context, req *pb.PaginationRequest) (*pb.CommunitiesResponse, error) {
	communities, err := h.Service.GetAvailableCommunities(ctx, req.Page, req.PageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get all communities failed: %v", err)
	}
	return &pb.CommunitiesResponse{Communities: toProtoCommunities(communities)}, nil
}

func (h *CommunityHandler) SearchCommunities(ctx context.Context, req *pb.SearchRequest) (*pb.CommunitiesResponse, error) {
	communities, err := h.Service.SearchCommunities(ctx, req.Query, req.Categories, req.Page, req.PageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "search failed: %v", err)
	}
	return &pb.CommunitiesResponse{Communities: toProtoCommunities(communities)}, nil
}

func (h *CommunityHandler) GetPendingCommunities(ctx context.Context, _ *emptypb.Empty) (*pb.CommunitiesResponse, error) {
	communities, err := h.Service.GetPendingCommunities(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get pending failed: %v", err)
	}
	return &pb.CommunitiesResponse{Communities: toProtoCommunities(communities)}, nil
}

// === JOIN ===

func (h *CommunityHandler) RequestToJoinCommunity(ctx context.Context, req *pb.JoinCommunityRequest) (*emptypb.Empty, error) {
	err := h.Service.RequestToJoin(ctx, req.UserId, req.CommunityId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "join request failed: %v", err)
	}
	return &emptypb.Empty{}, nil
}

func (h *CommunityHandler) GetJoinRequests(ctx context.Context, req *pb.CommunityId) (*pb.JoinRequestsResponse, error) {
	requests, err := h.Service.GetJoinRequests(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get join requests failed: %v", err)
	}
	return &pb.JoinRequestsResponse{Requests: toProtoJoinRequests(requests)}, nil
}

func (h *CommunityHandler) AcceptJoinRequest(ctx context.Context, req *pb.JoinDecisionRequest) (*emptypb.Empty, error) {
	err := h.Service.AcceptJoin(ctx, req.UserId, req.CommunityId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "accept join failed: %v", err)
	}
	return &emptypb.Empty{}, nil
}

func (h *CommunityHandler) RejectJoinRequest(ctx context.Context, req *pb.JoinDecisionRequest) (*emptypb.Empty, error) {
	err := h.Service.RejectJoin(ctx, req.UserId, req.CommunityId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "reject join failed: %v", err)
	}
	return &emptypb.Empty{}, nil
}

// === MEMBERS ===

func (h *CommunityHandler) PromoteToModerator(ctx context.Context, req *pb.UserCommunityId) (*emptypb.Empty, error) {
	err := h.Service.PromoteModerator(ctx, req.UserId, req.CommunityId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "promote failed: %v", err)
	}
	return &emptypb.Empty{}, nil
}

func (h *CommunityHandler) DemoteModerator(ctx context.Context, req *pb.UserCommunityId) (*emptypb.Empty, error) {
	err := h.Service.DemoteModerator(ctx, req.UserId, req.CommunityId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "demote failed: %v", err)
	}
	return &emptypb.Empty{}, nil
}

func (h *CommunityHandler) GetCommunityMembers(ctx context.Context, req *pb.CommunityId) (*pb.CommunityMembersResponse, error) {
	members, err := h.Service.GetCommunityMembers(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get members failed: %v", err)
	}
	return &pb.CommunityMembersResponse{
		Members: toProtoMembers(members),
	}, nil
}

func (h *CommunityHandler) GetPendingCommunitiesForUser(ctx context.Context, req *pb.UserId) (*pb.CommunitiesResponse, error) {
	communities, err := h.Service.GetPendingCommunitiesForUser(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get pending communities for user failed: %v", err)
	}
	return &pb.CommunitiesResponse{Communities: toProtoCommunities(communities)}, nil
}

// === CATEGORIES (from category-service via gRPC) ===

func (h *CommunityHandler) GetCategories(ctx context.Context, _ *emptypb.Empty) (*pb.CategoriesResponse, error) {
	categories, err := h.Service.GetCategories(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get categories failed: %v", err)
	}
	return &pb.CategoriesResponse{Categories: toProtoCategories(categories)}, nil
}

// === CONVERTERS ===

func toProtoCommunity(c *model.Community) *pb.Community {
	return &pb.Community{
		Id:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		LogoUrl:     c.IconURL,
		BannerUrl:   c.BannerURL,
		Rules:       c.Rules,
		CreatorId:   c.CreatorID,
		Categories:  c.Categories,
		IsApproved:  c.IsApproved,
		CreatedAt:   c.CreatedAt.Format(time.RFC3339),
	}
}

func toProtoCommunities(list []*model.Community) []*pb.Community {
	result := make([]*pb.Community, 0, len(list))
	for _, c := range list {
		result = append(result, toProtoCommunity(c))
	}
	return result
}

func toProtoJoinRequests(list []*model.JoinRequest) []*pb.JoinRequest {
	var result []*pb.JoinRequest
	for _, r := range list {
		result = append(result, &pb.JoinRequest{
			UserId:   r.UserID,
			Name:     r.Name,
			Username: r.Username,
		})
	}
	return result
}

func toProtoMembers(list []*model.Member) []*pb.Member {
	var result []*pb.Member
	for _, m := range list {
		result = append(result, &pb.Member{
			UserId:   m.UserID,
			Role:     m.Role,
			JoinedAt: m.JoinedAt.Format(time.RFC3339),
			// Name, Username, ProfilePicture kosong/null (frontend nanti fetch ke auth-service)
		})
	}
	return result
}

func toProtoCategory(c *model.Category) *pb.Category {
	return &pb.Category{
		Id:   c.ID,
		Name: c.Name,
	}
}

func toProtoCategories(list []*model.Category) []*pb.Category {
	var result []*pb.Category
	for _, c := range list {
		result = append(result, toProtoCategory(c))
	}
	return result
}
