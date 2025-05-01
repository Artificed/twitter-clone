package handlers

import (
	"context"
	"log" 

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/services"
	"google.golang.org/grpc/codes" 
	"google.golang.org/grpc/status" 
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ContentGRPCHandler struct {
	pb.UnimplementedContentServiceServer
	contentService  services.ContentService 
	categoryService services.ThreadCategoryService
}

func NewContentGRPCHandler(
	contentService services.ContentService,
	categoryService services.ThreadCategoryService,
) *ContentGRPCHandler {
	return &ContentGRPCHandler{
		contentService:  contentService,
		categoryService: categoryService, 
	}
}

func (h *ContentGRPCHandler) GetThreadDisplays(ctx context.Context, req *pb.GetThreadDisplaysRequest) (*pb.GetThreadDisplaysResponse, error) {
	threadDisplays, hasMoreData, err := h.contentService.GetThreadDisplays(ctx, "", "", int(req.Page), int(req.Limit))
	if err != nil {
		return nil, err
	}

	var pbThreads []*pb.ThreadDisplay
	for _, td := range *threadDisplays {
		var pbMedias []*pb.ThreadMedia
		for _, m := range td.Medias {
			pbMedias = append(pbMedias, &pb.ThreadMedia{
				MediaUrl:  m.MediaURL,
				MediaType: m.MediaType,
			})
		}

		var pbHashtags []*pb.Hashtag
		for _, h := range td.Hashtags {
			pbHashtags = append(pbHashtags, &pb.Hashtag{
				Text: h.Text,
			})
		}

		pbUser := &pb.UserSummary{
			Id:              td.User.ID,
			Name:            td.User.Name,
			Username:        td.User.Username,
			ProfileImageUrl: td.User.ProfileImageURL,
		}

		pbThreads = append(pbThreads, &pb.ThreadDisplay{
			Id:              td.ID,
			UserId:          td.UserID,
			User:            pbUser,
			Content:         td.Content,
			CreatedAt:       timestamppb.New(td.CreatedAt),
			IsAdvertisement: td.IsAdvertisement,
			Medias:          pbMedias,
			Hashtags:        pbHashtags,
			LikeCount:       td.LikeCount,
			RepostCount:     td.RepostCount,
			CommentCount:    td.CommentCount,
		})
	}

	return &pb.GetThreadDisplaysResponse{
		Threads:     pbThreads,
		HasMoreData: hasMoreData,
	}, nil
}

func (h *ContentGRPCHandler) GetCategories(ctx context.Context, req *pb.GetCategoriesRequest) (*pb.GetCategoriesResponse, error) {
	log.Println("Received GetCategories request")

	response, err := h.categoryService.GetAllCategories(ctx)
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to fetch categories: %v", err)
	}

	categoryDTOs := response.Categories

	respCategories := make([]*pb.Category, 0, len(categoryDTOs))
	for _, cat := range categoryDTOs {
		respCategories = append(respCategories, &pb.Category{
			Id:   cat.ID,
			Name: cat.Name,
		})
	}

	log.Printf("Successfully fetched %d categories", len(respCategories))
	return &pb.GetCategoriesResponse{Categories: respCategories}, nil
}