import apiClient from "../client/api-client";
import type { GetThreadDisplaysRequest } from "../dtos/content/request/thread-display";
import type { GetThreadDisplaysResponse } from "../dtos/content/response/thread-display.d";
import type Response from "../client/response";

const getThreadDisplays = async (
  params: GetThreadDisplaysRequest
): Promise<Response<GetThreadDisplaysResponse>> => {
  const query = new URLSearchParams({
    page: params.page.toString(),
    limit: params.limit.toString(),
  }).toString();
  return apiClient.get<GetThreadDisplaysResponse>(`/content/threads?${query}`);
};

const contentService = {
  getThreadDisplays,
};

export default contentService;
