import axios from 'axios';

const api = axios.create({
  baseURL: '/api',
  timeout: 30000,
});

// 请求拦截器：自动附加JWT token
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// 响应拦截器：处理401
api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.clear();
      window.location.href = '/login';
    }
    return Promise.reject(err);
  },
);

// ====== 类型定义 ======
export interface JobForm {
  title: string;
  description?: string;
  requirements?: string;
  location?: string;
  salary_min?: number;
  salary_max?: number;
  status?: number;
}

export interface UserForm {
  real_name?: string;
  phone?: string;
  education?: string;
  school?: string;
  experience?: string;
  skills?: string;
}

// ====== 用户相关 ======
export const register = (data: { username: string; password: string; role: number; phone?: string; email?: string }) =>
  api.post('/register', data);

export const login = (data: { username: string; password: string }) =>
  api.post('/login', data);

export const getUserInfo = () => api.get('/user/info');
export const updateUserInfo = (data: UserForm) => api.put('/user/info', data);

// ====== 岗位相关 ======
export const getJobList = (params?: { page?: number; page_size?: number; keyword?: string }) =>
  api.get('/jobs', { params });

export const getJobDetail = (id: number) => api.get(`/jobs/${id}`);
export const createJob = (data: JobForm) => api.post('/jobs', data);
export const updateJob = (id: number, data: JobForm) => api.put(`/jobs/${id}`, data);
export const deleteJob = (id: number) => api.delete(`/jobs/${id}`);

// ====== 投递相关 ======
export const getDeliveryList = (params?: { page?: number; page_size?: number }) =>
  api.get('/deliveries', { params });

// ====== AI对话 ======
export const chatAI = (question: string) => api.post('/ai/chat', { question });
export const getConversationHistory = (limit?: number) =>
  api.get('/ai/history', { params: { limit } });
