import apiClient from "../client/api-client";
import type Response from "../client/response";
import type { GetSuggestedUsersRequest } from "../dtos/user/request/suggested";
import type { GetSuggestedUsersResponse } from "../dtos/user/response/suggested";
import type { GetUserProfileRequestParams } from "../dtos/user/request/profile";
import type { GetUserProfileResponse } from "../dtos/user/response/profile";
import type { UpdateUserRequest, UpdateUserPinnedItemRequest } from "../dtos/user/request/update";
import type { UpdateUserResponse, UpdateUserPinnedItemResponse } from "../dtos/user/response/update";
import type {
  ToggleFollowRequestParams,
  ToggleBlockRequestParams,
  ReportUserRequestParams,
  ReportUserRequestBody,
} from "../dtos/user/request/relationship";
import type {
  ToggleFollowResponse,
  ToggleBlockResponse,
  ReportUserResponse,
} from "../dtos/user/response/relationship";
import { GetAllUsersResponse } from "../dtos/user/response/summary";

const getAllUsers = async (): Promise<Response<GetAllUsersResponse>> => {
  return apiClient.get<GetAllUsersResponse>("/users/all");
}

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

const updateUser = async (
  data: UpdateUserRequest,
): Promise<Response<UpdateUserResponse>> => {
  const formData = new FormData();

  if (data.name !== undefined) formData.append("name", data.name);
  if (data.username !== undefined) formData.append("username", data.username);
  if (data.email !== undefined) formData.append("email", data.email);
  if (data.password !== undefined) formData.append("password", data.password);
  if (data.gender !== undefined) formData.append("gender", data.gender);
  if (data.date_of_birth !== undefined)
    formData.append("date_of_birth", data.date_of_birth);
  if (data.bio !== undefined) formData.append("bio", data.bio);
  if (data.is_private !== undefined)
    formData.append("is_private", data.is_private.toString());
  if (data.subscribed_to_newsletter !== undefined)
    formData.append(
      "subscribed_to_newsletter",
      data.subscribed_to_newsletter.toString(),
    );

  if (data.profile_image) {
    formData.append("profile_image", data.profile_image);
  }
  if (data.banner_image) {
    formData.append("banner_image", data.banner_image);
  }

  return apiClient.upload<UpdateUserResponse>("/users/update-profile", formData);
};

const updateUserPinnedItem = async (
  data: UpdateUserPinnedItemRequest,
): Promise<Response<UpdateUserPinnedItemResponse>> => {
  return apiClient.patch<UpdateUserPinnedItemResponse, UpdateUserPinnedItemRequest>("/users/me/pin", data);
};

const toggleFollow = async (
  params: ToggleFollowRequestParams,
): Promise<Response<ToggleFollowResponse>> => {
  return apiClient.post<ToggleFollowResponse, null>(
    `/users/${params.target_user_id}/toggle-follow`,
    null,
  );
};

const toggleBlock = async (
  params: ToggleBlockRequestParams,
): Promise<Response<ToggleBlockResponse>> => {
  return apiClient.post<ToggleBlockResponse, null>(
    `/users/${params.target_user_id}/toggle-block`,
    null,
  );
};

const reportUser = async (
  params: ReportUserRequestParams,
  body: ReportUserRequestBody,
): Promise<Response<ReportUserResponse>> => {
  return apiClient.post<ReportUserResponse, ReportUserRequestBody>(
    `/users/${params.target_user_id}/report`,
    body,
  );
};

const userService = {
  getAllUsers,
  getSuggestedUsers,
  getUserProfile,
  updateUser,
  updateUserPinnedItem,
  toggleFollow, 
  toggleBlock, 
  reportUser, 
};

export default userService;