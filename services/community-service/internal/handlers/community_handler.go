package handlers

import (
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/community"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/internal/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/pkg/logging"
	"go.uber.org/zap"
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
