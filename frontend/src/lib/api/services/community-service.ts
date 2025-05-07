import apiClient from "../client/api-client";
import type Response from "../client/response";
import type {
  GetJoinedCommunitiesRequest,
  GetPendingJoinCommunitiesRequest,
  GetAllCommunitiesRequest,
  CreateJoinRequestRequest,
} from "../dtos/community/request/community.d";
import type {
  GetJoinedCommunitiesResponse,
  GetPendingJoinCommunitiesResponse,
  GetAllCommunitiesResponse,
  GetAllCommunityCategoriesResponse,
  CreateJoinRequestResponse,
} from "../dtos/community/response/community.d";

const getJoinedCommunities = async (
  params: GetJoinedCommunitiesRequest,
): Promise<Response<GetJoinedCommunitiesResponse>> => {
  const queryParams = new URLSearchParams();
  if (params.page) {
    queryParams.append("page", params.page.toString());
  }
  if (params.limit) {
    queryParams.append("limit", params.limit.toString());
  }
  const queryString = queryParams.toString();
  return apiClient.get<GetJoinedCommunitiesResponse>(
    `/communities/joined${queryString ? `?${queryString}` : ""}`,
  );
};

const getPendingJoinCommunities = async (
  params: GetPendingJoinCommunitiesRequest,
): Promise<Response<GetPendingJoinCommunitiesResponse>> => {
  const queryParams = new URLSearchParams();
  if (params.page) {
    queryParams.append("page", params.page.toString());
  }
  if (params.limit) {
    queryParams.append("limit", params.limit.toString());
  }
  const queryString = queryParams.toString();
  return apiClient.get<GetPendingJoinCommunitiesResponse>(
    `/communities/pending${queryString ? `?${queryString}` : ""}`,
  );
};

const getAllCommunities = async (
  params: GetAllCommunitiesRequest,
): Promise<Response<GetAllCommunitiesResponse>> => {
  const queryParams = new URLSearchParams();
  if (params.page) {
    queryParams.append("page", params.page.toString());
  }
  if (params.limit) {
    queryParams.append("limit", params.limit.toString());
  }
  const queryString = queryParams.toString();
  return apiClient.get<GetAllCommunitiesResponse>(
    `/communities/all${queryString ? `?${queryString}` : ""}`,
  );
};

const getAllCommunityCategories = async (
): Promise<Response<GetAllCommunityCategoriesResponse>> => {
  return apiClient.get<GetAllCommunityCategoriesResponse>("/communities/categories");
};

const createJoinRequest = async (
  payload: CreateJoinRequestRequest,
): Promise<Response<CreateJoinRequestResponse>> => {
  return apiClient.post<CreateJoinRequestResponse, CreateJoinRequestRequest>(
    "/communities/join-request",
    payload,
  );
};

const communityService = {
  getJoinedCommunities,
  getPendingJoinCommunities,
  getAllCommunities,
  getAllCommunityCategories,
  createJoinRequest,
};

export default communityService;
