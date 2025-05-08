package handlers

import (
	"context"
	"errors"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/content"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto" // Added for helper function
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/dto/requests"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/internal/services"
	"github.com/Acad600-TPA/WEB-PL-242/services/content-service/pkg/logging"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ContentGRPCHandler struct {
	pb.UnimplementedContentServiceServer
	contentService     services.ContentService
	categoryService    services.ThreadCategoryService
	threadService      *services.ThreadService
	interactionService services.InteractionService
	logger             *zap.Logger
}

func NewContentGRPCHandler(
	contentService services.ContentService,
	categoryService services.ThreadCategoryService,
	threadService *services.ThreadService,
	interactionService services.InteractionService,
) *ContentGRPCHandler {
	return &ContentGRPCHandler{
		contentService:     contentService,
		categoryService:    categoryService,
		threadService:      threadService,
		interactionService: interactionService,
		logger:             logging.GetLogger(),
	}
}

func (h *ContentGRPCHandler) GetThreadDisplays(ctx context.Context, req *pb.GetThreadDisplaysRequest) (*pb.GetThreadDisplaysResponse, error) {
	h.logger.Info("Received GetThreadDisplays request", zap.String("requestingUserID", req.RequestingUserId), zap.Int32("page", req.Page), zap.Int32("limit", req.Limit))
	threadDisplays, hasMoreData, err := h.contentService.GetThreadDisplays(ctx, req.RequestingUserId, "", int(req.Page), int(req.Limit))
	if err != nil {
		h.logger.Error("Error calling GetThreadDisplays service", zap.Error(err))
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

		pbThread := &pb.ThreadDisplay{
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
			Categories:         td.Categories,
			IsPinned:           td.IsPinned,
		}

		// Handle optional ParentThreadID
		if td.ParentThreadID != nil {
			pbThread.ParentThreadId = td.ParentThreadID // Corrected: Assign pointer directly
		}

		pbThreads = append(pbThreads, pbThread)
	}

	h.logger.Info("Successfully processed GetThreadDisplays request", zap.Int("threadCount", len(pbThreads)))
	return &pb.GetThreadDisplaysResponse{
		Threads:     pbThreads,
		HasMoreData: hasMoreData,
	}, nil
}

func (h *ContentGRPCHandler) CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.CreateThreadResponse, error) {
	h.logger.Info("Received CreateThread request", zap.String("userID", req.UserId))

	internalReq := &requests.CreateThreadRequest{
		UserID:          req.UserId,
		Content:         req.Content,
		ReplyPermission: req.ReplyPermission,
		CategoryIDs:     req.CategoryIds,
		CommunityID:     req.CommunityId,
		ParentThreadID:  *req.ParentThreadId,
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
		h.logger.Error("Error calling CreateThread service", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to create thread: %v", err)
	}

	grpcResp := &pb.CreateThreadResponse{
		ThreadId: serviceResp.ThreadID,
	}

	h.logger.Info("Successfully created thread", zap.String("threadID", grpcResp.ThreadId))
	return grpcResp, nil
}

func (h *ContentGRPCHandler) GetCategories(ctx context.Context, req *pb.GetCategoriesRequest) (*pb.GetCategoriesResponse, error) {
	h.logger.Info("Received GetCategories request")

	response, err := h.categoryService.GetAllCategories(ctx)
	if err != nil {
		h.logger.Error("Error fetching categories", zap.Error(err))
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

	h.logger.Info("Successfully fetched categories", zap.Int("count", len(respCategories)))
	return &pb.GetCategoriesResponse{Categories: respCategories}, nil
}

func (h *ContentGRPCHandler) GetTrendingHashtags(ctx context.Context, req *pb.GetTrendingHashtagsRequest) (*pb.GetTrendingHashtagsResponse, error) {
	h.logger.Info("Received GetTrendingHashtags request")

	trendingDTOs, err := h.contentService.GetTrendingHashtags(ctx, req.Limit)
	if err != nil {
		h.logger.Error("Error calling GetTrendingHashtags service", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to get trending hashtags: %v", err)
	}

	respHashtags := make([]*pb.TrendingHashtag, 0, len(trendingDTOs))
	for _, dto := range trendingDTOs {
		respHashtags = append(respHashtags, &pb.TrendingHashtag{
			Text:        dto.Text,
			ThreadCount: dto.ThreadCount,
		})
	}

	h.logger.Info("Successfully fetched trending hashtags", zap.Int("count", len(respHashtags)))

	return &pb.GetTrendingHashtagsResponse{
		TrendingHashtags: respHashtags,
	}, nil
}

func (h *ContentGRPCHandler) GetThreadDetails(ctx context.Context, req *pb.GetThreadDetailsRequest) (*pb.GetThreadDetailsResponse, error) {
	h.logger.Info("Received GetThreadDetails request", zap.String("threadID", req.ThreadId), zap.String("requestingUserID", req.RequestingUserId))

	if req.ThreadId == "" {
		h.logger.Warn("GetThreadDetails request missing thread ID")
		return nil, status.Error(codes.InvalidArgument, "thread_id is required")
	}

	serviceResp, err := h.contentService.GetThreadDetails(ctx, req.ThreadId, req.RequestingUserId)
	if err != nil {
		h.logger.Error("Error calling GetThreadDetails service", zap.Error(err), zap.String("threadID", req.ThreadId))
		if err.Error() == "thread not found" {
			return nil, status.Errorf(codes.NotFound, "thread with ID %s not found", req.ThreadId)
		}
		return nil, status.Errorf(codes.Internal, "failed to get thread details: %v", err)
	}

	pbMainThread, err := convertThreadDTOToProto(&serviceResp.Thread)
	if err != nil {
		h.logger.Error("Failed to convert main thread DTO to proto", zap.Error(err), zap.String("threadID", req.ThreadId))
		return nil, status.Errorf(codes.Internal, "failed to process thread details: %v", err)
	}

	pbReplies := make([]*pb.ThreadDisplay, 0, len(serviceResp.Replies))
	for i := range serviceResp.Replies {
		reply := &serviceResp.Replies[i]
		pbReply, err := convertThreadDTOToProto(reply)
		if err != nil {
			h.logger.Error("Failed to convert reply DTO to proto", zap.Error(err), zap.String("replyID", reply.ID))
			continue
		}
		pbReplies = append(pbReplies, pbReply)
	}

	grpcResp := &pb.GetThreadDetailsResponse{
		Thread:  pbMainThread,
		Replies: pbReplies,
	}

	h.logger.Info("Successfully processed GetThreadDetails request", zap.String("threadID", req.ThreadId))
	return grpcResp, nil
}

func (h *ContentGRPCHandler) LikeThread(ctx context.Context, req *pb.LikeThreadRequest) (*pb.LikeThreadResponse, error) {
	h.logger.Info("Received LikeThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	err := h.interactionService.LikeThread(ctx, req.UserId, req.ThreadId)
	if err != nil {
		h.logger.Error("Error calling LikeThread service", zap.Error(err), zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
		return nil, status.Errorf(codes.Internal, "failed to like thread: %v", err)
	}
	h.logger.Info("Successfully processed LikeThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	return &pb.LikeThreadResponse{}, nil
}

func (h *ContentGRPCHandler) UnlikeThread(ctx context.Context, req *pb.UnlikeThreadRequest) (*pb.UnlikeThreadResponse, error) {
	h.logger.Info("Received UnlikeThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	err := h.interactionService.UnlikeThread(ctx, req.UserId, req.ThreadId)
	if err != nil {
		h.logger.Error("Error calling UnlikeThread service", zap.Error(err), zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
		return nil, status.Errorf(codes.Internal, "failed to unlike thread: %v", err)
	}
	h.logger.Info("Successfully processed UnlikeThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	return &pb.UnlikeThreadResponse{}, nil
}

func (h *ContentGRPCHandler) RepostThread(ctx context.Context, req *pb.RepostThreadRequest) (*pb.RepostThreadResponse, error) {
	h.logger.Info("Received RepostThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	err := h.interactionService.RepostThread(ctx, req.UserId, req.ThreadId)
	if err != nil {
		h.logger.Error("Error calling RepostThread service", zap.Error(err), zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
		return nil, status.Errorf(codes.Internal, "failed to repost thread: %v", err)
	}
	h.logger.Info("Successfully processed RepostThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	return &pb.RepostThreadResponse{}, nil
}

func (h *ContentGRPCHandler) UnrepostThread(ctx context.Context, req *pb.UnrepostThreadRequest) (*pb.UnrepostThreadResponse, error) {
	h.logger.Info("Received UnrepostThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	err := h.interactionService.UnrepostThread(ctx, req.UserId, req.ThreadId)
	if err != nil {
		h.logger.Error("Error calling UnrepostThread service", zap.Error(err), zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
		return nil, status.Errorf(codes.Internal, "failed to unrepost thread: %v", err)
	}
	h.logger.Info("Successfully processed UnrepostThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	return &pb.UnrepostThreadResponse{}, nil
}

func (h *ContentGRPCHandler) BookmarkThread(ctx context.Context, req *pb.BookmarkThreadRequest) (*pb.BookmarkThreadResponse, error) {
	h.logger.Info("Received BookmarkThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	err := h.interactionService.BookmarkThread(ctx, req.UserId, req.ThreadId)
	if err != nil {
		h.logger.Error("Error calling BookmarkThread service", zap.Error(err), zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
		return nil, status.Errorf(codes.Internal, "failed to bookmark thread: %v", err)
	}
	h.logger.Info("Successfully processed BookmarkThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	return &pb.BookmarkThreadResponse{}, nil
}

func (h *ContentGRPCHandler) UnbookmarkThread(ctx context.Context, req *pb.UnbookmarkThreadRequest) (*pb.UnbookmarkThreadResponse, error) {
	h.logger.Info("Received UnbookmarkThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	err := h.interactionService.UnbookmarkThread(ctx, req.UserId, req.ThreadId)
	if err != nil {
		h.logger.Error("Error calling UnbookmarkThread service", zap.Error(err), zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
		return nil, status.Errorf(codes.Internal, "failed to unbookmark thread: %v", err)
	}
	h.logger.Info("Successfully processed UnbookmarkThread request", zap.String("userID", req.UserId), zap.String("threadID", req.ThreadId))
	return &pb.UnbookmarkThreadResponse{}, nil
}

func (h *ContentGRPCHandler) DeleteThread(ctx context.Context, req *pb.DeleteThreadRequest) (*pb.DeleteThreadResponse, error) {
	h.logger.Info("Received DeleteThread request for thread ID: %s from user ID: %s", zap.String("ThreadId", req.ThreadId), zap.String("UserId", req.UserId))

	if req.ThreadId == "" {
		return nil, status.Error(codes.InvalidArgument, "thread_id is required")
	}
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	err := h.contentService.DeleteThread(ctx, req.ThreadId, req.UserId)
	if err != nil {
		h.logger.Error("Error deleting thread: %s", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Failed to delete thread: %v", err)
	}

	h.logger.Info("Thread deleted successfully: %s", zap.String("thread_id", req.ThreadId))
	return &pb.DeleteThreadResponse{
		Success: true,
	}, nil
}

func convertThreadDTOToProto(dtoThread *dto.ThreadDisplay) (*pb.ThreadDisplay, error) {
	if dtoThread == nil {
		return nil, errors.New("cannot convert nil dto.ThreadDisplay")
	}

	pbUser := &pb.UserSummary{
		Id:              dtoThread.User.ID,
		Name:            dtoThread.User.Name,
		Username:        dtoThread.User.Username,
		IsVerified:      dtoThread.User.IsVerified,
		ProfileImageUrl: dtoThread.User.ProfileImageURL,
	}

	var pbMedias []*pb.ThreadMedia
	for _, m := range dtoThread.Medias {
		pbMedias = append(pbMedias, &pb.ThreadMedia{
			MediaUrl:  m.MediaURL,
			MediaType: m.MediaType,
		})
	}

	var pbHashtags []*pb.Hashtag
	for _, h := range dtoThread.Hashtags {
		pbHashtags = append(pbHashtags, &pb.Hashtag{
			Text: h.Text,
		})
	}

	var pbPollData *pb.PollDisplay
	if dtoThread.PollData != nil {
		pbPollData = &pb.PollDisplay{
			Id:           dtoThread.PollData.ID,
			EndsAt:       timestamppb.New(dtoThread.PollData.EndsAt),
			Options:      []*pb.PollOptionDisplay{},
			TotalVotes:   dtoThread.PollData.TotalVotes,
			UserHasVoted: dtoThread.PollData.UserHasVoted,
		}
		if dtoThread.PollData.UserVotedOptionID != nil {
			pbPollData.UserVotedOptionId = *dtoThread.PollData.UserVotedOptionID
		}
		for _, opt := range dtoThread.PollData.Options {
			pbPollData.Options = append(pbPollData.Options, &pb.PollOptionDisplay{
				Id:         opt.ID,
				OptionText: opt.OptionText,
				VoteCount:  opt.VoteCount,
			})
		}
	}

	pbThread := &pb.ThreadDisplay{
		Id:                 dtoThread.ID,
		UserId:             dtoThread.UserID,
		User:               pbUser,
		Content:            dtoThread.Content,
		CreatedAt:          timestamppb.New(dtoThread.CreatedAt),
		IsAdvertisement:    dtoThread.IsAdvertisement,
		Medias:             pbMedias,
		Hashtags:           pbHashtags,
		LikeCount:          dtoThread.LikeCount,
		RepostCount:        dtoThread.RepostCount,
		CommentCount:       dtoThread.CommentCount,
		PollData:           pbPollData,
		IsCommentedByUser:  dtoThread.IsCommentedByUser,
		IsLikedByUser:      dtoThread.IsLikedByUser,
		IsRepostedByUser:   dtoThread.IsRepostedByUser,
		IsBookmarkedByUser: dtoThread.IsBookmarkedByUser,
		Categories:         dtoThread.Categories,
		IsPinned:           dtoThread.IsPinned, // Added IsPinned
	}

	// Handle optional ParentThreadID
	if dtoThread.ParentThreadID != nil {
		pbThread.ParentThreadId = dtoThread.ParentThreadID // Corrected: Assign pointer directly
	}

	return pbThread, nil
}

func (h *ContentGRPCHandler) GetUserPosts(ctx context.Context, req *pb.GetUserPostsRequest) (*pb.GetUserPostsResponse, error) {
	h.logger.Info("Received GetUserPosts request", zap.String("targetUserID", req.TargetUserId), zap.String("requestingUserID", req.RequestingUserId))

	if req.TargetUserId == "" {
		h.logger.Warn("GetUserPosts request missing target user ID")
		return nil, status.Error(codes.InvalidArgument, "target_user_id is required")
	}

	serviceResp, err := h.contentService.GetUserPosts(ctx, req.TargetUserId, req.RequestingUserId)
	if err != nil {
		h.logger.Error("Error calling GetUserPosts service", zap.Error(err), zap.String("targetUserID", req.TargetUserId))
		return nil, status.Errorf(codes.Internal, "failed to get user posts: %v", err)
	}

	pbThreads := make([]*pb.ThreadDisplay, 0, len(serviceResp))
	for i := range serviceResp {
		thread := &serviceResp[i]
		pbThread, err := convertThreadDTOToProto(thread)
		if err != nil {
			h.logger.Error("Failed to convert user post DTO to proto", zap.Error(err), zap.String("threadID", thread.ID))
			continue // Skip this thread if conversion fails
		}
		pbThreads = append(pbThreads, pbThread)
	}

	grpcResp := &pb.GetUserPostsResponse{
		Threads: pbThreads,
	}

	h.logger.Info("Successfully processed GetUserPosts request", zap.String("targetUserID", req.TargetUserId), zap.Int("postCount", len(pbThreads)))
	return grpcResp, nil
}

func (h *ContentGRPCHandler) GetUserReplies(ctx context.Context, req *pb.GetUserRepliesRequest) (*pb.GetUserRepliesResponse, error) {
	h.logger.Info("Received GetUserReplies request", zap.String("targetUserID", req.TargetUserId), zap.String("requestingUserID", req.RequestingUserId))

	if req.TargetUserId == "" {
		h.logger.Warn("GetUserReplies request missing target user ID")
		return nil, status.Error(codes.InvalidArgument, "target_user_id is required")
	}

	serviceResp, err := h.contentService.GetUserReplies(ctx, req.TargetUserId, req.RequestingUserId)
	if err != nil {
		h.logger.Error("Error calling GetUserReplies service", zap.Error(err), zap.String("targetUserID", req.TargetUserId))
		return nil, status.Errorf(codes.Internal, "failed to get user replies: %v", err)
	}

	pbThreads := make([]*pb.ThreadDisplay, 0, len(serviceResp))
	for i := range serviceResp {
		reply := &serviceResp[i]
		pbReply, err := convertThreadDTOToProto(reply)
		if err != nil {
			h.logger.Error("Failed to convert user reply DTO to proto", zap.Error(err), zap.String("replyID", reply.ID))
			continue // Skip this reply if conversion fails
		}
		pbThreads = append(pbThreads, pbReply)
	}

	grpcResp := &pb.GetUserRepliesResponse{
		Threads: pbThreads,
	}

	h.logger.Info("Successfully processed GetUserReplies request", zap.String("targetUserID", req.TargetUserId), zap.Int("replyCount", len(pbThreads)))
	return grpcResp, nil
}

func (h *ContentGRPCHandler) GetUserLikedThreads(ctx context.Context, req *pb.GetUserLikedThreadsRequest) (*pb.GetUserLikedThreadsResponse, error) {
	h.logger.Info("Received GetUserLikedThreads request", zap.String("targetUserID", req.TargetUserId), zap.String("requestingUserID", req.RequestingUserId))

	if req.TargetUserId == "" {
		h.logger.Warn("GetUserLikedThreads request missing target user ID")
		return nil, status.Error(codes.InvalidArgument, "target_user_id is required")
	}

	serviceResp, err := h.contentService.GetUserLikedThreads(ctx, req.TargetUserId, req.RequestingUserId)
	if err != nil {
		h.logger.Error("Error calling GetUserLikedThreads service", zap.Error(err), zap.String("targetUserID", req.TargetUserId))
		return nil, status.Errorf(codes.Internal, "failed to get user liked threads: %v", err)
	}

	pbThreads := make([]*pb.ThreadDisplay, 0, len(serviceResp))
	for i := range serviceResp {
		thread := &serviceResp[i]
		pbThread, err := convertThreadDTOToProto(thread)
		if err != nil {
			h.logger.Error("Failed to convert liked thread DTO to proto", zap.Error(err), zap.String("threadID", thread.ID))
			continue // Skip this thread if conversion fails
		}
		pbThreads = append(pbThreads, pbThread)
	}

	grpcResp := &pb.GetUserLikedThreadsResponse{
		Threads: pbThreads,
	}

	h.logger.Info("Successfully processed GetUserLikedThreads request", zap.String("targetUserID", req.TargetUserId), zap.Int("likedThreadCount", len(pbThreads)))
	return grpcResp, nil
}

func (h *ContentGRPCHandler) GetUserThreadsWithMedia(ctx context.Context, req *pb.GetUserThreadsWithMediaRequest) (*pb.GetUserThreadsWithMediaResponse, error) {
	h.logger.Info("Received GetUserThreadsWithMedia request", zap.String("targetUserID", req.TargetUserId))

	if req.TargetUserId == "" {
		h.logger.Warn("GetUserThreadsWithMedia request missing target user ID")
		return nil, status.Error(codes.InvalidArgument, "target_user_id is required")
	}

	serviceResp, err := h.contentService.GetUserThreadsWithMedia(ctx, req.TargetUserId)
	if err != nil {
		h.logger.Error("Error calling GetUserThreadsWithMedia service", zap.Error(err), zap.String("targetUserID", req.TargetUserId))
		return nil, status.Errorf(codes.Internal, "failed to get user threads with media: %v", err)
	}

	pbItems := make([]*pb.UserThreadMediaItem, 0, len(serviceResp))
	for _, item := range serviceResp {
		pbItems = append(pbItems, &pb.UserThreadMediaItem{
			ThreadId:  item.ThreadID.String(),
			UserId:    item.UserID.String(),
			MediaType: item.MediaType,
			MediaUrl:  item.MediaURL,
		})
	}

	grpcResp := &pb.GetUserThreadsWithMediaResponse{
		Items: pbItems,
	}

	h.logger.Info("Successfully processed GetUserThreadsWithMedia request", zap.String("targetUserID", req.TargetUserId), zap.Int("mediaCount", len(pbItems)))
	return grpcResp, nil
}

func (h *ContentGRPCHandler) GetUserBookmarkedThreads(ctx context.Context, req *pb.GetUserBookmarkedThreadsRequest) (*pb.GetUserBookmarkedThreadsResponse, error) {
	h.logger.Info("Received GetUserBookmarkedThreads request", zap.String("userID", req.UserId))

	if req.UserId == "" {
		h.logger.Warn("GetUserBookmarkedThreads request missing user ID")
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Use req.UserId for both target and requesting user, as users view their own bookmarks.
	serviceResp, err := h.contentService.GetUserBookmarkedThreads(ctx, req.UserId, req.UserId)
	if err != nil {
		h.logger.Error("Error calling GetUserBookmarkedThreads service", zap.Error(err), zap.String("userID", req.UserId))
		return nil, status.Errorf(codes.Internal, "failed to get user bookmarked threads: %v", err)
	}

	pbThreads := make([]*pb.ThreadDisplay, 0, len(serviceResp))
	for i := range serviceResp {
		thread := &serviceResp[i] // Create a new pointer for each iteration
		pbThread, err := convertThreadDTOToProto(thread)
		if err != nil {
			h.logger.Error("Failed to convert bookmarked thread DTO to proto", zap.Error(err), zap.String("threadID", thread.ID))
			continue // Skip this thread if conversion fails
		}
		pbThreads = append(pbThreads, pbThread)
	}

	grpcResp := &pb.GetUserBookmarkedThreadsResponse{
		Threads: pbThreads,
	}

	h.logger.Info("Successfully processed GetUserBookmarkedThreads request", zap.String("userID", req.UserId), zap.Int("bookmarkedThreadCount", len(pbThreads)))
	return grpcResp, nil
}

// IsItemReply handles the gRPC request to check if an item is a reply.
func (h *ContentGRPCHandler) IsItemReply(ctx context.Context, req *pb.IsItemReplyRequest) (*pb.IsItemReplyResponse, error) {
	h.logger.Info("Received IsItemReply request", zap.String("itemID", req.ItemId))

	if req.ItemId == "" {
		h.logger.Warn("IsItemReply request missing item ID")
		return nil, status.Error(codes.InvalidArgument, "item_id is required")
	}

	// Assuming ThreadService has the IsItemReply method
	isReply, err := h.threadService.IsItemReply(ctx, req.ItemId)
	if err != nil {
		h.logger.Error("Error calling IsItemReply service", zap.Error(err), zap.String("itemID", req.ItemId))
		// Handle specific errors like NotFound
		if err.Error() == "item not found" { // Or use errors.Is if the service returns a specific error type
			return nil, status.Errorf(codes.NotFound, "item with ID %s not found", req.ItemId)
		}
		return nil, status.Errorf(codes.Internal, "failed to check if item is reply: %v", err)
	}

	grpcResp := &pb.IsItemReplyResponse{
		IsReply: isReply,
	}

	h.logger.Info("Successfully processed IsItemReply request", zap.String("itemID", req.ItemId), zap.Bool("isReply", isReply))
	return grpcResp, nil
}

func (h *ContentGRPCHandler) GetLatestCommunityThreads(ctx context.Context, req *pb.GetLatestCommunityThreadsRequest) (*pb.GetLatestCommunityThreadsResponse, error) {
	h.logger.Info("Received GetLatestCommunityThreads request", zap.String("communityID", req.CommunityId))

	if req.CommunityId == "" {
		h.logger.Warn("GetLatestCommunityThreads request missing community ID")
		return nil, status.Error(codes.InvalidArgument, "community_id is required")
	}

	threadDisplays, err := h.contentService.GetLatestCommunityThreads(ctx, req.CommunityId)
	if err != nil {
		h.logger.Error("Error calling GetLatestCommunityThreads service", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to get latest community threads: %v", err)
	}

	var pbThreads []*pb.ThreadDisplay
	for _, td := range threadDisplays {
		pbThread, err := convertThreadDTOToProto(&td)
		if err != nil {
			h.logger.Error("Failed to convert thread DTO to proto", zap.Error(err), zap.String("threadID", td.ID))
			continue
		}
		pbThreads = append(pbThreads, pbThread)
	}

	h.logger.Info("Successfully processed GetLatestCommunityThreads request", zap.String("communityID", req.CommunityId), zap.Int("threadCount", len(pbThreads)))
	return &pb.GetLatestCommunityThreadsResponse{
		Threads: pbThreads,
	}, nil
}

func (h *ContentGRPCHandler) GetCommunityMediaItems(ctx context.Context, req *pb.GetCommunityMediaItemRequest) (*pb.GetCommunityMediaItemResponse, error) {
	h.logger.Info("Received GetCommunityMediaItems request", zap.String("communityID", req.CommunityId), zap.Int32("limit", req.Limit), zap.Int32("offset", req.Offset))

	if req.CommunityId == "" {
		h.logger.Warn("GetCommunityMediaItems request missing community ID")
		return nil, status.Error(codes.InvalidArgument, "community_id is required")
	}

	mediaItems, err := h.contentService.GetCommunityMediaItems(ctx, req.CommunityId, int(req.Limit), int(req.Offset))
	if err != nil {
		h.logger.Error("Error calling GetCommunityMediaItems service", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to get community media items: %v", err)
	}

	var pbMediaItems []*pb.CommunityThreadMediaItem
	for _, item := range mediaItems {
		pbMediaItems = append(pbMediaItems, &pb.CommunityThreadMediaItem{
			ThreadId:    item.ThreadID,
			CommunityId: item.CommunityID,
			MediaType:   item.MediaType,
			MediaUrl:    item.MediaURL,
		})
	}

	h.logger.Info("Successfully processed GetCommunityMediaItems request", zap.String("communityID", req.CommunityId), zap.Int("mediaCount", len(pbMediaItems)))
	return &pb.GetCommunityMediaItemResponse{
		Medias: pbMediaItems,
	}, nil
}

func (h *ContentGRPCHandler) GetTopCommunityThreads(ctx context.Context, req *pb.GetTopCommunityThreadsRequest) (*pb.GetTopCommunityThreadsResponse, error) {
	h.logger.Info("Received GetTopCommunityThreads request", zap.String("communityID", req.CommunityId))

	if req.CommunityId == "" {
		h.logger.Warn("GetTopCommunityThreads request missing community ID")
		return nil, status.Error(codes.InvalidArgument, "community_id is required")
	}

	threads, err := h.contentService.GetTopCommunityThreads(ctx, req.CommunityId)
	if err != nil {
		h.logger.Error("Error calling GetTopCommunityThreads service", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to get top community threads: %v", err)
	}

	var pbThreads []*pb.ThreadDisplay
	for _, thread := range threads {
		pbThread, err := convertThreadDTOToProto(&thread)
		if err != nil {
			h.logger.Error("Failed to convert thread DTO to proto", zap.Error(err), zap.String("threadID", thread.ID))
			continue
		}
		pbThreads = append(pbThreads, pbThread)
	}

	h.logger.Info("Successfully processed GetTopCommunityThreads request", zap.String("communityID", req.CommunityId), zap.Int("threadCount", len(pbThreads)))
	return &pb.GetTopCommunityThreadsResponse{
		Threads:    pbThreads,
	}, nil
}
