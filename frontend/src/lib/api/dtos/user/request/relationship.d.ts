export interface ToggleFollowRequestParams {
  target_user_id: string;
}

export interface ToggleBlockRequestParams {
  target_user_id: string;
}

export interface ReportUserRequestParams {
  target_user_id: string;
}

export interface ReportUserRequestBody {
  reason: string;
}
