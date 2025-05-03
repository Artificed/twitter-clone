export interface UpdateUserResponse {
  id: string;
  name: string;
  username: string;
  bio?: string | null;
  profile_image_url: string;
  banner_image_url: string;
  is_verified: boolean;
  joined_at: Date; 
  following_count: number; 
  followers_count: number; 
  is_private: boolean;
  pinned_thread_id?: string | null;
  pinned_reply_id?: string | null;

  email?: string | null;
  date_of_birth?: Date | null;
  gender?: string | null;
  subscribed_to_newsletter?: boolean | null;

  is_following?: boolean | null;
  is_blocked?: boolean | null;
  is_blocking_viewer?: boolean | null;
}

export interface UpdateUserPinnedItemResponse {
  message: string;
}