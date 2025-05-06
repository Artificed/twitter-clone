package handlers

import (
	"context"
	"errors"
	"fmt" 

	userProto "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type PremiumRequestHandler struct {
	userProto.UnimplementedUserServiceServer 
	service                                  services.PremiumRequestService
	logger                                   *zap.Logger
}

// NewPremiumRequestHandler creates a new PremiumRequestHandler.
func NewPremiumRequestHandler(service services.PremiumRequestService) *PremiumRequestHandler {
	return &PremiumRequestHandler{
		service: service,
		logger:  logging.GetLogger().Named("PremiumRequestHandler"),
	}
}

// Helper to extract admin UserID from context (placeholder)
func getAdminUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	// In a real scenario, this would come from auth metadata (e.g., JWT claims)
	// For now, let's assume it's passed via a specific context key or fails if not found.
	adminIDStr, ok := ctx.Value("adminUserID").(string) // Example key
	if !ok || adminIDStr == "" {
		return uuid.Nil, status.Error(codes.Unauthenticated, "admin user ID not found in context")
	}
	adminID, err := uuid.Parse(adminIDStr)
	if err != nil {
		return uuid.Nil, status.Errorf(codes.InvalidArgument, "invalid admin user ID format in context: %v", err)
	}
	return adminID, nil
}

// toProtoPremiumRequestInfo converts a domain model.PremiumRequest to a userProto.PremiumRequestInfo.
func toProtoPremiumRequestInfo(pr *models.PremiumRequest) *userProto.PremiumRequestInfo {
	if pr == nil {
		return nil
	}
	var protoApproveAt *timestamppb.Timestamp
	if pr.ApproveAt != nil {
		protoApproveAt = timestamppb.New(*pr.ApproveAt)
	}

	return &userProto.PremiumRequestInfo{
		Id:                 pr.ID.String(),
		UserId:             pr.UserID.String(),
		IdentityCardNumber: int32(pr.IdentityCardNumber), // Ensure type compatibility
		Reason:             pr.Reason,
		FaceImageUrl:       pr.FaceImageURL,
		Status:             string(pr.Status),
		ApproveAt:          protoApproveAt,
		CreatedAt:          timestamppb.New(pr.CreatedAt),
		UpdatedAt:          timestamppb.New(pr.UpdatedAt),
	}
}

// CreatePremiumRequest handles the creation of a new premium request.
func (h *PremiumRequestHandler) CreatePremiumRequest(ctx context.Context, req *userProto.CreatePremiumRequestRequest) (*userProto.CreatePremiumRequestResponse, error) {
	h.logger.Debug("CreatePremiumRequest handler called")

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID format: %v", err)
	}

	// Assuming identity_card_number in proto is int32, and service expects int
	identityCardNumber := int(req.GetIdentityCardNumber())

	premiumRequest, err := h.service.CreatePremiumRequest(ctx, userID, identityCardNumber, req.GetReason(), req.GetFaceImageUrl())
	if err != nil {
		h.logger.Error("Failed to create premium request", zap.Error(err))
		if errors.Is(err, gorm.ErrRecordNotFound) { // Or other specific domain errors
			return nil, status.Errorf(codes.NotFound, "related entity not found: %v", err)
		} else if err.Error() == "reason cannot be empty" || err.Error() == "face image URL cannot be empty" || err.Error() == "identity card number is invalid" {
			return nil, status.Errorf(codes.InvalidArgument, "validation error: %v", err)
		} else if err.Error() == fmt.Sprintf("user already has a %s premium request", models.PremiumRequestStatusPending) || err.Error() == fmt.Sprintf("user already has a %s premium request", models.PremiumRequestStatusApproved) {
			return nil, status.Errorf(codes.AlreadyExists, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "failed to create premium request: %v", err)
	}

	return &userProto.CreatePremiumRequestResponse{
		PremiumRequest: toProtoPremiumRequestInfo(premiumRequest),
	}, nil
}

// GetPremiumRequestByID handles fetching a premium request by its ID.
func (h *PremiumRequestHandler) GetPremiumRequestByID(ctx context.Context, req *userProto.GetPremiumRequestByIDRequest) (*userProto.GetPremiumRequestByIDResponse, error) {
	h.logger.Debug("GetPremiumRequestByID handler called", zap.String("id", req.GetId()))

	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid premium request ID format: %v", err)
	}

	premiumRequest, err := h.service.GetPremiumRequestByID(ctx, id)
	if err != nil {
		h.logger.Warn("Failed to get premium request by ID", zap.String("id", req.GetId()), zap.Error(err))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "premium request not found with ID %s", req.GetId())
		}
		return nil, status.Errorf(codes.Internal, "failed to get premium request: %v", err)
	}

	return &userProto.GetPremiumRequestByIDResponse{
		PremiumRequest: toProtoPremiumRequestInfo(premiumRequest),
	}, nil
}

// GetPremiumRequestsByUserID handles fetching premium requests for a specific user.
func (h *PremiumRequestHandler) GetPremiumRequestsByUserID(ctx context.Context, req *userProto.GetPremiumRequestsByUserIDRequest) (*userProto.GetPremiumRequestsResponse, error) {
	h.logger.Debug("GetPremiumRequestsByUserID handler called", zap.String("userID", req.GetUserId()))

	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID format: %v", err)
	}

	requests, err := h.service.GetPremiumRequestsByUserID(ctx, userID)
	if err != nil {
		h.logger.Error("Failed to get premium requests by user ID", zap.String("userID", req.GetUserId()), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to retrieve premium requests: %v", err)
	}

	protoRequests := make([]*userProto.PremiumRequestInfo, len(requests))
	for i, r := range requests {
		protoRequests[i] = toProtoPremiumRequestInfo(r)
	}

	return &userProto.GetPremiumRequestsResponse{PremiumRequests: protoRequests}, nil
}

// GetPremiumRequestsByStatus handles fetching premium requests by their status.
func (h *PremiumRequestHandler) GetPremiumRequestsByStatus(ctx context.Context, req *userProto.GetPremiumRequestsByStatusRequest) (*userProto.GetPremiumRequestsResponse, error) {
	h.logger.Debug("GetPremiumRequestsByStatus handler called", zap.String("status", req.GetStatus()))

	statusModel := models.PremiumRequestStatus(req.GetStatus())
	switch statusModel {
	case models.PremiumRequestStatusPending, models.PremiumRequestStatusApproved, models.PremiumRequestStatusRejected:
		// Valid status
	default:
		return nil, status.Errorf(codes.InvalidArgument, "invalid status value: %s", req.GetStatus())
	}

	requests, err := h.service.GetPremiumRequestsByStatus(ctx, statusModel)
	if err != nil {
		h.logger.Error("Failed to get premium requests by status", zap.String("status", req.GetStatus()), zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to retrieve premium requests: %v", err)
	}

	protoRequests := make([]*userProto.PremiumRequestInfo, len(requests))
	for i, r := range requests {
		protoRequests[i] = toProtoPremiumRequestInfo(r)
	}

	return &userProto.GetPremiumRequestsResponse{PremiumRequests: protoRequests}, nil
}

// GetAllPremiumRequests handles fetching all premium requests.
func (h *PremiumRequestHandler) GetAllPremiumRequests(ctx context.Context, req *userProto.GetAllPremiumRequestsRequest) (*userProto.GetPremiumRequestsResponse, error) {
	h.logger.Debug("GetAllPremiumRequests handler called")

	requests, err := h.service.GetAllPremiumRequests(ctx)
	if err != nil {
		h.logger.Error("Failed to get all premium requests", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to retrieve all premium requests: %v", err)
	}

	protoRequests := make([]*userProto.PremiumRequestInfo, len(requests))
	for i, r := range requests {
		protoRequests[i] = toProtoPremiumRequestInfo(r)
	}

	return &userProto.GetPremiumRequestsResponse{PremiumRequests: protoRequests}, nil
}

// ApprovePremiumRequest handles approving a premium request.
func (h *PremiumRequestHandler) ApprovePremiumRequest(ctx context.Context, req *userProto.ApprovePremiumRequestRequest) (*userProto.ApprovePremiumRequestResponse, error) {
	h.logger.Debug("ApprovePremiumRequest handler called", zap.String("id", req.GetId()))

	adminUserID, err := getAdminUserIDFromContext(ctx)
	if err != nil {
		return nil, err // Already a gRPC status error
	}

	premiumRequestID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid premium request ID format: %v", err)
	}

	updatedRequest, err := h.service.ApprovePremiumRequest(ctx, premiumRequestID, adminUserID)
	if err != nil {
		h.logger.Error("Failed to approve premium request", zap.String("id", req.GetId()), zap.Error(err))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "premium request not found with ID %s for approval", req.GetId())
		} else if err.Error() == "user not authorized to update premium request status" {
			return nil, status.Errorf(codes.PermissionDenied, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "failed to approve premium request: %v", err)
	}

	return &userProto.ApprovePremiumRequestResponse{
		PremiumRequest: toProtoPremiumRequestInfo(updatedRequest),
	}, nil
}

// RejectPremiumRequest handles rejecting a premium request.
func (h *PremiumRequestHandler) RejectPremiumRequest(ctx context.Context, req *userProto.RejectPremiumRequestRequest) (*userProto.RejectPremiumRequestResponse, error) {
	h.logger.Debug("RejectPremiumRequest handler called", zap.String("id", req.GetId()))

	adminUserID, err := getAdminUserIDFromContext(ctx)
	if err != nil {
		return nil, err // Already a gRPC status error
	}

	premiumRequestID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid premium request ID format: %v", err)
	}

	updatedRequest, err := h.service.RejectPremiumRequest(ctx, premiumRequestID, adminUserID)
	if err != nil {
		h.logger.Error("Failed to reject premium request", zap.String("id", req.GetId()), zap.Error(err))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "premium request not found with ID %s for rejection", req.GetId())
		} else if err.Error() == "user not authorized to update premium request status" {
			return nil, status.Errorf(codes.PermissionDenied, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "failed to reject premium request: %v", err)
	}

	return &userProto.RejectPremiumRequestResponse{
		PremiumRequest: toProtoPremiumRequestInfo(updatedRequest),
	}, nil
}