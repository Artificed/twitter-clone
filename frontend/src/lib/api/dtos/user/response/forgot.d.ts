export interface SecurityQuestion {
    id: string;
    user_id: string;
    question: string;
    created_at: string;
    updated_at: string; 
  }

export interface GetSecurityQuestionByUserIdResponse {
    security_question: SecurityQuestion;
}

export interface VerifyEmailResponse {
  user_id: string;
  exists: boolean;
  message: string;
}

export interface VerifySecurityAnswerResponse {
  verified: boolean;
  message: string;
}

export interface UpdatePasswordResponse {
  success: boolean;
  message: string;
}

export {}