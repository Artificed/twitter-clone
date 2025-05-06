import { UserSummaryDto } from "./summary";

export interface ToggleFollowResponse {
  is_following: boolean;
}

export interface ToggleBlockResponse {
  is_blocking: boolean;
}

export interface ReportUserResponse {
  success: boolean;
  message?: string;
}

export interface GetBlockedUserSummariesResponse {
  blocked_users: UserSummaryDto[]
}

export {}