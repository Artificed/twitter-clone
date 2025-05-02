import apiClient from "../client/api-client";
import type Response from "../client/response";
import type { GetSuggestedUsersRequest } from "../dtos/user/request/suggested";
import type { GetSuggestedUsersResponse } from "../dtos/user/response/suggested";


const getSuggestedUsers = async (
  params?: GetSuggestedUsersRequest,
): Promise<Response<GetSuggestedUsersResponse>> => {
  return apiClient.get<GetSuggestedUsersResponse>("/users/suggested");
};

const userService = {
  getSuggestedUsers,
};

export default userService;
