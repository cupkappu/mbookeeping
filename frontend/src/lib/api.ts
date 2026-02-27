import axios from 'axios';
import type { Transaction, Category, SummaryReport, AAReport } from '@/types';
import { message } from 'antd';
import { useAuthStore } from '@/stores/auth';

const API_BASE = ''; // Use Next.js rewrites to proxy API requests

const api = axios.create({
  baseURL: API_BASE,
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 30000,
});

// Helper to get auth params from store
const getAuthParams = () => {
  const { user } = useAuthStore.getState();
  if (!user?.tenant_id || !user?.id) {
    throw new Error('Not authenticated');
  }
  return {
    tenant_id: user.tenant_id,
    user_id: user.id,
  };
};

// Add auth token to requests
api.interceptors.request.use(
  (config) => {
    if (typeof window !== 'undefined') {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// Response interceptor for error handling
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (typeof window !== 'undefined') {
      if (error.response?.status === 401) {
        localStorage.removeItem('token');
        message.error('Session expired. Please login again.');
        window.location.href = '/login';
      } else if (error.code === 'ECONNABORTED') {
        message.error('Request timeout. Please try again.');
      } else if (!error.response) {
        message.error('Network error. Please check your connection.');
      } else {
        message.error(error.response?.data?.error || 'An error occurred');
      }
    }
    return Promise.reject(error);
  }
);

// Transaction API
export const transactionApi = {
  list: async (params?: { page?: number; page_size?: number; type?: string }) => {
    const { tenant_id, user_id } = getAuthParams();
    const { data } = await api.get('/api/transactions', { params: { ...params, tenant_id, user_id } });
    return data;
  },

  create: async (transaction: Partial<Transaction>) => {
    const { tenant_id, user_id } = getAuthParams();
    const { data } = await api.post('/api/transactions', { ...transaction, tenant_id, user_id });
    return data;
  },

  getById: async (id: string) => {
    const { tenant_id } = getAuthParams();
    const { data } = await api.get(`/api/transactions/${id}`, { params: { tenant_id } });
    return data;
  },

  delete: async (id: string) => {
    const { tenant_id } = getAuthParams();
    const { data } = await api.delete(`/api/transactions/${id}`, { params: { tenant_id } });
    return data;
  },

  // Summary stats
  getBalance: async () => {
    const { tenant_id, user_id } = getAuthParams();
    const { data } = await api.get('/api/transactions/balance', { params: { tenant_id, user_id } });
    return data;
  },

  getMonthlyStats: async (month: string) => {
    const { tenant_id, user_id } = getAuthParams();
    const { data } = await api.get('/api/transactions/monthly-stats', { params: { month, tenant_id, user_id } });
    return data;
  },
};

// Category API
export const categoryApi = {
  list: async (params?: { type?: string }) => {
    const { data } = await api.get('/api/categories', { params });
    return data;
  },

  listTree: async () => {
    const { data } = await api.get('/api/categories/tree');
    return data;
  },

  create: async (category: { name: string; type: string; parent_id?: string; icon?: string }) => {
    const { data } = await api.post('/api/categories', category);
    return data;
  },

  update: async (id: string, category: Partial<{ name: string; type: string; parent_id: string; icon: string }>) => {
    const { data } = await api.put(`/api/categories/${id}`, category);
    return data;
  },

  delete: async (id: string) => {
    const { data } = await api.delete(`/api/categories/${id}`);
    return data;
  },
};

// Report API
export const reportApi = {
  getSummary: async (period: string): Promise<SummaryReport> => {
    const { data } = await api.get('/api/reports/summary', { params: { period } });
    return data;
  },

  getAA: async (period: string): Promise<AAReport> => {
    const { data } = await api.get('/api/reports/aa', { params: { period } });
    return data;
  },

  getByCategory: async (period: string, type?: string) => {
    const { data } = await api.get('/api/reports/by-category', { params: { period, type } });
    return data;
  },

  getTrend: async (period: string, months?: number) => {
    const { data } = await api.get('/api/reports/trend', { params: { period, months } });
    return data;
  },
};

// Auth API
export const authApi = {
  login: async (email: string, password: string) => {
    const { data } = await api.post('/api/auth/login', { email, password });
    return data;
  },

  register: async (email: string, password: string) => {
    const { data } = await api.post('/api/auth/register', { email, password });
    return data;
  },

  getProfile: async () => {
    const { data } = await api.get('/api/auth/profile');
    return data;
  },

  updateProfile: async (profile: { name: string; email: string }) => {
    const { data } = await api.put('/api/auth/profile', profile);
    return data;
  },

  changePassword: async (currentPassword: string, newPassword: string) => {
    const { data } = await api.post('/api/auth/change-password', { current_password: currentPassword, new_password: newPassword });
    return data;
  },
};

export default api;
