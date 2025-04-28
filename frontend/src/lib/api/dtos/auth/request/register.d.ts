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
  profile_image_url: string;
  banner_image_url: string;
  date_of_birth: string;
  security_question_data: SecurityQuestionData[];
  subscribed_to_newsletter: boolean;
}
