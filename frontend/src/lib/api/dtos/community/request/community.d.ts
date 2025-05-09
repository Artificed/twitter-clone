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

export interface GetCommunityDetailsRequest {
  community_id: string;
}

export interface GetCommunityMembersRequest {
  community_id: string;
  limit?: number;
  offset?: number;
}

export interface PromoteMemberRequest {
  community_id: string;
  user_id: string;
}

export interface DemoteModeratorRequest {
  community_id: string;
  user_id: string;
}

export interface UpdateJoinRequestStatusRequest {
  request_id: string;
  status: string;
}

export interface GetTopMembersRequest {
  community_id: string;
}

export interface GetCommunityAboutRequest {
  community_id: string;
}

export interface GetJoinRequestsRequest {
  community_id: string;
}

export interface GetCommunityCategoryRequest {
  // No parameters needed for now
}

export interface CreateCommunityProposalRequest {
  name: string;
  description: string;
  rules: string;
  category_ids: string[]; // Will be stringified before sending
  logo_file?: File;
  banner_file?: File;
}

export interface GetCommunityProposalRequest {
  // No parameters needed for now, assuming fetching all proposals.
  // Add pagination if needed: PaginationRequest
}

export interface UpdateCommunityProposalRequest {
  // proposal_id is part of the URL path, but approved status is in the body
  approved: boolean;
}

export {};
