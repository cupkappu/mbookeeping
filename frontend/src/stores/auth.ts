import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { User } from '@/types';
import { authApi } from '@/lib/api';
import { clearClientSession, getStoredToken, persistClientSession } from '@/lib/session';

interface AuthStore {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  loading: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string) => Promise<void>;
  logout: () => void;
  fetchProfile: () => Promise<void>;
}

export const useAuthStore = create<AuthStore>()(
  persist(
    (set) => ({
      user: null,
      token: null,
      isAuthenticated: false,
      loading: false,

      login: async (email: string, password: string) => {
        set({ loading: true });
        try {
          const response = await authApi.login(email, password);
          persistClientSession(response.token);
          set({
            user: response.user,
            token: response.token,
            isAuthenticated: true,
            loading: false,
          });
        } catch (error) {
          set({ loading: false });
          const errorMessage = error instanceof Error ? error.message : 'Login failed';
          throw new Error(errorMessage);
        }
      },

      register: async (email: string, password: string) => {
        set({ loading: true });
        try {
          const response = await authApi.register(email, password);
          persistClientSession(response.token);
          set({
            user: response.user,
            token: response.token,
            isAuthenticated: true,
            loading: false,
          });
        } catch (error) {
          set({ loading: false });
          const errorMessage = error instanceof Error ? error.message : 'Registration failed';
          throw new Error(errorMessage);
        }
      },

      logout: () => {
        clearClientSession();
        set({
          user: null,
          token: null,
          isAuthenticated: false,
        });
      },

      fetchProfile: async () => {
        const token = getStoredToken();
        if (!token) {
          clearClientSession();
          set({
            user: null,
            token: null,
            isAuthenticated: false,
          });
          return;
        }

        try {
          const user = await authApi.getProfile();
          set({
            user,
            token,
            isAuthenticated: true,
          });
        } catch {
          clearClientSession();
          set({
            user: null,
            token: null,
            isAuthenticated: false,
          });
        }
      },
    }),
    {
      name: 'auth-storage',
      partialize: (state) => ({
        token: state.token,
        isAuthenticated: state.isAuthenticated,
      }),
    }
  )
);
