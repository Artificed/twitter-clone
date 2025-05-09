export interface UpdateUserBanResponseDto {
  success: boolean;
  message: string;
}

export interface PremiumRequestInfoDto {
  id: string;
  user_id: string;
  identity_card_number: number;
  reason: string;
  face_image_url: string;
  status: string;
  approve_at?: string;
  created_at: string;
  updated_at: string;
}

export interface GetAllPremiumRequestsResponseDto {
  premium_requests: PremiumRequestInfoDto[];
}

export interface ApprovePremiumRequestResponseDto {
  premium_request: PremiumRequestInfoDto;
}

export interface RejectPremiumRequestResponseDto {
  premium_request: PremiumRequestInfoDto;
}
