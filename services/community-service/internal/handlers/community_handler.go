package handlers

import (
	"context"
	"strings"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/community"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/dtos"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type CommunityGRPCHandler struct {
	pb.UnimplementedCommunityServiceServer
	communityService services.CommunityService
	logger           *zap.Logger
}

func NewCommunityGRPCHandler(
	communityService services.CommunityService,
) *CommunityGRPCHandler {
	return &CommunityGRPCHandler{
		communityService: communityService,
		logger:           logging.GetLogger(),
	}
}

func (h *CommunityGRPCHandler) GetJoinedCommunities(ctx context.Context, req *pb.GetJoinedCommunitiesRequest) (*pb.GetJoinedCommunitiesResponse, error) {
	h.logger.Info("GetJoinedCommunities RPC called", zap.String("userID", req.GetUserId()), zap.Int32("limit", req.GetLimit()), zap.Int32("offset", req.GetOffset()))

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		h.logger.Error("Invalid user ID format", zap.Error(err), zap.String("userID", req.GetUserId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid user ID format: %v", err)
	}

	limit := int(req.GetLimit())
	offset := int(req.GetOffset())

	if limit <= 0 {
		limit = 25
	}

	communityPreviews, total, err := h.communityService.GetJoinedCommunitiesByUserID(userID, limit, offset)
	if err != nil {
		h.logger.Error("Failed to get joined communities from service", zap.Error(err), zap.String("userID", req.GetUserId()))
		return nil, status.Errorf(codes.Internal, "Failed to get joined communities: %v", err)
	}

	communityProtos := make([]*pb.Community, len(communityPreviews))
	for i, cp := range communityPreviews {
		categoryProtos := make([]*pb.CategoryProto, len(cp.Categories))
		for j, cat := range cp.Categories {
			categoryProtos[j] = &pb.CategoryProto{
				Id:   cat.ID.String(),
				Name: cat.CategoryName,
			}
		}
		communityProtos[i] = &pb.Community{
			Id:          cp.ID.String(),
			Name:        cp.Name,
			Description: cp.Description,
			LogoUrl:     cp.LogoURL,
			Categories:  categoryProtos,
		}
	}

	h.logger.Info("Successfully retrieved joined communities with previews", zap.Int("count", len(communityProtos)), zap.Int64("total", total))
	return &pb.GetJoinedCommunitiesResponse{
		Communities: communityProtos,
		Total:       total,
	}, nil
}

// GetAllCommunities retrieves a paginated list of all available communities.
// It calls the CommunityService's GetAllCommunityPreviews method to fetch the data.
// Pagination parameters (limit and offset) are taken from the request.
// It returns a GetAllCommunitiesResponse containing the list of communities (with categories) and the total count, or an error.
func (h *CommunityGRPCHandler) GetAllCommunities(ctx context.Context, req *pb.GetAllCommunitiesRequest) (*pb.GetAllCommunitiesResponse, error) {
	h.logger.Info("GetAllCommunities RPC called", zap.Int32("limit", req.GetLimit()), zap.Int32("offset", req.GetOffset()))

	limit := int(req.GetLimit())
	offset := int(req.GetOffset())

	if limit <= 0 {
		limit = 25 // Default limit
	}

	communityPreviews, total, err := h.communityService.GetAllCommunityPreviews(limit, offset)
	if err != nil {
		h.logger.Error("Failed to get all community previews from service", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to get all communities: %v", err)
	}

	communityProtos := make([]*pb.Community, len(communityPreviews))
	for i, cp := range communityPreviews {
		categoryProtos := make([]*pb.CategoryProto, len(cp.Categories))
		for j, cat := range cp.Categories {
			categoryProtos[j] = &pb.CategoryProto{
				Id:   cat.ID.String(),
				Name: cat.CategoryName,
			}
		}
		communityProtos[i] = &pb.Community{
			Id:          cp.ID.String(),
			Name:        cp.Name,
			Description: cp.Description,
			LogoUrl:     cp.LogoURL,
			// BannerUrl, Rules, CreatedAt, UpdatedAt are not in CommunityPreviewDTO.
			// If these are needed, they must be added to CommunityPreviewDTO and populated in the service.
			Categories: categoryProtos,
		}
	}

	h.logger.Info("Successfully retrieved all community previews", zap.Int("count", len(communityProtos)), zap.Int64("total", total))
	return &pb.GetAllCommunitiesResponse{
		Communities: communityProtos,
		Total:       total,
	}, nil
}

func (h *CommunityGRPCHandler) GetPendingJoinRequestCommunities(ctx context.Context, req *pb.GetPendingJoinRequestCommunitiesRequest) (*pb.GetPendingJoinRequestCommunitiesResponse, error) {
	h.logger.Info("GetPendingJoinRequestCommunities RPC called", zap.String("userID", req.GetUserId()), zap.Int32("limit", req.GetLimit()), zap.Int32("offset", req.GetOffset()))

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		h.logger.Error("Invalid user ID format", zap.Error(err), zap.String("userID", req.GetUserId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid user ID format: %v", err)
	}

	limit := int(req.GetLimit())
	offset := int(req.GetOffset())

	if limit <= 0 {
		limit = 25 // Default limit
	}

	// Ensure the repository query uses case-insensitive status comparison
	communityPreviews, total, err := h.communityService.GetPendingJoinRequestCommunitiesByUserID(userID, limit, offset)
	if err != nil {
		h.logger.Error("Failed to get pending join request communities from service", zap.Error(err), zap.String("userID", req.GetUserId()))
		return nil, status.Errorf(codes.Internal, "Failed to get pending join request communities: %v", err)
	}

	communityProtos := make([]*pb.Community, len(communityPreviews))
	for i, cp := range communityPreviews {
		categoryProtos := make([]*pb.CategoryProto, len(cp.Categories))
		for j, cat := range cp.Categories {
			categoryProtos[j] = &pb.CategoryProto{
				Id:   cat.ID.String(),
				Name: cat.CategoryName,
			}
		}
		communityProtos[i] = &pb.Community{
			Id:          cp.ID.String(),
			Name:        cp.Name,
			Description: cp.Description,
			LogoUrl:     cp.LogoURL,
			Categories:  categoryProtos,
		}
	}

	h.logger.Info("Successfully retrieved pending join request communities with previews", zap.Int("count", len(communityProtos)), zap.Int64("total", total))
	return &pb.GetPendingJoinRequestCommunitiesResponse{
		Communities: communityProtos,
		Total:       total,
	}, nil
}

func (h *CommunityGRPCHandler) GetAllCommunityCategories(ctx context.Context, req *pb.GetAllCommunityCategoriesRequest) (*pb.GetAllCommunityCategoriesResponse, error) {
	h.logger.Info("GetAllCommunityCategories RPC called")

	categories, err := h.communityService.GetAllCommunityCategories()
	if err != nil {
		h.logger.Error("Failed to get all community categories from service", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to get all community categories: %v", err)
	}

	categoryProtos := make([]*pb.CategoryProto, len(categories))
	for i, category := range categories {
		categoryProtos[i] = &pb.CategoryProto{
			Id:   category.ID.String(),
			Name: category.CategoryName,
		}
	}

	h.logger.Info("Successfully retrieved all community categories", zap.Int("count", len(categoryProtos)))
	return &pb.GetAllCommunityCategoriesResponse{
		Categories: categoryProtos,
	}, nil
}

func (h *CommunityGRPCHandler) CreateJoinRequest(ctx context.Context, req *pb.CreateJoinRequestRequest) (*pb.CreateJoinRequestResponse, error) {
	h.logger.Info("CreateJoinRequest RPC called", zap.String("userID", req.GetUserId()), zap.String("communityID", req.GetCommunityId()))

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		h.logger.Error("Invalid user ID format", zap.Error(err), zap.String("userID", req.GetUserId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid user ID format: %v", err)
	}

	communityID, err := uuid.Parse(req.GetCommunityId())
	if err != nil {
		h.logger.Error("Invalid community ID format", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid community ID format: %v", err)
	}

	requestID, err := h.communityService.CreateJoinRequest(userID, communityID)
	if err != nil {
		h.logger.Error("Failed to create join request", zap.Error(err), zap.String("userID", req.GetUserId()), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.Internal, "Failed to create join request: %v", err)
	}

	h.logger.Info("Successfully created join request", zap.String("requestID", requestID.String()))
	return &pb.CreateJoinRequestResponse{
		RequestId: requestID.String(),
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityDetails(ctx context.Context, req *pb.GetCommunityDetailsRequest) (*pb.GetCommunityDetailsResponse, error) {
	h.logger.Info("GetCommunityDetails RPC called", zap.String("communityID", req.GetCommunityId()))

	communityID, err := uuid.Parse(req.GetCommunityId())
	if err != nil {
		h.logger.Error("Invalid community ID format", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid community ID format: %v", err)
	}

	detailsDTO, err := h.communityService.GetCommunityDetails(communityID)
	if err != nil {
		h.logger.Error("Failed to get community details from service", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.Internal, "Failed to get community details: %v", err)
	}

	if detailsDTO == nil {
		h.logger.Warn("Community not found", zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.NotFound, "Community not found")
	}

	categoryProtos := make([]*pb.CategoryProto, len(detailsDTO.Categories))
	for i, category := range detailsDTO.Categories {
		categoryProtos[i] = &pb.CategoryProto{
			Id:   category.ID.String(),
			Name: category.CategoryName,
		}
	}

	response := &pb.GetCommunityDetailsResponse{
		Community: &pb.Community{
			Id:          detailsDTO.ID.String(),
			Name:        detailsDTO.Name,
			Description: detailsDTO.Description,
			LogoUrl:     detailsDTO.LogoURL,
			BannerUrl:   detailsDTO.BannerURL,
			Rules:       detailsDTO.Rules,
			CreatedAt:   timestamppb.New(detailsDTO.CreatedAt),
			UpdatedAt:   timestamppb.New(detailsDTO.UpdatedAt),
			Categories:  categoryProtos,
		},
		MemberCount: detailsDTO.MemberCount,
	}

	h.logger.Info("Successfully retrieved community details", zap.String("communityID", req.GetCommunityId()))
	return response, nil
}

// mapCommunityToProto converts a models.Community to a pb.Community.
// This helper can be expanded or moved if used in multiple places.
// This function might need to be updated or replaced if GetJoinedCommunities now directly uses CommunityPreviewDTO for its primary mapping logic.
func mapCommunityToProto(c *models.Community) *pb.Community { // Consider if this function is still needed in its current form
	if c == nil {
		return nil
	}
	return &pb.Community{
		Id:          c.ID.String(),
		Name:        c.Name,
		Description: c.Description,
		LogoUrl:     c.LogoURL,
		BannerUrl:   c.BannerURL,
		Rules:       c.Rules,
		CreatedAt:   timestamppb.New(c.CreatedAt),
		UpdatedAt:   timestamppb.New(c.UpdatedAt),
	}
}

func (h *CommunityGRPCHandler) GetTopMembers(ctx context.Context, req *pb.GetTopMembersRequest) (*pb.GetTopMembersResponse, error) {
	h.logger.Info("GetTopMembers RPC called", zap.String("communityID", req.GetCommunityId()))

	communityID, err := uuid.Parse(req.GetCommunityId())
	if err != nil {
		h.logger.Error("Invalid community ID format", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid community ID format: %v", err)
	}

	topMembers, err := h.communityService.GetTopMembersByCommunityID(ctx, communityID)
	if err != nil {
		h.logger.Error("Failed to get top members from service", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.Internal, "Failed to get top members: %v", err)
	}

	memberProtos := make([]*pb.MemberSummary, len(topMembers))
	for i, member := range topMembers {
		memberProtos[i] = &pb.MemberSummary{
			Id:              member.ID,
			Name:            member.Name,
			Username:        member.Username,
			Email:           member.Email,
			ProfileImageUrl: member.ProfileImageURL,
			IsVerified:      member.IsVerified,
			Role:            member.Role,
			FollowCount:     int32(member.FollowCount),
		}
	}

	h.logger.Info("Successfully retrieved top members", zap.Int("count", len(memberProtos)), zap.String("communityID", req.GetCommunityId()))
	return &pb.GetTopMembersResponse{
		TopMembers: memberProtos,
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityMembers(ctx context.Context, req *pb.GetCommunityMembersRequest) (*pb.GetCommunityMembersResponse, error) {
	h.logger.Info("GetCommunityMembers RPC called", zap.String("communityID", req.GetCommunityId()), zap.Int32("limit", req.GetLimit()), zap.Int32("offset", req.GetOffset()))

	communityID, err := uuid.Parse(req.GetCommunityId())
	if err != nil {
		h.logger.Error("Invalid community ID format", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid community ID format: %v", err)
	}

	limit := int(req.GetLimit())
	offset := int(req.GetOffset())

	members, total, err := h.communityService.GetCommunityMembers(ctx, communityID, limit, offset)
	if err != nil {
		h.logger.Error("Failed to get community members from service", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.Internal, "Failed to get community members: %v", err)
	}

	memberProtos := make([]*pb.MemberSummary, len(members))
	for i, member := range members {
		memberProtos[i] = &pb.MemberSummary{
			Id:              member.ID,
			Name:            member.Name,
			Username:        member.Username,
			Email:           member.Email,
			ProfileImageUrl: member.ProfileImageURL,
			IsVerified:      member.IsVerified,
			Role:            member.Role,
			FollowCount:     int32(member.FollowCount),
		}
	}

	h.logger.Info("Successfully retrieved community members", zap.Int("count", len(memberProtos)), zap.String("communityID", req.GetCommunityId()))
	return &pb.GetCommunityMembersResponse{
		Members: memberProtos,
		Total:   total,
	}, nil
}

func (h *CommunityGRPCHandler) PromoteMember(ctx context.Context, req *pb.PromoteMemberRequest) (*pb.PromoteMemberResponse, error) {
	h.logger.Info("PromoteMember RPC called", zap.String("communityID", req.GetCommunityId()), zap.String("userID", req.GetUserId()))

	communityID, err := uuid.Parse(req.GetCommunityId())
	if err != nil {
		h.logger.Error("Invalid community ID format", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid community ID format: %v", err)
	}

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		h.logger.Error("Invalid user ID format", zap.Error(err), zap.String("userID", req.GetUserId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid user ID format: %v", err)
	}

	err = h.communityService.PromoteMember(ctx, communityID, userID)
	if err != nil {
		h.logger.Error("Failed to promote member", zap.Error(err), zap.String("communityID", req.GetCommunityId()), zap.String("userID", req.GetUserId()))
		return nil, status.Errorf(codes.Internal, "Failed to promote member: %v", err)
	}

	h.logger.Info("Successfully promoted member", zap.String("communityID", req.GetCommunityId()), zap.String("userID", req.GetUserId()))
	return &pb.PromoteMemberResponse{Status: "success"}, nil
}

func (h *CommunityGRPCHandler) DemoteModerator(ctx context.Context, req *pb.DemoteModeratorRequest) (*pb.DemoteModeratorResponse, error) {
	h.logger.Info("DemoteModerator RPC called", zap.String("communityID", req.GetCommunityId()), zap.String("userID", req.GetUserId()))

	communityID, err := uuid.Parse(req.GetCommunityId())
	if err != nil {
		h.logger.Error("Invalid community ID format", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid community ID format: %v", err)
	}

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		h.logger.Error("Invalid user ID format", zap.Error(err), zap.String("userID", req.GetUserId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid user ID format: %v", err)
	}

	err = h.communityService.DemoteModerator(ctx, communityID, userID)
	if err != nil {
		h.logger.Error("Failed to demote moderator", zap.Error(err), zap.String("communityID", req.GetCommunityId()), zap.String("userID", req.GetUserId()))
		return nil, status.Errorf(codes.Internal, "Failed to demote moderator: %v", err)
	}

	h.logger.Info("Successfully demoted moderator", zap.String("communityID", req.GetCommunityId()), zap.String("userID", req.GetUserId()))
	return &pb.DemoteModeratorResponse{Status: "success"}, nil
}

func (h *CommunityGRPCHandler) GetCommunityAbout(ctx context.Context, req *pb.GetCommunityAboutRequest) (*pb.GetCommunityAboutResponse, error) {
	h.logger.Info("GetCommunityAbout RPC called", zap.String("communityID", req.GetCommunityId()))

	communityID, err := uuid.Parse(req.GetCommunityId())
	if err != nil {
		h.logger.Error("Invalid community ID format", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid community ID format: %v", err)
	}

	aboutDTO, err := h.communityService.GetCommunityAbout(communityID)
	if err != nil {
		h.logger.Error("Failed to get community about details from service", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.Internal, "Failed to get community about details: %v", err)
	}

	if aboutDTO == nil {
		h.logger.Warn("Community not found", zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.NotFound, "Community not found")
	}

	moderatorProtos := make([]*pb.MemberSummary, len(aboutDTO.Moderators))
	for i, moderator := range aboutDTO.Moderators {
		moderatorProtos[i] = &pb.MemberSummary{
			Id:              moderator.ID,
			Name:            moderator.Name,
			Username:        moderator.Username,
			Email:           moderator.Email,
			ProfileImageUrl: moderator.ProfileImageURL,
			IsVerified:      moderator.IsVerified,
			Role:            moderator.Role,
		}
	}

	response := &pb.GetCommunityAboutResponse{
		CreatorName:  aboutDTO.CreatorName,
		CreationDate: timestamppb.New(aboutDTO.CreationDate),
		Rules:        aboutDTO.Rules,
		Moderators:   moderatorProtos,
	}

	h.logger.Info("Successfully retrieved community about details", zap.String("communityID", req.GetCommunityId()))
	return response, nil
}

func (h *CommunityGRPCHandler) UpdateJoinRequestStatus(ctx context.Context, req *pb.UpdateJoinRequestStatusRequest) (*pb.UpdateJoinRequestStatusResponse, error) {
	h.logger.Info("UpdateJoinRequestStatus RPC called", zap.String("requestID", req.GetRequestId()), zap.String("status", req.GetStatus()))

	requestID, err := uuid.Parse(req.GetRequestId())
	if err != nil {
		h.logger.Error("Invalid request ID format", zap.Error(err), zap.String("requestID", req.GetRequestId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request ID format: %v", err)
	}

	err = h.communityService.UpdateJoinRequestStatus(requestID, req.GetStatus())
	if err != nil {
		h.logger.Error("Failed to update join request status", zap.Error(err), zap.String("requestID", req.GetRequestId()), zap.String("status", req.GetStatus()))
		return nil, status.Errorf(codes.Internal, "Failed to update join request status: %v", err)
	}

	h.logger.Info("Successfully updated join request status", zap.String("requestID", req.GetRequestId()), zap.String("status", req.GetStatus()))
	return &pb.UpdateJoinRequestStatusResponse{Status: "success"}, nil
}

func (h *CommunityGRPCHandler) GetJoinRequests(ctx context.Context, req *pb.GetJoinRequestsRequest) (*pb.GetJoinRequestsResponse, error) {
	h.logger.Info("GetJoinRequests RPC called", zap.String("communityID", req.GetCommunityId()))

	communityID, err := uuid.Parse(req.GetCommunityId())
	if err != nil {
		h.logger.Error("Invalid community ID format", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid community ID format: %v", err)
	}

	joinRequests, _, err := h.communityService.GetJoinRequestsByCommunityID(communityID)
	if err != nil {
		h.logger.Error("Failed to get join requests from service", zap.Error(err), zap.String("communityID", req.GetCommunityId()))
		return nil, status.Errorf(codes.Internal, "Failed to get join requests: %v", err)
	}

	joinRequestProtos := make([]*pb.JoinRequest, len(joinRequests))
	for i, jr := range joinRequests {
		joinRequestProtos[i] = &pb.JoinRequest{
			Id: jr.ID,
			Community: &pb.Community{
				Id:          jr.Community.ID.String(),
				Name:        jr.Community.Name,
				Description: jr.Community.Description,
				LogoUrl:     jr.Community.LogoURL,
				BannerUrl:   jr.Community.BannerURL,
				Rules:       jr.Community.Rules,
				CreatedAt:   timestamppb.New(jr.Community.CreatedAt),
				UpdatedAt:   timestamppb.New(jr.Community.UpdatedAt),
			},
			UserSummary: &pb.UserSummary{
				Id:              jr.UserSummary.ID,
				Name:            jr.UserSummary.Name,
				Username:        jr.UserSummary.Username,
				Email:           jr.UserSummary.Email,
				ProfileImageUrl: jr.UserSummary.ProfileImageURL,
				IsVerified:      jr.UserSummary.IsVerified,
			},
		}
	}

	h.logger.Info("Successfully retrieved join requests", zap.Int("count", len(joinRequestProtos)), zap.String("communityID", req.GetCommunityId()))
	return &pb.GetJoinRequestsResponse{
		JoinRequests: joinRequestProtos,
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityCategory(ctx context.Context, req *pb.GetCommunityCategoryRequest) (*pb.GetCommunityCategoryResponse, error) {
	h.logger.Info("GetCommunityCategory RPC called")

	categories, err := h.communityService.GetAllCommunityCategories()
	if err != nil {
		h.logger.Error("Failed to get all community categories from service", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to get all community categories: %v", err)
	}

	categoryProtos := make([]*pb.CategoryProto, len(categories))
	for i, category := range categories {
		categoryProtos[i] = &pb.CategoryProto{
			Id:   category.ID.String(),
			Name: category.CategoryName,
		}
	}

	h.logger.Info("Successfully retrieved all community categories for GetCommunityCategory", zap.Int("count", len(categoryProtos)))
	return &pb.GetCommunityCategoryResponse{
		Categories: categoryProtos,
	}, nil
}

func (h *CommunityGRPCHandler) CreateCommunityProposal(ctx context.Context, req *pb.CreateCommunityProposalRequest) (*pb.CreateCommunityProposalResponse, error) {
	h.logger.Info("CreateCommunityProposal RPC called", zap.Any("request", req))

	categoryIDs := make([]string, len(req.GetCategories()))
	for i, catProto := range req.GetCategories() {
		categoryIDs[i] = catProto.GetId()
	}

	createDTO := &dtos.CreateCommunityProposalDTO{
		Name:        req.GetName(),
		Description: req.GetDescription(),
		LogoURL:     req.GetLogoUrl(),
		BannerURL:   req.GetBannerUrl(),
		Rules:       req.GetRules(),
		CategoryIDs: categoryIDs,
	}

	proposalID, err := h.communityService.CreateCommunityProposal(createDTO)
	if err != nil {
		h.logger.Error("Failed to create community proposal via service", zap.Error(err), zap.Any("dto", createDTO))
		return nil, status.Errorf(codes.Internal, "Failed to create community proposal: %v", err)
	}

	h.logger.Info("Successfully created community proposal", zap.String("proposalID", proposalID.String()))
	return &pb.CreateCommunityProposalResponse{}, nil
}

func (h *CommunityGRPCHandler) GetCommunityProposal(ctx context.Context, req *pb.GetCommunityProposalRequest) (*pb.GetCommunityProposalResponse, error) {
	h.logger.Info("GetCommunityProposal RPC called (fetching all)")

	proposalDTOs, err := h.communityService.GetAllCommunityProposals()
	if err != nil {
		h.logger.Error("Failed to get all community proposals from service", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to get community proposals: %v", err)
	}

	if proposalDTOs == nil {
		proposalDTOs = []*dtos.CommunityProposalDTO{}
	}

	pbProposals := make([]*pb.CommunityProposalProto, len(proposalDTOs))
	for i, proposalDTO := range proposalDTOs {
		categoryProtos := make([]*pb.CategoryProto, len(proposalDTO.Categories))
		for j, catDTO := range proposalDTO.Categories {
			categoryProtos[j] = &pb.CategoryProto{
				Id:   catDTO.ID,
				Name: catDTO.Name,
			}
		}
		pbProposals[i] = &pb.CommunityProposalProto{
			Id:          proposalDTO.ID.String(),
			Name:        proposalDTO.Name,
			Description: proposalDTO.Description,
			LogoUrl:     proposalDTO.LogoURL,
			BannerUrl:   proposalDTO.BannerURL,
			Rules:       proposalDTO.Rules,
			Categories:  categoryProtos,
			Status:      string(proposalDTO.Status),
			CreatedAt:   timestamppb.New(proposalDTO.CreatedAt),
			UpdatedAt:   timestamppb.New(proposalDTO.UpdatedAt),
		}
	}

	h.logger.Info("Successfully retrieved all community proposals", zap.Int("count", len(pbProposals)))
	return &pb.GetCommunityProposalResponse{
		Proposals: pbProposals,
	}, nil
}

// UpdateCommunityProposal handles the gRPC request to update a community proposal's status.
func (h *CommunityGRPCHandler) UpdateCommunityProposal(ctx context.Context, req *pb.UpdateCommunityProposalRequest) (*pb.UpdateCommunityProposalResponse, error) {
	h.logger.Info("UpdateCommunityProposal RPC called", zap.String("proposalID", req.GetId()), zap.Bool("approved", req.GetApproved()))

	proposalID := req.GetId()
	approved := req.GetApproved()

	if _, err := uuid.Parse(proposalID); err != nil {
		h.logger.Error("Invalid proposal ID format in request", zap.Error(err), zap.String("proposalID", proposalID))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid proposal ID format: %v", err)
	}

	// The service method UpdateCommunityProposal now returns (*models.Community, error).
	// The gRPC response `UpdateCommunityProposalResponse` is currently empty.
	// We call the service method and handle its error.
	_, err := h.communityService.UpdateCommunityProposal(proposalID, approved)
	if err != nil {
		h.logger.Error("Service failed to update community proposal", zap.Error(err), zap.String("proposalID", proposalID))
		// Map common service errors to gRPC status codes
		errMsg := err.Error()
		if strings.Contains(errMsg, "proposal not found") {
			return nil, status.Errorf(codes.NotFound, "Community proposal not found: %s", proposalID)
		}
		if strings.Contains(errMsg, "proposal already processed") {
			return nil, status.Errorf(codes.FailedPrecondition, "Community proposal already processed: %s. Error: %v", proposalID, err)
		}
		if strings.Contains(errMsg, "failed to create community") {
			return nil, status.Errorf(codes.Internal, "Failed to create community from proposal: %v", err)
		}
		if strings.Contains(errMsg, "failed to map categories") {
			// This indicates partial success/failure, which is complex for a simple empty response.
			// The client might not know the community was created but categories failed.
			// Consider if the proto response needs to reflect this.
			return nil, status.Errorf(codes.Internal, "Proposal processed, but issue with community setup: %v", err)
		}
		// Generic internal error for other cases
		return nil, status.Errorf(codes.Internal, "Failed to update community proposal: %v", err)
	}

	h.logger.Info("Successfully processed UpdateCommunityProposal request", zap.String("proposalID", proposalID), zap.Bool("approved", approved))
	return &pb.UpdateCommunityProposalResponse{}, nil
}
