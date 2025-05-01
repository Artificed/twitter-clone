import apiClient from "../client/api-client";
import type { LoginRequest } from "../dtos/auth/request/login.d";
import type {
  GetOtpRequest,
  RegisterUserRequest,
} from "../dtos/auth/request/register.d";
import type { GoogleAuthResponse } from "../dtos/auth/response/google-auth.d";
import type { LoginUserResponse } from "../dtos/auth/response/login.d";
import type {
  GetOtpResponse,
  RegisterResponse,
} from "../dtos/auth/response/register.d";
import type Response from "../client/response";
import { UserProfileResponse } from "../dtos/auth/response/current-user";
import { JwtUtil } from "$lib/utils/jwt";
import { toastStore } from "$lib/stores/toastStore";

const login = async (
  data: LoginRequest,
): Promise<Response<LoginUserResponse>> => {
  return apiClient.post<LoginUserResponse, LoginRequest>("/auth/login", data);
};

const register = async (
  formData: FormData,
): Promise<Response<RegisterResponse>> => {
  return apiClient.upload<RegisterResponse>("/register", formData);
};

const registerWithObject = async (
  data: RegisterUserRequest,
): Promise<Response<RegisterResponse>> => {
  const formData = new FormData();
  formData.append("name", data.name);
  formData.append("username", data.username);
  formData.append("email", data.email);
  formData.append("password", data.password);
  formData.append("confirm_password", data.confirm_password);
  formData.append("gender", data.gender);
  formData.append("date_of_birth", data.date_of_birth);
  formData.append(
    "subscribed_to_newsletter",
    data.subscribed_to_newsletter.toString(),
  );
  formData.append("verification_code", data.verification_code);

  formData.append(
    "security_question_data",
    JSON.stringify(data.security_question_data),
  );

  return apiClient.upload<RegisterResponse>("/register", formData);
};

const refresh = async (
  refreshToken: string,
): Promise<Response<LoginUserResponse>> => {
  return apiClient.post<LoginUserResponse, { refresh_token: string }>(
    "/auth/refresh",
    { refresh_token: refreshToken },
  );
};

const getOtp = async (
  email: string,
  recaptchaToken: string,
): Promise<Response<GetOtpResponse>> => {
  const data: GetOtpRequest = {
    email,
    recaptcha_token: recaptchaToken,
  };

  return apiClient.post<GetOtpResponse, GetOtpRequest>("/auth/get-otp", data);
};

const initiateGoogleAuth = () => {
  const apiBaseUrl = import.meta.env.VITE_API_URL || "http://localhost:8080";
  window.location.href = `${apiBaseUrl}/auth/google/login`;
};

const googleAuthCallback = async (
  code: string,
): Promise<Response<GoogleAuthResponse>> => {
  return apiClient.post<GoogleAuthResponse, { code: string }>(
    "/auth/google/callback",
    { code },
  );
};

const getCurrentUserProfile = async (): Promise<
  Response<UserProfileResponse>
> => {
  return apiClient.get<UserProfileResponse>("/users/me");
};

const logout = () => {
  localStorage.removeItem("access_token");
  localStorage.removeItem("refresh_token");
  window.location.href = "/login";
};

const redirectAuthenticated = () => {
  window.location.href = "/home";
};

const checkAuthStatus = async (): Promise<{
  isAuthenticated: boolean;
  userProfile?: UserProfileResponse;
}> => {
  const accessToken = localStorage.getItem("access_token");

  if (!accessToken) {
    return { isAuthenticated: false };
  }

  if (!JwtUtil.isTokenExpired(accessToken)) {
    return { isAuthenticated: true };
  }

  const response = await getCurrentUserProfile();

  if (response.statusCode === 200 && response.payload) {
    return { isAuthenticated: true, userProfile: response.payload };
  } else if (response.statusCode === 401) {
    toastStore.show("Authentication Error!", response.error, "error");
    logout();
    return { isAuthenticated: false };
  } else {
    toastStore.show("Authentication Error!", response.error, "error");
    return { isAuthenticated: false };
  }
};

const authService = {
  login,
  register,
  registerWithObject,
  refresh,
  getOtp,
  initiateGoogleAuth,
  googleAuthCallback,
  getCurrentUserProfile,
  logout,
  checkAuthStatus,
  redirectAuthenticated,
};

export default authService;
