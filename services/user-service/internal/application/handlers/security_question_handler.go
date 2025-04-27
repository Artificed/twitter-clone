package handlers

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/security_question"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type securityquestionHandler struct {
	pb.UnimplementedSecurityQuestionServiceServer
	securityquestionService services.SecurityQuestionService
}

func NewSecurityQuestionHandler(securityquestionService services.SecurityQuestionService) *securityquestionHandler {
	return &securityquestionHandler{
		securityquestionService: securityquestionService,
	}
}

func (h *securityquestionHandler) GetSecurityQuestionByUserID(ctx context.Context, req *pb.GetSecurityQuestionByUserIdRequest) (*pb.GetSecurityQuestionByUserIdResponse, error) {
	securityquestion, err := h.securityquestionService.GetSecurityQuestionByUserID(req.UserId)
	if err != nil {
		return nil, err
	}

	pbSecurityQuestion := &pb.SecurityQuestion{
		Id:        securityquestion.ID,
		UserId:    securityquestion.UserID,
		Question:  securityquestion.Question,
		Answer:    securityquestion.Answer,
		CreatedAt: timestamppb.New(securityquestion.CreatedAt),
		UpdatedAt: timestamppb.New(securityquestion.UpdatedAt),
	}

	return &pb.GetSecurityQuestionByUserIdResponse{
		SecurityQuestion: pbSecurityQuestion,
	}, nil
}
