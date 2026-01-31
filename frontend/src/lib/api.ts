import axios from 'axios';
import type { Transaction, Category, SummaryReport, AAReport } from '@/types';

const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:3000';

const api = axios.create({
  baseURL: API_BASE,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add auth token to requests
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Transaction API
export const transactionApi = {
  list: async (params?: { page?: number; page_size?: number; type?: string }) => {
    const { data } = await api.get('/api/transactions', { params });
    return data;
  },

  create: async (transaction: Partial<Transaction>) => {
    const { data } = await api.post('/api/transactions', transaction);
    return data;
  },

  getById: async (id: string) => {
    const { data } = await api.get(`/api/transactions/${id}`);
    return data;
  },

  delete: async (id: string) => {
    const { data } = await api.delete(`/api/transactions/${id}`);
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

  register: async (email: string, password: string, name: string) => {
    const { data } = await api.post('/api/auth/register', { email, password, name });
    return data;
  },

  getProfile: async () => {
    const { data } = await api.get('/api/auth/profile');
    return data;
  },
};

export default api;
