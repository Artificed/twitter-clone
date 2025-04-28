import apiClient from "../client/api-client";
import type Response from "../client/response";
import type { LoginRequest } from "../dtos/auth/request/login";
import type { RegisterUserRequest } from "../dtos/auth/request/register";
import type { RegisterResponse } from "../dtos/auth/response/register";

const login = async (
  data: LoginRequest,
): Promise<Response<LoginUserResponse>> => {
  return apiClient.post<LoginUserResponse, LoginRequest>("/login", data);
};

const register = async (
  data: RegisterUserRequest,
): Promise<Response<RegisterResponse>> => {
  return apiClient.post<RegisterResponse, RegisterUserRequest>(
    "/register",
    data,
  );
};

const refresh = async (
  refreshToken: string,
): Promise<Response<LoginUserResponse>> => {
  return apiClient.post<LoginUserResponse, { refresh_token: string }>(
    "/refresh",
    { refresh_token: refreshToken },
  );
};

const authService = {
  login,
  register,
  refresh,
};

export default authService;
