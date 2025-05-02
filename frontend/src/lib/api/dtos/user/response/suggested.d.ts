export interface SuggestedUser {
  user_id: string;
  username: string;
  profile_image_url: string;
  follower_count: number; 
}

export interface GetSuggestedUsersResponse {
  suggested_users: SuggestedUser[];
}

export {};
