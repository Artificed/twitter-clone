package handlers

import (
	"context"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/services"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ContentHandler struct {
	pb.UnimplementedContentServiceServer
	contentService services.ContentService
}

func NewContentHandler(contentService services.ContentService) *ContentHandler {
	return &ContentHandler{
		contentService: contentService,
	}
}

func (h *ContentHandler) GetThreadDisplays(ctx context.Context, req *pb.GetThreadDisplaysRequest) (*pb.GetThreadDisplaysResponse, error) {
	threadDisplays, err := h.contentService.GetThreadDisplays(ctx, "", "", int(req.Page), int(req.Limit))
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
			Id:           td.ID,
			UserId:       td.UserID,
			User:         pbUser,
			Content:      td.Content,
			CreatedAt:    timestamppb.New(td.CreatedAt),
			IsAdvertisement: td.IsAdvertisement,
			Medias:       pbMedias,
			Hashtags:     pbHashtags,
			LikeCount:    td.LikeCount,
			RepostCount:  td.RepostCount,
			CommentCount: td.CommentCount,
		})
	}

	hasMoreData := false
	if len(pbThreads) == int(req.Limit) {
		hasMoreData = true
	}

	return &pb.GetThreadDisplaysResponse{
		Threads:     pbThreads,
		HasMoreData: hasMoreData,
	}, nil
}
