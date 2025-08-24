import { env } from '$env/dynamic/public';

// Use localhost for browser requests, backend hostname for server-side requests
const API_BASE_URL = typeof window !== 'undefined' 
  ? 'http://localhost:8080/api'
  : env.PUBLIC_API_URL || 'http://backend:8080/api';

export interface App {
  id: number;
  name: string;
  idea?: string;
  repo?: string;
  status: 'idea' | 'in_progress' | 'completed' | 'archived';
  completion_percent: number;
  tags: string[];
  notes?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateAppRequest {
  name: string;
  idea?: string;
  repo?: string;
  status?: 'idea' | 'in_progress' | 'completed' | 'archived';
  completion_percent?: number;
  tags?: string[];
  notes?: string;
}

export interface UpdateAppRequest {
  name: string;
  idea?: string;
  repo?: string;
  status: 'idea' | 'in_progress' | 'completed' | 'archived';
  completion_percent: number;
  tags: string[];
  notes?: string;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface User {
  id: number;
  username: string;
}

class ApiClient {
  private transformApp(rawApp: any): App {
    return {
      id: rawApp.id,
      name: rawApp.name,
      idea: rawApp.idea?.String || '',
      repo: rawApp.repo?.String || '',
      status: rawApp.status?.String || 'idea',
      completion_percent: rawApp.completion_percent?.Int32 || 0,
      tags: rawApp.tags || [],
      notes: rawApp.notes?.String || '',
      created_at: rawApp.created_at?.Time || '',
      updated_at: rawApp.updated_at?.Time || ''
    };
  }

  private async request<T>(endpoint: string, options?: RequestInit): Promise<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${API_BASE_URL}${endpoint}`;
    const response = await fetch(url, {
      credentials: 'include', // Include cookies for authentication
      headers: {
        'Content-Type': 'application/json',
        ...options?.headers,
      },
      ...options,
    });

    if (!response.ok) {
      const error = await response.text();
      throw new Error(`API Error: ${response.status} - ${error}`);
    }

    return response.json();
  }

  // Auth methods
  async login(credentials: LoginRequest): Promise<LoginResponse> {
    const authUrl = typeof window !== 'undefined' 
      ? 'http://localhost:8080/api/auth/login'
      : (env.PUBLIC_API_URL || 'http://backend:8080/api') + '/auth/login';
    
    return this.request<LoginResponse>(authUrl, {
      method: 'POST',
      body: JSON.stringify(credentials),
    });
  }

  async logout(): Promise<void> {
    const authUrl = typeof window !== 'undefined' 
      ? 'http://localhost:8080/api/auth/logout'
      : (env.PUBLIC_API_URL || 'http://backend:8080/api') + '/auth/logout';
    
    await this.request<void>(authUrl, {
      method: 'POST',
    });
  }

  async me(): Promise<User> {
    const authUrl = typeof window !== 'undefined' 
      ? 'http://localhost:8080/api/auth/me'
      : (env.PUBLIC_API_URL || 'http://backend:8080/api') + '/auth/me';
    
    return this.request<User>(authUrl);
  }

  // App methods
  async getApps(status?: string): Promise<App[]> {
    const query = status ? `?status=${encodeURIComponent(status)}` : '';
    const rawApps = await this.request<any[]>(`/apps${query}`);
    return rawApps.map(app => this.transformApp(app));
  }

  async getApp(id: number): Promise<App> {
    const rawApp = await this.request<any>(`/apps/${id}`);
    return this.transformApp(rawApp);
  }

  async createApp(app: CreateAppRequest): Promise<App> {
    const rawApp = await this.request<any>('/apps', {
      method: 'POST',
      body: JSON.stringify(app),
    });
    return this.transformApp(rawApp);
  }

  async updateApp(id: number, app: UpdateAppRequest): Promise<App> {
    const rawApp = await this.request<any>(`/apps/${id}`, {
      method: 'PUT',
      body: JSON.stringify(app),
    });
    return this.transformApp(rawApp);
  }

  async deleteApp(id: number): Promise<void> {
    await this.request<void>(`/apps/${id}`, {
      method: 'DELETE',
    });
  }
}

export const api = new ApiClient();
