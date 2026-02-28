import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { User } from '@/types';
import { authApi } from '@/lib/api';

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
          localStorage.setItem('token', response.token);
          // Also set cookie for middleware access
          document.cookie = `token=${response.token}; path=/; max-age=86400`;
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
          // Save token if provided by backend
          if (response.token) {
            localStorage.setItem('token', response.token);
            document.cookie = `token=${response.token}; path=/; max-age=86400`;
            set({
              token: response.token,
              isAuthenticated: true,
            });
          }
          set({ loading: false });
        } catch (error) {
          set({ loading: false });
          const errorMessage = error instanceof Error ? error.message : 'Registration failed';
          throw new Error(errorMessage);
        }
      },

      logout: () => {
        localStorage.removeItem('token');
        // Clear the cookie as well
        document.cookie = 'token=; path=/; max-age=0';
        set({
          user: null,
          token: null,
          isAuthenticated: false,
        });
      },

      fetchProfile: async () => {
        const token = localStorage.getItem('token');
        if (!token) return;

        try {
          const user = await authApi.getProfile();
          set({ user });
        } catch {
          localStorage.removeItem('token');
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
