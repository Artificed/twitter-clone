import apiClient from "../client/api-client";
import type { GetCommunityMediaItemRequest, GetLatestCommunityThreadsRequest, GetThreadDisplaysRequest, GetTopCommunityThreadsRequest } from "../dtos/content/request/thread-display";
import type {
  GetThreadDisplaysResponse,
  GetThreadDetailsResponse,
  GetUserPostsResponse, 
  GetUserRepliesResponse,
  GetUserLikedThreadsResponse, 
  GetUserThreadsWithMediaResponse,
  GetUserBookmarkedThreadsResponse,
  GetTopCommunityThreadsResponse,
  GetCommunityMediaItemResponse,
  GetLatestCommunityThreadsResponse,
} from "../dtos/content/response/thread-display.d";
import type { GetCategoriesResponse } from "../dtos/content/response/get-categories";
import type Response from "../client/response";

import type { CreateThreadFormData, CreateThreadRequest } from "../dtos/content/request/create-thread";
import type { CreateThreadResponse } from "../dtos/content/response/create-thread";
import { GetTrendingHashtagsRequest } from "../dtos/content/request/trending-hashtags";
import { GetTrendingHashtagsResponse } from "../dtos/content/response/trending-hashtags";

import type {
  LikeThreadRequest,
  UnlikeThreadRequest,
  RepostThreadRequest,
  UnrepostThreadRequest,
  BookmarkThreadRequest,
  UnbookmarkThreadRequest,
  DeleteThreadRequest,
  PinThreadRequest
} from "../dtos/content/request/interaction.d";
import type {
  LikeThreadResponse,
  UnlikeThreadResponse,
  RepostThreadResponse,
  UnrepostThreadResponse,
  BookmarkThreadResponse,
  UnbookmarkThreadResponse,
  DeleteThreadResponse,
  PinThreadResponse,
} from "../dtos/content/response/interaction.d";

import type {
  GetUserBookmarkedThreadsRequest,
} from "../dtos/content/request/thread-display.d";

const getThreadDisplays = async (
  params: GetThreadDisplaysRequest,
): Promise<Response<GetThreadDisplaysResponse>> => {
  const query = new URLSearchParams({
    page: params.page.toString(),
    limit: params.limit.toString(),
  }).toString();
  return apiClient.get<GetThreadDisplaysResponse>(`/content/threads?${query}`);
};

const getThreadDetails = async (
  threadId: string,
): Promise<Response<GetThreadDetailsResponse>> => {
  return apiClient.get<GetThreadDetailsResponse>(`/content/threads/${threadId}`);
};

const getCategories = async (): Promise<Response<GetCategoriesResponse>> => {
  return apiClient.get<GetCategoriesResponse>("/content/categories");
};

const createThread = async (
  data: CreateThreadFormData,
): Promise<Response<CreateThreadResponse>> => {
  const formData = new FormData();

  formData.append("content", data.content);
  formData.append("reply_permission", data.reply_permission);

  if (data.scheduled_post_time) {
    formData.append("scheduled_post_time", data.scheduled_post_time);
  }
  if (data.community_id) {
    formData.append("community_id", data.community_id);
  }

  if (data.category_ids) {
    formData.append("category_ids", data.category_ids); 
  }
  if (data.poll) {
    formData.append("poll", data.poll); 
  }
  if (data.parent_thread_id) { 
    formData.append("parent_thread_id", data.parent_thread_id);
  }

  if (data.medias) {
    for (let i = 0; i < data.medias.length; i++) {
      const file = data.medias[i];
      if (file instanceof File) { 
        formData.append("medias", file, file.name); 
      }
    }
  }

  return apiClient.upload<CreateThreadResponse>("/content/create-thread", formData);
};

const getTrendingHashtags = async (
  params?: GetTrendingHashtagsRequest, 
): Promise<Response<GetTrendingHashtagsResponse>> => {
  let query = "";
  if (params?.limit) {
    query = new URLSearchParams({
      limit: params.limit.toString(),
    }).toString();
  }
  const url = `/content/trending-hashtags${query ? `?${query}` : ""}`;
  return apiClient.get<GetTrendingHashtagsResponse>(url);
};

// --- Interaction Service Functions ---

const likeThread = async (
  data: LikeThreadRequest,
): Promise<Response<LikeThreadResponse>> => {
  return apiClient.post<LikeThreadResponse, LikeThreadRequest>("/content/threads/like", data);
};

const unlikeThread = async (
  data: UnlikeThreadRequest,
): Promise<Response<UnlikeThreadResponse>> => {
  return apiClient.post<UnlikeThreadResponse, UnlikeThreadRequest>("/content/threads/unlike", data);
};

const repostThread = async (
  data: RepostThreadRequest,
): Promise<Response<RepostThreadResponse>> => {
  return apiClient.post<RepostThreadResponse, RepostThreadRequest>("/content/threads/repost", data);
};

const unrepostThread = async (
  data: UnrepostThreadRequest,
): Promise<Response<UnrepostThreadResponse>> => {
  return apiClient.post<UnrepostThreadResponse, UnrepostThreadRequest>("/content/threads/unrepost", data);
};

const bookmarkThread = async (
  data: BookmarkThreadRequest,
): Promise<Response<BookmarkThreadResponse>> => {
  return apiClient.post<BookmarkThreadResponse, BookmarkThreadRequest>("/content/threads/bookmark", data);
};

const unbookmarkThread = async (
  data: UnbookmarkThreadRequest,
): Promise<Response<UnbookmarkThreadResponse>> => {
  return apiClient.post<UnbookmarkThreadResponse, UnbookmarkThreadRequest>("/content/threads/unbookmark", data);
};

const deleteThread = async (
  request: DeleteThreadRequest,
): Promise<Response<DeleteThreadResponse>> => {
  const url = `/content/threads/${request.thread_id}`;
  return apiClient.delete<DeleteThreadResponse>(url);
};

// --- User Profile Content Service Functions ---

const getUserPosts = async (
  userId: string,
): Promise<Response<GetUserPostsResponse>> => {
  return apiClient.get<GetUserPostsResponse>(`/users/${userId}/posts`);
};

const getUserReplies = async (
  userId: string,
): Promise<Response<GetUserRepliesResponse>> => {
  return apiClient.get<GetUserRepliesResponse>(`/users/${userId}/replies`);
};

const getUserLikedThreads = async (
  userId: string,
): Promise<Response<GetUserLikedThreadsResponse>> => {
  return apiClient.get<GetUserLikedThreadsResponse>(`/users/${userId}/likes`);
};

const getUserThreadsWithMedia = async (
  userId: string,
): Promise<Response<GetUserThreadsWithMediaResponse>> => {
  return apiClient.get<GetUserThreadsWithMediaResponse>(`/users/${userId}/media`);
};

const getUserBookmarkedThreads = async (
  params: GetUserBookmarkedThreadsRequest,
): Promise<Response<GetUserBookmarkedThreadsResponse>> => {
  return apiClient.get<GetUserBookmarkedThreadsResponse>(
    `/users/${params.user_id}/bookmarks`,
  );
};

const getTopCommunityThreads = async (
  params: GetTopCommunityThreadsRequest,
): Promise<Response<GetTopCommunityThreadsResponse>> => {
  const query = new URLSearchParams({
    community_id: params.community_id,
  }).toString();
  return apiClient.get<GetTopCommunityThreadsResponse>(`/content/top-community-threads?${query}`);
};

const getCommunityMediaItems = async (
  params: GetCommunityMediaItemRequest,
): Promise<Response<GetCommunityMediaItemResponse>> => {
  const query = new URLSearchParams({
    community_id: params.community_id,
    limit: params.limit?.toString() || "",
    offset: params.offset?.toString() || "",
  }).toString();
  return apiClient.get<GetCommunityMediaItemResponse>(`/content/community-media-items?${query}`);
};

const getLatestCommunityThreads = async (
  params: GetLatestCommunityThreadsRequest,
): Promise<Response<GetLatestCommunityThreadsResponse>> => {
  const query = new URLSearchParams({
    community_id: params.community_id,
  }).toString();
  return apiClient.get<GetLatestCommunityThreadsResponse>(`/content/latest-community-threads?${query}`);
};

const contentService = {
  getThreadDisplays,
  getThreadDetails,
  getCategories,
  createThread,
  getTrendingHashtags,
  likeThread,
  unlikeThread,
  repostThread,
  unrepostThread,
  bookmarkThread,
  unbookmarkThread,
  deleteThread,
  getUserPosts,
  getUserReplies,
  getUserLikedThreads,
  getUserThreadsWithMedia,
  getUserBookmarkedThreads,
  getTopCommunityThreads,
  getCommunityMediaItems,
  getLatestCommunityThreads,
};

export default contentService;
