export interface UserSummaryDto {
  user_id: string;
  name: string;
  username: string;
  is_verified: boolean;
  profile_image_url: string;
}

export interface GetAllUsersResponse {
  users: UserSummaryDto[];
}

export interface UserDetailsDTO {
  id: string;
  name: string;
  username: string;
  email: string;
  profile_image_url: string;
  is_verified: boolean;
  is_banned: boolean;
  subscribed_to_newsletter: boolean;
}

export interface GetAllUserDetailsResponse {
  users: UserDetailsDTO[];
}

export {};
