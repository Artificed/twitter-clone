export interface UserSettingsDto {
  is_private: boolean;
  display_font_size: string;
  display_font_color: string; 
  is_active: boolean;
  notify_on_like: boolean;
  notify_on_repost: boolean;
  notify_on_follow: boolean;
  notify_on_mention: boolean;
  notify_on_community: boolean;
}

export interface GetUserSettingsResponse {
  settings: UserSettingsDto;
}

export interface ToggleResponse {
  is_enabled: boolean; 
}

export interface ToggleAccountActivationResponse {
  is_active: boolean;
}

export interface ToggleAccountPrivacyResponse {
  is_private: boolean;
}

export interface ToggleNotifyOnLikeResponse extends ToggleResponse {}
export interface ToggleNotifyOnRepostResponse extends ToggleResponse {}
export interface ToggleNotifyOnFollowResponse extends ToggleResponse {}
export interface ToggleNotifyOnMentionResponse extends ToggleResponse {}
export interface ToggleNotifyOnCommunityResponse extends ToggleResponse {}

export {};