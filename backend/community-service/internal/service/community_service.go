package service

import (
	"context"
	"strconv"
	"time"

	"community-service/client"
	"community-service/internal/model"
	"community-service/internal/repository"

	"google.golang.org/protobuf/types/known/emptypb"
)

type CommunityService interface {
	CreateCommunity(ctx context.Context, req *model.CreateCommunityInput) (*model.Community, error)
	ApproveCommunity(ctx context.Context, communityID int64) error
	RejectCommunity(ctx context.Context, communityID int64, reason string) error

	RequestToJoin(ctx context.Context, userID, communityID int64) error
	AcceptJoin(ctx context.Context, userID, communityID int64) error
	RejectJoin(ctx context.Context, userID, communityID int64) error

	PromoteModerator(ctx context.Context, userID, communityID int64) error
	DemoteModerator(ctx context.Context, userID, communityID int64) error

	GetUserCommunities(ctx context.Context, userID int64) ([]*model.Community, error)
	GetAvailableCommunities(ctx context.Context, page, size int32) ([]*model.Community, error)
	GetCommunityDetail(ctx context.Context, communityID int64) (*model.Community, error)
	SearchCommunities(ctx context.Context, query string, categories []string, page, size int32) ([]*model.Community, error)
	GetPendingCommunities(ctx context.Context) ([]*model.Community, error)
	GetCategories(ctx context.Context) ([]*model.Category, error)
	GetCommunityMembers(ctx context.Context, communityID int64) ([]*model.Member, error)

	GetPendingCommunitiesForUser(ctx context.Context, userID int64) ([]*model.Community, error)
	GetJoinRequests(ctx context.Context, communityID int64) ([]*model.JoinRequest, error)
}

func (s *communityService) GetPendingCommunitiesForUser(ctx context.Context, userID int64) ([]*model.Community, error) {
	return s.repo.GetPendingCommunitiesForUser(ctx, userID)
}

// Di struct communityService
type communityService struct {
	repo           repository.CommunityRepository
	categoryClient *client.CategoryClient
	authClient     *client.AuthClient
}

func NewCommunityService(
	repo repository.CommunityRepository,
	catClient *client.CategoryClient,
	authClient *client.AuthClient,
) CommunityService {
	return &communityService{
		repo:           repo,
		categoryClient: catClient,
		authClient:     authClient,
	}
}

func (s *communityService) CreateCommunity(ctx context.Context, req *model.CreateCommunityInput) (*model.Community, error) {
	now := time.Now()
	community := &model.Community{
		Name:        req.Name,
		Description: req.Description,
		IconURL:     req.LogoURL,
		BannerURL:   req.BannerURL,
		Rules:       req.Rules,
		CreatorID:   req.CreatorID,
		IsApproved:  false,
		CreatedAt:   now,
	}

	id, err := s.repo.InsertCommunity(ctx, community)
	if err != nil {
		return nil, err
	}

	if err := s.repo.InsertCommunityCategories(ctx, id, req.Categories); err != nil {
		return nil, err
	}

	// 🚨 INSERT CREATOR SEBAGAI OWNER
	err = s.repo.InsertCommunityMember(ctx, &model.Member{
		UserID:      req.CreatorID,
		CommunityID: id,
		Role:        "owner",
		JoinedAt:    time.Now(),
	})
	if err != nil {
		return nil, err
	}

	community.ID = id
	community.Categories = req.Categories
	return community, nil
}

func (s *communityService) ApproveCommunity(ctx context.Context, communityID int64) error {
	return s.repo.ApproveCommunity(ctx, communityID)
}

func (s *communityService) RejectCommunity(ctx context.Context, communityID int64, reason string) error {
	return s.repo.RejectCommunity(ctx, communityID, reason)
}

func (s *communityService) RequestToJoin(ctx context.Context, userID, communityID int64) error {
	return s.repo.InsertJoinRequest(ctx, userID, communityID)
}

func (s *communityService) GetJoinRequests(ctx context.Context, communityID int64) ([]*model.JoinRequest, error) {
	// 1. Ambil user_id yang request join
	userIDs, err := s.repo.GetJoinRequestUserIDs(ctx, communityID)
	if err != nil {
		return nil, err
	}
	if len(userIDs) == 0 {
		return []*model.JoinRequest{}, nil
	}

	// 2. Batch ambil detail user dari Auth Service
	userDetails, err := s.authClient.BatchGetUserDetails(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	// 3. Gabungkan ke []*model.JoinRequest (isi Name, Username, dsb.)
	var requests []*model.JoinRequest
	for _, u := range userDetails {
		requests = append(requests, &model.JoinRequest{
			UserID:   parseID(u.Id),
			Name:     u.Name,
			Username: u.Username,
			// tambah field lain jika perlu
		})
	}
	return requests, nil
}

func (s *communityService) AcceptJoin(ctx context.Context, userID, communityID int64) error {
	return s.repo.AcceptJoinRequest(ctx, userID, communityID)
}

func (s *communityService) RejectJoin(ctx context.Context, userID, communityID int64) error {
	return s.repo.RejectJoinRequest(ctx, userID, communityID)
}

func (s *communityService) PromoteModerator(ctx context.Context, userID, communityID int64) error {
	return s.repo.PromoteToModerator(ctx, userID, communityID)
}

func (s *communityService) DemoteModerator(ctx context.Context, userID, communityID int64) error {
	return s.repo.DemoteModerator(ctx, userID, communityID)
}

func (s *communityService) GetCommunityMembers(ctx context.Context, communityID int64) ([]*model.Member, error) {
	return s.repo.GetCommunityMembers(ctx, communityID)
}

func (s *communityService) GetUserCommunities(ctx context.Context, userID int64) ([]*model.Community, error) {
	return s.repo.GetUserCommunities(ctx, userID)
}

func (s *communityService) GetAvailableCommunities(ctx context.Context, page, size int32) ([]*model.Community, error) {
	offset := (page - 1) * size
	return s.repo.GetAvailableCommunities(ctx, offset, size)
}

func (s *communityService) GetCommunityDetail(ctx context.Context, communityID int64) (*model.Community, error) {
	community, categories, err := s.repo.GetCommunityDetail(ctx, communityID)
	if err != nil {
		return nil, err
	}
	community.Categories = categories
	return community, nil
}

func (s *communityService) SearchCommunities(ctx context.Context, query string, categories []string, page, size int32) ([]*model.Community, error) {
	offset := (page - 1) * size
	return s.repo.SearchCommunities(ctx, query, categories, offset, size)
}

func (s *communityService) GetPendingCommunities(ctx context.Context) ([]*model.Community, error) {
	return s.repo.GetPendingCommunities(ctx)
}

func (s *communityService) GetCategories(ctx context.Context) ([]*model.Category, error) {
	res, err := s.categoryClient.Client.ListCommunityCategories(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, err
	}

	var categories []*model.Category
	for _, c := range res.Categories {
		categories = append(categories, &model.Category{
			ID:   parseID(c.Id),
			Name: c.Name,
		})
	}
	return categories, nil
}

func parseID(idStr string) int64 {
	id, _ := strconv.ParseInt(idStr, 10, 64)
	return id
}
