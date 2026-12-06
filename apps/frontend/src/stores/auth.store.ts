import { createStore } from 'zustand/vanilla';
import type { ModelUser } from '../api/api';
import {
  api,
  getApiErrorMessage,
  getStoredToken,
  isApiUnauthorized,
  setApiToken,
} from '../lib/api';
import { createSvelteStore } from '../lib/zustand.svelte';
import type { SessionUser, UserRole } from '../types';

const SESSION_STORAGE_KEY = 'assessment-session-v1';

function mapUserToSession(user: ModelUser, role: UserRole): SessionUser {
  return {
    id: user.id,
    name: user.full_name || user.email?.split('@')[0] || 'User',
    email: user.email || '',
    role,
  };
}

function restoreLocalSession(): SessionUser | null {
  try {
    const raw = localStorage.getItem(SESSION_STORAGE_KEY);
    if (raw && getStoredToken()) {
      return JSON.parse(raw) as SessionUser;
    }
  } catch {
    // ignore storage errors
  }
  return null;
}

function persistSession(session: SessionUser | null): void {
  try {
    if (session) {
      localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(session));
    } else {
      localStorage.removeItem(SESSION_STORAGE_KEY);
    }
  } catch {
    // ignore storage errors
  }
}

export interface AuthState {
  session: SessionUser | null;
  loading: boolean;
  error: string | null;
  forbiddenMaker: boolean;
  initSession: () => Promise<boolean>;
  loginWithCredentials: (
    email: string,
    password: string,
    role: UserRole
  ) => Promise<SessionUser>;
  registerAndLogin: (
    email: string,
    fullName: string,
    password: string,
    role: UserRole
  ) => Promise<SessionUser>;
  login: (user: SessionUser) => void;
  logout: () => void;
  switchRole: (role: UserRole) => void;
  setError: (error: string | null) => void;
  clearError: () => void;
  setForbiddenMaker: (forbidden: boolean) => void;
}

export const useAuthStore = createStore<AuthState>((set, get) => ({
  session: restoreLocalSession(),
  loading: false,
  error: null,
  forbiddenMaker: false,

  clearError: () => set({ error: null }),
  setError: (error) => set({ error }),
  setForbiddenMaker: (forbiddenMaker) => set({ forbiddenMaker }),

  initSession: async () => {
    const token = getStoredToken();
    if (!token) {
      persistSession(null);
      set({ session: null });
      return false;
    }

    api.setSecurityData(token);
    set({ loading: true, error: null });
    try {
      const res = await api.users.getUsers();
      const role: UserRole = get().session?.role ?? 'maker';
      const session = mapUserToSession(res.data, role);
      persistSession(session);
      set({ session, loading: false });
      return true;
    } catch (err) {
      if (isApiUnauthorized(err)) {
        get().logout();
      } else {
        set({
          error: getApiErrorMessage(err, 'Failed to restore session.'),
          loading: false,
        });
      }
      return false;
    }
  },

  loginWithCredentials: async (email, password, role) => {
    set({ loading: true, error: null });
    try {
      const res = await api.auth.loginCreate({ email, password });
      const token = res.data.token;
      if (!token || !res.data.user) {
        throw new Error('Invalid login response from server.');
      }
      setApiToken(token);
      const user = mapUserToSession(res.data.user, role);
      persistSession(user);
      set({ session: user, loading: false });
      return user;
    } catch (err) {
      const msg = getApiErrorMessage(err, 'Invalid email or password.');
      set({ error: msg, loading: false });
      throw new Error(msg, { cause: err });
    }
  },

  registerAndLogin: async (email, fullName, password, role) => {
    set({ loading: true, error: null });
    try {
      await api.auth.registerCreate({
        email,
        full_name: fullName,
        password,
      });
      return await get().loginWithCredentials(email, password, role);
    } catch (err) {
      const msg = getApiErrorMessage(err, 'Registration failed.');
      set({ error: msg, loading: false });
      throw new Error(msg, { cause: err });
    }
  },

  login: (user) => {
    persistSession(user);
    set({ session: user });
  },

  logout: () => {
    setApiToken(null);
    persistSession(null);
    set({
      session: null,
      loading: false,
      error: null,
      forbiddenMaker: false,
    });
  },

  switchRole: (role) => {
    const current = get().session;
    if (!current) return;
    const next = { ...current, role };
    persistSession(next);
    set({ session: next });
  },
}));

export const authStore = createSvelteStore(useAuthStore);
