import apiClient from "../client/api-client";
import type { GetThreadDisplaysRequest } from "../dtos/content/request/thread-display";
import type { GetThreadDisplaysResponse } from "../dtos/content/response/thread-display.d";
import type { GetCategoriesResponse } from "../dtos/content/response/get-categories";
import type Response from "../client/response";

import type { CreateThreadFormData, CreateThreadRequest } from "../dtos/content/request/create-thread";
import type { CreateThreadResponse } from "../dtos/content/response/create-thread";
import { GetTrendingHashtagsRequest } from "../dtos/content/request/trending-hashtags";
import { GetTrendingHashtagsResponse } from "../dtos/content/response/trending-hashtags";

const getThreadDisplays = async (
  params: GetThreadDisplaysRequest,
): Promise<Response<GetThreadDisplaysResponse>> => {
  const query = new URLSearchParams({
    page: params.page.toString(),
    limit: params.limit.toString(),
  }).toString();
  return apiClient.get<GetThreadDisplaysResponse>(`/content/threads?${query}`);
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

const contentService = {
  getThreadDisplays,
  getCategories,
  createThread,
  getTrendingHashtags,
};

export default contentService;
