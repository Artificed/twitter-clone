import { toastStore } from "$lib/stores/toastStore";
import { jwtDecode } from "jwt-decode";

export interface JwtPayload {
  exp?: number;
  iat?: number;
  sub?: string;
  is_admin?: boolean;
}

export class JwtUtil {
  static decode(token: string): JwtPayload | null {
    try {
      const result = jwtDecode(token);
      return result;
    } catch (e: unknown) {
      if (e instanceof Error) {
        toastStore.show("Failed to decode JWT!", e.message, "error");
      }
      return null;
    }
  }

  static getUserId(token: string): string {
    const payload = this.decode(token);
    return payload.sub
  }

  static isTokenExpired(token: string): boolean {
    const payload = this.decode(token);
    if (!payload || !payload.exp) return true;
    return payload.exp * 1000 < Date.now();
  }

  static isAdmin(token: string): boolean {
    const payload = this.decode(token);
    return !!payload?.is_admin;
  }
}
