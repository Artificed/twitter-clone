export interface SuggestedUser {
  user_id: string;
  name: string;
  username: string;
  is_verified: boolean;
  profile_image_url: string;
  follower_count: number; 
}

export interface GetSuggestedUsersResponse {
  suggested_users: SuggestedUser[];
}

export {};
