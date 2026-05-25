import axios from 'axios';

const api = axios.create({
  baseURL: '/api',
  timeout: 30000,
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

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
export interface UserForm {
  real_name?: string;
  phone?: string;
  education?: string;
  school?: string;
  experience?: string;
  skills?: string;
}

export interface ResumeSaveData {
  file_name: string;
  object_key: string;
  file_size: number;
  file_type: string;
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

// ====== 投递相关 ======
export const deliverResume = (data: { job_id: number; resume_id: number }) =>
  api.post('/deliver', data);

export const getDeliveryList = (params?: { page?: number; page_size?: number }) =>
  api.get('/deliveries', { params });

// ====== 简历相关 ======
export const getUploadSign = (filename: string) =>
  api.post('/resume/upload-sign', { filename });

export const saveResume = (data: ResumeSaveData) =>
  api.post('/resume/save', data);

export const getResumeList = (params?: { page?: number; page_size?: number }) =>
  api.get('/resumes', { params });

export const deleteResume = (id: number) => api.delete(`/resumes/${id}`);

export const uploadResume = (formData: FormData) =>
  api.post('/resume/upload', formData, { headers: { 'Content-Type': 'multipart/form-data' } });

