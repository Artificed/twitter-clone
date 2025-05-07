export interface Category {
  id: string;
  name: string;
}

export interface CommunityPreview {
  id: string;
  name: string;
  description: string;
  logo_url: string;
  categories: Category[];
}

export interface PaginatedCommunitiesResponse {
  communities: CommunityPreview[];
  total: number;
  page: number;
  limit: number;
}

export interface GetJoinedCommunitiesResponse extends PaginatedCommunitiesResponse {}

export interface GetPendingJoinCommunitiesResponse extends PaginatedCommunitiesResponse {}

export interface GetAllCommunitiesResponse extends PaginatedCommunitiesResponse {}

export interface GetAllCommunityCategoriesResponse {
  categories: Category[];
}

export interface CreateJoinRequestResponse {
  request_id: string;
}

export {};
