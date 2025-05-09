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

export interface CommunityDetails {
  id: string;
  name: string;
  description: string;
  logo_url: string;
  banner_url: string;
  rules: string;
  created_at: string;
  updated_at: string;
  categories: Category[];
}

export interface MemberSummary {
  id: string;
  name: string;
  username: string;
  email: string;
  profile_image_url: string;
  is_verified: boolean;
  role: string;
  follow_count: number;
}

export interface JoinRequest {
  id: string;
  community: CommunityDetails;
  user_summary: MemberSummary;
}

export interface GetCommunityDetailsResponse {
  community: CommunityDetails;
  member_count: number;
}

export interface GetCommunityMembersResponse {
  members: MemberSummary[];
  total: number;
}

export interface PromoteMemberResponse {
  status: string;
}

export interface DemoteModeratorResponse {
  status: string;
}

export interface UpdateJoinRequestStatusResponse {
  status: string;
}

export interface GetTopMembersResponse {
  top_members: MemberSummary[];
}

export interface GetCommunityAboutResponse {
  creator_name: string;
  creation_date: string;
  rules: string;
  moderators: MemberSummary[];
}

export interface GetJoinRequestsResponse {
  join_requests: JoinRequest[];
}

export interface GetCommunityCategoryResponse {
  categories: Category[];
}

export interface CommunityProposal {
  id: string;
  name: string;
  description: string;
  logo_url: string;
  banner_url: string;
  rules: string;
  categories: Category[];
  status: string; // e.g., "pending", "approved", "rejected"
  created_at: string;
  updated_at: string;
}

export interface CreateCommunityProposalResponse {
  proposal_id: string;
  status: string; // e.g., "pending_approval"
}

export interface GetCommunityProposalResponse {
  proposals: CommunityProposal[];
  // Add pagination fields if GetCommunityProposalRequest includes pagination
  // total: number;
  // page: number;
  // limit: number;
}

export interface UpdateCommunityProposalResponse {
  status: string; // e.g., "approved", "rejected"
  message?: string;
}

export {};
