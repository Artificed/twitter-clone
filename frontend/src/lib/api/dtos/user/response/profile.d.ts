export interface UserProfileResponse {
  name: string;
  username: string;
  profile_image_url: string;
}

export interface GetUserProfileResponse {
  id: string;
  name: string;
  username: string;
  bio: string | null;
  profile_image_url: string | null;
  banner_image_url: string | null;
  is_verified: boolean;
  joined_at: string; 
  following_count: number;
  followers_count: number;
  posts_count: number;
  is_private: boolean;
  pinned_thread_id: string | null;
  pinned_reply_id: string | null;

  is_following: boolean | null;
  is_blocked: boolean | null;
  is_blocking_viewer: boolean | null;

  email: string | null;
  date_of_birth: string | null; 
  gender: string | null;
  subscribed_to_newsletter: boolean | null;

}

export {};