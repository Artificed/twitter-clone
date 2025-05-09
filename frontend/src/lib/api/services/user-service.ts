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
  GetBlockedUserSummariesResponse,
} from "../dtos/user/response/relationship";
import { GetAllUsersResponse } from "../dtos/user/response/summary";
import type {
  GetUserSettingsResponse,
  ToggleAccountActivationResponse,
  ToggleAccountPrivacyResponse,
  ToggleNotifyOnLikeResponse,
  ToggleNotifyOnRepostResponse,
  ToggleNotifyOnFollowResponse,
  ToggleNotifyOnMentionResponse,
  ToggleNotifyOnCommunityResponse,
} from "../dtos/user/response/settings";
import type { CreatePremiumRequestDto } from "../dtos/user/request/premium";
import type { CreatePremiumRequestResponseDto } from "../dtos/user/response/premium";
import type { GetSecurityQuestionByUserIdRequestParams, UpdatePasswordRequestBody, VerifyEmailRequestParams, VerifySecurityAnswerRequestBody } from "../dtos/user/request/forgot";
import type { GetSecurityQuestionByUserIdResponse, UpdatePasswordResponse, VerifyEmailResponse, VerifySecurityAnswerResponse } from "../dtos/user/response/forgot";
import type { GetAllUserDetailsResponse } from "../dtos/user/response/summary";
import type { 
  UpdateUserBanRequestDto, 
  ApprovePremiumRequestDto, 
  RejectPremiumRequestDto 
} from "../dtos/user/request/admin";
import type { 
  UpdateUserBanResponseDto, 
  GetAllPremiumRequestsResponseDto,
  ApprovePremiumRequestResponseDto,
  RejectPremiumRequestResponseDto 
} from "../dtos/user/response/admin";

const getAllUsers = async (): Promise<Response<GetAllUsersResponse>> => {
  return apiClient.get<GetAllUsersResponse>("/users/all");
}

const getAllUserDetails = async (): Promise<Response<GetAllUserDetailsResponse>> => {
  return apiClient.get<GetAllUserDetailsResponse>("/users/all/details");
};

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

const getUserSettings = async (): Promise<Response<GetUserSettingsResponse>> => {
  return apiClient.get<GetUserSettingsResponse>("/users/me/settings/all");
};

const toggleAccountPrivacy = async (): Promise<Response<ToggleAccountPrivacyResponse>> => {
  return apiClient.patch<ToggleAccountPrivacyResponse, null>("/users/me/settings/privacy", null);
};

const toggleAccountActivation = async (): Promise<Response<ToggleAccountActivationResponse>> => {
  return apiClient.patch<ToggleAccountActivationResponse, null>("/users/me/settings/activation", null);
};

const toggleNotifyOnLike = async (): Promise<Response<ToggleNotifyOnLikeResponse>> => {
  return apiClient.patch<ToggleNotifyOnLikeResponse, null>("/users/me/settings/notify/like", null);
};

const toggleNotifyOnRepost = async (): Promise<Response<ToggleNotifyOnRepostResponse>> => {
  return apiClient.patch<ToggleNotifyOnRepostResponse, null>("/users/me/settings/notify/repost", null);
};

const toggleNotifyOnFollow = async (): Promise<Response<ToggleNotifyOnFollowResponse>> => {
  return apiClient.patch<ToggleNotifyOnFollowResponse, null>("/users/me/settings/notify/follow", null);
};

const toggleNotifyOnMention = async (): Promise<Response<ToggleNotifyOnMentionResponse>> => {
  return apiClient.patch<ToggleNotifyOnMentionResponse, null>("/users/me/settings/notify/mention", null);
};

const toggleNotifyOnCommunity = async (): Promise<Response<ToggleNotifyOnCommunityResponse>> => {
  return apiClient.patch<ToggleNotifyOnCommunityResponse, null>("/users/me/settings/notify/community", null);
};

const createPremiumRequest = async (
  data: CreatePremiumRequestDto,
): Promise<Response<CreatePremiumRequestResponseDto>> => {
  const formData = new FormData();
  formData.append("identity_card_number", data.identity_card_number.toString());
  formData.append("reason", data.reason);
  formData.append("face_image", data.face_image);

  return apiClient.upload<CreatePremiumRequestResponseDto>(
    "/users/me/premium/request",
    formData,
  );
};

const getBlockedUserSummaries = async (): Promise<Response<GetBlockedUserSummariesResponse>> => {
  return apiClient.get<GetBlockedUserSummariesResponse>("/users/me/blocked-users");
}

const getSecurityQuestionByUserId = async (
  params: GetSecurityQuestionByUserIdRequestParams,
): Promise<Response<GetSecurityQuestionByUserIdResponse>> => {
  return apiClient.get<GetSecurityQuestionByUserIdResponse>(
    `/${params.user_id}/security-question`,
  );
};

const verifyEmail = async (
  params: VerifyEmailRequestParams,
): Promise<Response<VerifyEmailResponse>> => {
  return apiClient.get<VerifyEmailResponse>(
    `/users/verify-email?email=${params.email}`,
  );
};

const verifySecurityAnswer = async (
  body: VerifySecurityAnswerRequestBody,
): Promise<Response<VerifySecurityAnswerResponse>> => {
  return apiClient.post<VerifySecurityAnswerResponse, VerifySecurityAnswerRequestBody>(
    "/users/verify-security-answer",
    body,
  );
};

const updatePassword = async (
  body: UpdatePasswordRequestBody,
): Promise<Response<UpdatePasswordResponse>> => {
  return apiClient.patch<UpdatePasswordResponse, UpdatePasswordRequestBody>(
    "/users/update-password",
    body,
  );
};

const updateUserBan = async (
  userId: string,
  data: UpdateUserBanRequestDto,
): Promise<Response<UpdateUserBanResponseDto>> => {
  return apiClient.patch<UpdateUserBanResponseDto, UpdateUserBanRequestDto>(
    `/users/${userId}/ban`,
    data,
  );
};

const getAllPremiumRequests = async (): Promise<Response<GetAllPremiumRequestsResponseDto>> => {
  return apiClient.get<GetAllPremiumRequestsResponseDto>("/users/get-all-premium-requests");
};

const approvePremiumRequest = async (
  data: ApprovePremiumRequestDto,
): Promise<Response<ApprovePremiumRequestResponseDto>> => {
  return apiClient.post<ApprovePremiumRequestResponseDto, ApprovePremiumRequestDto>(
    "/users/approve-premium",
    data,
  );
};

const rejectPremiumRequest = async (
  data: RejectPremiumRequestDto,
): Promise<Response<RejectPremiumRequestResponseDto>> => {
  return apiClient.post<RejectPremiumRequestResponseDto, RejectPremiumRequestDto>(
    "/users/reject-premium",
    data,
  );
};

const userService = {
  getAllUsers,
  getAllUserDetails,
  getSuggestedUsers,
  getUserProfile,
  updateUser,
  updateUserPinnedItem,
  toggleFollow,
  toggleBlock,
  reportUser,
  getUserSettings,
  toggleAccountPrivacy,
  toggleAccountActivation,
  toggleNotifyOnLike,
  toggleNotifyOnRepost,
  toggleNotifyOnFollow,
  toggleNotifyOnMention,
  toggleNotifyOnCommunity,
  createPremiumRequest,
  getBlockedUserSummaries,
  getSecurityQuestionByUserId,
  verifyEmail,
  verifySecurityAnswer,
  updatePassword,
  updateUserBan,
  getAllPremiumRequests,
  approvePremiumRequest,
  rejectPremiumRequest,
};

export default userService;