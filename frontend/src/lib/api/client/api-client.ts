import axios, { AxiosError } from "axios";
import config from "../constants/config";
import type Response from "./response";

const axiosInstance = axios.create({
  baseURL: config.BACKEND_URL,
  withCredentials: true,
});

axiosInstance.interceptors.request.use((config) => {
  const authToken = localStorage.getItem("access_token");
  const refreshToken = localStorage.getItem("refresh_token");
  if (authToken) {
    config.headers["Authorization"] = `Bearer ${authToken}`;
  }
  if (refreshToken) {
    config.headers["x-refresh-token"] = refreshToken;
  }
  return config;
});

axiosInstance.interceptors.response.use(
  (response) => {
    const newAuthToken = response.headers['x-new-auth-token'];
    const newRefreshToken = response.headers['x-new-refresh-token'];

    if (newAuthToken) {
      localStorage.setItem("access_token", newAuthToken);
    }
    if (newRefreshToken) {
      localStorage.setItem("refresh_token", newRefreshToken);
    }

    return response;
  },
  (error) => {
    return Promise.reject(error);
  },
);

async function get<T>(url: string): Promise<Response<T>> {
  try {
    const response = await axiosInstance.get<T>(url);
    return {
      statusCode: response.status,
      payload: response.data,
    };
  } catch (error) {
    const axiosError = error as AxiosError;

    return {
      statusCode: axiosError.response?.status || 500,
      payload: {} as T,
      error: String(axiosError.response?.data) || "Unknown error occurred",
    };
  }
}

async function post<T, U>(url: string, data: U): Promise<Response<T>> {
  try {
    const response = await axiosInstance.post<T>(url, data);
    return {
      statusCode: response.status,
      payload: response.data,
    };
  } catch (error) {
    const axiosError = error as AxiosError;

    return {
      statusCode: axiosError.response?.status || 500,
      payload: {} as T,
      error: String(axiosError.response?.data) || "Unknown error occurred",
    };
  }
}

async function put<T, U>(url: string, data: U): Promise<Response<T>> {
  try {
    const response = await axiosInstance.put<T>(url, data);
    return {
      statusCode: response.status,
      payload: response.data,
    };
  } catch (error) {
    const axiosError = error as AxiosError;

    return {
      statusCode: axiosError.response?.status || 500,
      payload: {} as T,
      error: String(axiosError.response?.data) || "Unknown error occurred",
    };
  }
}

async function patch<T, U>(url: string, data: U): Promise<Response<T>> {
  try {
    const response = await axiosInstance.patch<T>(url, data);
    return {
      statusCode: response.status,
      payload: response.data,
    };
  } catch (error) {
    const axiosError = error as AxiosError;

    return {
      statusCode: axiosError.response?.status || 500,
      payload: {} as T,
      error: String(axiosError.response?.data) || "Unknown error occurred",
    };
  }
}

async function del<T, U>(url: string, data: U): Promise<Response<T>> {
  try {
    const response = await axiosInstance.delete<T>(url, data);
    return {
      statusCode: response.status,
      payload: response.data,
    };
  } catch (error) {
    const axiosError = error as AxiosError;

    return {
      statusCode: axiosError.response?.status || 500,
      payload: {} as T,
      error: String(axiosError.response?.data) || "Unknown error occurred",
    };
  }
}

async function upload<T>(
  url: string,
  formData: FormData,
): Promise<Response<T>> {
  try {
    const response = await axiosInstance.post<T>(url, formData, {
      headers: {
        "Content-Type": "multipart/form-data",
      },
    });
    return {
      statusCode: response.status,
      payload: response.data,
    };
  } catch (error) {
    const axiosError = error as AxiosError;

    return {
      statusCode: axiosError.response?.status || 500,
      payload: {} as T,
      error: String(axiosError.response?.data) || "Unknown error occurred",
    };
  }
}

const apiClient = {
  get,
  post,
  put,
  patch,
  delete: del,
  upload,
};

export default apiClient;
