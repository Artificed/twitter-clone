export interface RegisterResponse {
  id: string;
  name: string;
  username: string;
  email: string;
  gender: string;
  profile_image_url: string;
  banner_image_url: string;
  date_of_birth: Timestamp;
  bio: string;
  is_admin: boolean;
  is_verified: boolean;
  is_active: boolean;
  is_banned: boolean;
  is_private: boolean;
  pinned_thread_id: string;
  pinned_reply_id: string;
  created_at: Timestamp;
  updated_at: Timestamp;
  last_login_at: Timestamp;
  subscribed_to_newsletter: boolean;
}

export interface GetOtpResponse {
  success: boolean
}