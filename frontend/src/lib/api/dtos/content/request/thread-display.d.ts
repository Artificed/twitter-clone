export interface GetThreadDisplaysRequest {
  page: number;
  limit: number;
}

export interface GetUserBookmarkedThreadsRequest {
  userId: string;
}

export interface GetTopCommunityThreadsRequest {
  communityId: string;
}

export interface GetCommunityMediaItemRequest {
  communityId: string;
  limit?: number;
  offset?: number;
}

export interface GetLatestCommunityThreadsRequest {
  communityId: string;
}