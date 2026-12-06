/// <reference types="vite/client" />
import axios from 'axios';
import { Api } from '../api/api';
const TOKEN_STORAGE_KEY = 'assessment-auth-token';
export function getStoredToken() {
    try {
        return localStorage.getItem(TOKEN_STORAGE_KEY);
    }
    catch {
        return null;
    }
}
export function setStoredToken(token) {
    try {
        if (token) {
            localStorage.setItem(TOKEN_STORAGE_KEY, token);
        }
        else {
            localStorage.removeItem(TOKEN_STORAGE_KEY);
        }
    }
    catch {
        // ignore storage errors
    }
}
const baseURL = import.meta.env.VITE_API_BASE_URL?.replace(/\/+$/, '') ||
    '/api';
export const api = new Api({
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
export function setApiToken(token) {
    setStoredToken(token);
    api.setSecurityData(token);
}
export function getApiErrorMessage(err, fallback = 'Request failed. Please try again.') {
    if (!err)
        return fallback;
    if (typeof err === 'string')
        return err;
    if (axios.isAxiosError(err)) {
        const data = err.response?.data;
        if (data && typeof data === 'object') {
            if (typeof data.error === 'string' && data.error)
                return data.error;
            if (typeof data.message === 'string' && data.message)
                return data.message;
        }
        if (err.response?.status && err.response?.statusText) {
            return `${err.response.status} ${err.response.statusText}`;
        }
        return err.message || fallback;
    }
    if (err instanceof Error)
        return err.message || fallback;
    return fallback;
}
export function isApiUnauthorized(err) {
    return axios.isAxiosError(err) && err.response?.status === 401;
}
export function isApiForbidden(err) {
    return axios.isAxiosError(err) && err.response?.status === 403;
}
