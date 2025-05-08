export interface GetThreadDisplaysRequest {
  page: number;
  limit: number;
}

export interface GetUserBookmarkedThreadsRequest {
  user_id: string;
}

export interface GetTopCommunityThreadsRequest {
  community_id: string;
}

export interface GetCommunityMediaItemRequest {
  community_id: string;
  limit?: number;
  offset?: number;
}

export interface GetLatestCommunityThreadsRequest {
  community_id: string;
}