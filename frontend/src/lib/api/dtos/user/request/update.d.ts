export interface UpdateUserRequest {
  name?: string;
  username?: string;
  email?: string;
  password?: string; 
  gender?: "male" | "female";
  profile_image?: File | null;
  banner_image?: File | null;
  date_of_birth?: string; 
  bio?: string;
  is_private?: boolean;
  subscribed_to_newsletter?: boolean;
}

export interface UpdateUserPinnedItemRequest {
  item_id: string;
}