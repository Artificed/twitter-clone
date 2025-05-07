export interface PaginationRequest {
  page?: number;
  limit?: number;
}

export interface GetJoinedCommunitiesRequest extends PaginationRequest {}

export interface GetPendingJoinCommunitiesRequest extends PaginationRequest {}

export interface GetAllCommunitiesRequest extends PaginationRequest {}

export interface GetAllCommunityCategoriesRequest {}

export interface CreateJoinRequestRequest {
  community_id: string;
}

export {};
