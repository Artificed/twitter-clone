import apiClient from "../client/api-client";
import type Response from "../client/response";
import type { GetSuggestedUsersRequest } from "../dtos/user/request/suggested";
import type { GetSuggestedUsersResponse } from "../dtos/user/response/suggested";
import type { GetUserProfileRequestParams } from "../dtos/user/request/profile";
import type { GetUserProfileResponse } from "../dtos/user/response/profile";

const getSuggestedUsers = async (
  params?: GetSuggestedUsersRequest,
): Promise<Response<GetSuggestedUsersResponse>> => {
  return apiClient.get<GetSuggestedUsersResponse>("/users/suggested");
};

const getUserProfile = async (
  params: GetUserProfileRequestParams,
): Promise<Response<GetUserProfileResponse>> => {
  return apiClient.get<GetUserProfileResponse>(
    `/users/profile/${params.user_id}`,
  );
};

const userService = {
  getSuggestedUsers,
  getUserProfile,
};

export default userService;