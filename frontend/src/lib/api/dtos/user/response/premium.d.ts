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

export interface CreatePremiumRequestResponseDto {
  premium_request: PremiumRequestInfoDto;
}

export {}