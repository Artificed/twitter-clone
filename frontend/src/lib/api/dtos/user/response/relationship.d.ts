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
