export interface UserSummary {
  id: string;
  name: string;
  username: string;
  profile_image_url: string;
}

export interface ThreadMedia {
  media_url: string;
  media_type: string;
}

export interface Hashtag {
  text: string;
}

export interface ThreadDisplay {
  id: string;
  user_id: string;
  user: UserSummary;
  content: string;
  created_at: string;
  is_advertisement: boolean;
  medias: ThreadMedia[];
  hashtags: Hashtag[];
  like_count: number;
  repost_count: number;
  comment_count: number;
}

export interface GetThreadDisplaysResponse {
  threads: ThreadDisplay[];
  has_more_data: boolean;
}

// get categories
export interface CategoryDTO {
  id: string;
  name: string;
}

export interface GetCategoriesResponse {
  categories: CategoryDTO[]; 
}