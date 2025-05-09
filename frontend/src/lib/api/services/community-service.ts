import apiClient from "../client/api-client";
import type Response from "../client/response";
import type {
  GetJoinedCommunitiesRequest,
  GetPendingJoinCommunitiesRequest,
  GetAllCommunitiesRequest,
  CreateJoinRequestRequest,
  GetCommunityDetailsRequest,
  GetCommunityMembersRequest,
  PromoteMemberRequest,
  DemoteModeratorRequest,
  UpdateJoinRequestStatusRequest,
  GetTopMembersRequest,
  GetCommunityAboutRequest,
  GetJoinRequestsRequest,
  GetCommunityCategoryRequest,
  CreateCommunityProposalRequest,
  GetCommunityProposalRequest,
  UpdateCommunityProposalRequest,
} from "../dtos/community/request/community.d";
import type {
  GetJoinedCommunitiesResponse,
  GetPendingJoinCommunitiesResponse,
  GetAllCommunitiesResponse,
  GetAllCommunityCategoriesResponse,
  CreateJoinRequestResponse,
  GetCommunityDetailsResponse,
  GetCommunityMembersResponse,
  PromoteMemberResponse,
  DemoteModeratorResponse,
  UpdateJoinRequestStatusResponse,
  GetTopMembersResponse,
  GetCommunityAboutResponse,
  GetJoinRequestsResponse,
  GetCommunityCategoryResponse,
  CreateCommunityProposalResponse,
  GetCommunityProposalResponse,
  UpdateCommunityProposalResponse,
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

const getCommunityDetails = async (
  params: GetCommunityDetailsRequest,
): Promise<Response<GetCommunityDetailsResponse>> => {
  return apiClient.get<GetCommunityDetailsResponse>(
    `/communities/details/${params.community_id}`,
  );
};

const getCommunityMembers = async (
  params: GetCommunityMembersRequest,
): Promise<Response<GetCommunityMembersResponse>> => {
  const queryParams = new URLSearchParams();
  if (params.limit) {
    queryParams.append("limit", params.limit.toString());
  }
  if (params.offset) {
    queryParams.append("offset", params.offset.toString());
  }
  const queryString = queryParams.toString();
  return apiClient.get<GetCommunityMembersResponse>(
    `/communities/members/${params.community_id}${queryString ? `?${queryString}` : ""}`,
  );
};

const promoteMember = async (
  payload: PromoteMemberRequest,
): Promise<Response<PromoteMemberResponse>> => {
  return apiClient.post<PromoteMemberResponse, PromoteMemberRequest>(
    "/communities/promote",
    payload,
  );
};

const demoteModerator = async (
  payload: DemoteModeratorRequest,
): Promise<Response<DemoteModeratorResponse>> => {
  return apiClient.post<DemoteModeratorResponse, DemoteModeratorRequest>(
    "/communities/demote",
    payload,
  );
};

const updateJoinRequestStatus = async (
  payload: UpdateJoinRequestStatusRequest,
): Promise<Response<UpdateJoinRequestStatusResponse>> => {
  return apiClient.post<UpdateJoinRequestStatusResponse, UpdateJoinRequestStatusRequest>(
    "/communities/join-requests/status",
    payload,
  );
};

const getTopMembers = async (
  params: GetTopMembersRequest,
): Promise<Response<GetTopMembersResponse>> => {
  return apiClient.get<GetTopMembersResponse>(
    `/communities/top-members/${params.community_id}`,
  );
};

const getCommunityAbout = async (
  params: GetCommunityAboutRequest,
): Promise<Response<GetCommunityAboutResponse>> => {
  return apiClient.get<GetCommunityAboutResponse>(
    `/communities/about/${params.community_id}`,
  );
};

const getJoinRequests = async (
  params: GetJoinRequestsRequest,
): Promise<Response<GetJoinRequestsResponse>> => {
  return apiClient.get<GetJoinRequestsResponse>(
    `/communities/join-requests/${params.community_id}`,
  );
};

const getCommunityCategory = async (
): Promise<Response<GetCommunityCategoryResponse>> => {
  return apiClient.get<GetCommunityCategoryResponse>(
    `/communities/community-category`,
  );
};

const createCommunityProposal = async (
  payload: CreateCommunityProposalRequest,
): Promise<Response<CreateCommunityProposalResponse>> => {
  const formData = new FormData();
  formData.append("name", payload.name);
  formData.append("description", payload.description);
  formData.append("rules", payload.rules);
  formData.append("category_ids_string", JSON.stringify(payload.category_ids));

  if (payload.logo_file) {
    formData.append("logo_file", payload.logo_file);
  }
  if (payload.banner_file) {
    formData.append("banner_file", payload.banner_file);
  }

  return apiClient.upload<CreateCommunityProposalResponse>(
    "/communities/proposals",
    formData,
  );
};

const getCommunityProposal = async (
): Promise<Response<GetCommunityProposalResponse>> => {
  return apiClient.get<GetCommunityProposalResponse>(
    `/communities/proposals`,
  );
};

const updateCommunityProposal = async (
  proposalId: string,
  payload: UpdateCommunityProposalRequest,
): Promise<Response<UpdateCommunityProposalResponse>> => {
  return apiClient.patch<UpdateCommunityProposalResponse, UpdateCommunityProposalRequest>(
    `/communities/proposals/${proposalId}/status`,
    payload,
  );
};

const communityService = {
  getJoinedCommunities,
  getPendingJoinCommunities,
  getAllCommunities,
  getAllCommunityCategories,
  createJoinRequest,
  getCommunityDetails,
  getCommunityMembers,
  promoteMember,
  demoteModerator,
  updateJoinRequestStatus,
  getTopMembers,
  getCommunityAbout,
  getJoinRequests,
  getCommunityCategory,
  createCommunityProposal,
  getCommunityProposal,
  updateCommunityProposal,
};

export default communityService;
