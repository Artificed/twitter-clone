export interface UpdateUserBanRequestDto {
  is_banned: boolean;
}

export interface ApprovePremiumRequestDto {
  request_id: string;
}

export interface RejectPremiumRequestDto {
  request_id: string;
}