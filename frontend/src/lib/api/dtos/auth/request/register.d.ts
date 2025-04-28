export interface SecurityQuestionData {
  question: string;
  answer: string;
}

export interface RegisterUserRequest {
  name: string;
  username: string;
  email: string;
  password: string;
  confirm_password: string;
  gender: string;
  date_of_birth: string;
  security_question_data: SecurityQuestionData[];
  subscribed_to_newsletter: boolean;
  verification_code: string;
}

export interface RegisterUserFormData {
  name: string;
  username: string;
  email: string;
  password: string;
  confirm_password: string;
  gender: string;
  profile_image?: File;
  banner_image?: File;
  date_of_birth: string;
  security_question_data: string;
  subscribed_to_newsletter: boolean | string;
  verification_code: string;
}

export interface GetOtpRequest {
  email: string;
  recaptcha_token: string;
}
