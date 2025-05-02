package handlers

import (
	"context"
	"log"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto/requests"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/services"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ContentGRPCHandler struct {
	pb.UnimplementedContentServiceServer
	contentService  services.ContentService
	categoryService services.ThreadCategoryService
	threadService   *services.ThreadService
}

func NewContentGRPCHandler(
	contentService services.ContentService,
	categoryService services.ThreadCategoryService,
	threadService *services.ThreadService,
) *ContentGRPCHandler {
	return &ContentGRPCHandler{
		contentService:  contentService,
		categoryService: categoryService,
		threadService:   threadService,
	}
}

func (h *ContentGRPCHandler) GetThreadDisplays(ctx context.Context, req *pb.GetThreadDisplaysRequest) (*pb.GetThreadDisplaysResponse, error) {
	threadDisplays, hasMoreData, err := h.contentService.GetThreadDisplays(ctx, req.RequestingUserId, "", int(req.Page), int(req.Limit))
	if err != nil {
		log.Printf("Error calling GetThreadDisplays service: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to get thread displays: %v", err)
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
			IsVerified:      td.User.IsVerified,
		}

		var pbPollData *pb.PollDisplay
		if td.PollData != nil {
			pbPollData = &pb.PollDisplay{
				Id:           td.PollData.ID,
				EndsAt:       timestamppb.New(td.PollData.EndsAt),
				Options:      []*pb.PollOptionDisplay{},
				TotalVotes:   td.PollData.TotalVotes,
				UserHasVoted: td.PollData.UserHasVoted,
			}
			if td.PollData.UserVotedOptionID != nil {
				pbPollData.UserVotedOptionId = *td.PollData.UserVotedOptionID
			}

			for _, optionDTO := range td.PollData.Options {
				pbPollData.Options = append(pbPollData.Options, &pb.PollOptionDisplay{
					Id:         optionDTO.ID,
					OptionText: optionDTO.OptionText,
					VoteCount:  optionDTO.VoteCount,
				})
			}
		}

		pbThreads = append(pbThreads, &pb.ThreadDisplay{
			Id:                 td.ID,
			UserId:             td.UserID,
			User:               pbUser,
			Content:            td.Content,
			CreatedAt:          timestamppb.New(td.CreatedAt),
			IsAdvertisement:    td.IsAdvertisement,
			Medias:             pbMedias,
			Hashtags:           pbHashtags,
			LikeCount:          td.LikeCount,
			RepostCount:        td.RepostCount,
			CommentCount:       td.CommentCount,
			PollData:           pbPollData,
			IsCommentedByUser:  td.IsCommentedByUser,
			IsLikedByUser:      td.IsLikedByUser,
			IsRepostedByUser:   td.IsRepostedByUser,
			IsBookmarkedByUser: td.IsBookmarkedByUser,
		})
	}

	return &pb.GetThreadDisplaysResponse{
		Threads:     pbThreads,
		HasMoreData: hasMoreData,
	}, nil
}

func (h *ContentGRPCHandler) CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.CreateThreadResponse, error) {
	log.Printf("Received CreateThread request for user: %s", req.UserId)

	internalReq := &requests.CreateThreadRequest{
		UserID:          req.UserId,
		Content:         req.Content,
		ReplyPermission: req.ReplyPermission,
		CategoryIDs:     req.CategoryIds,
		CommunityID:     req.CommunityId,
	}

	if req.ScheduledPostTime != nil && req.ScheduledPostTime.IsValid() {
		scheduledTime := req.ScheduledPostTime.AsTime()
		internalReq.ScheduledPostTime = &scheduledTime
	}

	if len(req.Medias) > 0 {
		internalReq.Medias = make([]requests.ThreadMediaInputDTO, 0, len(req.Medias))
		for _, m := range req.Medias {
			if m != nil {
				internalReq.Medias = append(internalReq.Medias, requests.ThreadMediaInputDTO{
					MediaURL:  m.MediaUrl,
					MediaType: m.MediaType,
				})
			}
		}
	}

	if req.Poll != nil {
		pollInput := &requests.PollInputDTO{
			DurationMinutes: req.Poll.DurationMinutes,
		}
		if len(req.Poll.Options) > 0 {
			pollInput.Options = make([]requests.PollOptionInputDTO, 0, len(req.Poll.Options))
			for _, o := range req.Poll.Options {
				if o != nil {
					pollInput.Options = append(pollInput.Options, requests.PollOptionInputDTO{
						OptionText: o.OptionText,
					})
				}
			}
		}
		internalReq.Poll = pollInput
	}

	serviceResp, err := h.threadService.CreateThread(ctx, internalReq)
	if err != nil {
		log.Printf("Error calling CreateThread service: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create thread: %v", err)
	}

	grpcResp := &pb.CreateThreadResponse{
		ThreadId: serviceResp.ThreadID,
	}

	log.Printf("Successfully created thread with ID: %s", grpcResp.ThreadId)
	return grpcResp, nil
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

func (h *ContentGRPCHandler) GetTrendingHashtags(ctx context.Context, req *pb.GetTrendingHashtagsRequest) (*pb.GetTrendingHashtagsResponse, error) {
	log.Printf("Received GetTrendingHashtags request with limit: %v", req.Limit)

	trendingDTOs, err := h.contentService.GetTrendingHashtags(ctx, req.Limit)
	if err != nil {
		log.Printf("Error calling GetTrendingHashtags service: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to get trending hashtags: %v", err)
	}

	respHashtags := make([]*pb.TrendingHashtag, 0, len(trendingDTOs))
	for _, dto := range trendingDTOs {
		respHashtags = append(respHashtags, &pb.TrendingHashtag{
			Text:        dto.Text,
			ThreadCount: dto.ThreadCount,
		})
	}

	log.Printf("Successfully fetched %d trending hashtags", len(respHashtags))

	return &pb.GetTrendingHashtagsResponse{
		TrendingHashtags: respHashtags,
	}, nil
}
