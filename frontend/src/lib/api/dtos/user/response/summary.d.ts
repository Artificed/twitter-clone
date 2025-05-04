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

export {};
