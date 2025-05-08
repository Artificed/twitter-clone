export interface UserSummary {
  id: string;
  name: string;
  username: string;
  is_verified: boolean; 
  profile_image_url: string;
}

export interface ThreadMedia {
  media_url: string;
  media_type: string;
}

export interface Hashtag {
  text: string;
}

export interface PollOptionDisplay {
  id: string;
  option_text: string;
  vote_count: number;
}

export interface PollDisplay {
  id: string;
  ends_at: string;
  options: PollOptionDisplay[];
  total_votes: number;
  user_has_voted: boolean;
  user_voted_option_id?: string;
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
  poll_data?: PollDisplay;
  is_liked_by_user: boolean;
  is_bookmarked_by_user: boolean; 
  is_reposted_by_user: boolean;
  is_commented_by_user: boolean;
  categories: string[];
  parent_thread_id?: string; 
  is_pinned: boolean;        
}

export interface GetThreadDisplaysResponse {
  threads: ThreadDisplay[];
  has_more_data: boolean;
}

export interface GetThreadDetailsResponse {
  thread: ThreadDisplay;
  replies: ThreadDisplay[];
}

export interface GetUserPostsResponse {
  threads: ThreadDisplay[];
}

export interface GetUserRepliesResponse {
  threads: ThreadDisplay[];
}

export interface GetUserLikedThreadsResponse {
  threads: ThreadDisplay[];
}

export interface UserThreadMediaItem {
  thread_id: string;
  user_id: string;
  media_type: string;
  media_url: string;
}

export interface GetUserThreadsWithMediaResponse {
  items: UserThreadMediaItem[];
}

export interface GetUserBookmarkedThreadsResponse {
  threads: ThreadDisplay[];
}

export interface CommunityThreadMediaItem {
  thread_id: string;
  community_id: string;
  media_type: string;
  media_url: string;
}

export interface GetTopCommunityThreadsResponse {
  threads: ThreadDisplay[];
}

export interface GetCommunityMediaItemResponse {
  medias: CommunityThreadMediaItem[];
}

export interface GetLatestCommunityThreadsResponse {
  threads: ThreadDisplay[];
}

export {};