export interface GetSecurityQuestionByUserIdRequestParams {
    user_id: string;
  }
  
  export interface VerifyEmailRequestParams {
    email: string;
  }
  
  export interface VerifySecurityAnswerRequestBody {
    email: string;
    answer: string;
  }
  
  export interface UpdatePasswordRequestBody {
    email: string;
    new_password: string;
  }

export {}