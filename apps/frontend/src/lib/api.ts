/// <reference types="vite/client" />
import axios from 'axios';
import { Api } from '../api/api';

const TOKEN_STORAGE_KEY = 'assessment-auth-token';

export function getStoredToken(): string | null {
  try {
    return localStorage.getItem(TOKEN_STORAGE_KEY);
  } catch {
    return null;
  }
}

export function setStoredToken(token: string | null): void {
  try {
    if (token) {
      localStorage.setItem(TOKEN_STORAGE_KEY, token);
    } else {
      localStorage.removeItem(TOKEN_STORAGE_KEY);
    }
  } catch {
    // ignore storage errors
  }
}

const baseURL =
  (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/+$/, '') ||
  '/api';

export const api = new Api<string>({
  baseURL,
  securityWorker: (token) => {
    const activeToken = token ?? getStoredToken();
    return activeToken
      ? {
          headers: {
            Authorization: `Bearer ${activeToken}`,
          },
        }
      : {};
  },
});

const initialToken = getStoredToken();
if (initialToken) {
  api.setSecurityData(initialToken);
}

export function setApiToken(token: string | null): void {
  setStoredToken(token);
  api.setSecurityData(token);
}

export function getApiErrorMessage(
  err: unknown,
  fallback = 'Request failed. Please try again.'
): string {
  if (!err) return fallback;
  if (typeof err === 'string') return err;

  if (axios.isAxiosError(err)) {
    const data = err.response?.data as
      | { error?: string; message?: string }
      | undefined;
    if (data && typeof data === 'object') {
      if (typeof data.error === 'string' && data.error) return data.error;
      if (typeof data.message === 'string' && data.message) return data.message;
    }
    if (err.response?.status && err.response?.statusText) {
      return `${err.response.status} ${err.response.statusText}`;
    }
    return err.message || fallback;
  }

  if (err instanceof Error) return err.message || fallback;
  return fallback;
}

export function isApiUnauthorized(err: unknown): boolean {
  return axios.isAxiosError(err) && err.response?.status === 401;
}

export function isApiForbidden(err: unknown): boolean {
  return axios.isAxiosError(err) && err.response?.status === 403;
}
