import { writable } from 'svelte/store';
import { browser } from '$app/environment';

interface AuthState {
  isAuthenticated: boolean;
  user: { id: number; username: string } | null;
  loading: boolean;
}

const initialState: AuthState = {
  isAuthenticated: false,
  user: null,
  loading: false,
};

export const authStore = writable<AuthState>(initialState);

class AuthManager {
  async login(username: string, password: string): Promise<void> {
    authStore.update((state: AuthState) => ({ ...state, loading: true }));
    
    try {
      const apiUrl = typeof window !== 'undefined' 
        ? 'http://localhost:8080/api/auth/login'
        : 'http://backend:8080/api/auth/login';
        
      const response = await fetch(apiUrl, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ username, password }),
      });

      if (!response.ok) {
        throw new Error('Invalid credentials');
      }

      const data = await response.json();
      authStore.set({
        isAuthenticated: true,
        user: data.user,
        loading: false,
      });
    } catch (error) {
      authStore.set({
        isAuthenticated: false,
        user: null,
        loading: false,
      });
      throw error;
    }
  }

  async logout(): Promise<void> {
    try {
      const apiUrl = typeof window !== 'undefined' 
        ? 'http://localhost:8080/api/auth/logout'
        : 'http://backend:8080/api/auth/logout';
        
      await fetch(apiUrl, {
        method: 'POST',
        credentials: 'include',
      });
    } catch (error) {
      console.error('Logout error:', error);
    } finally {
      authStore.set({
        isAuthenticated: false,
        user: null,
        loading: false,
      });
    }
  }

  async checkAuth(): Promise<void> {
    if (!browser) return;
    
    try {
      const apiUrl = typeof window !== 'undefined' 
        ? 'http://localhost:8080/api/auth/me'
        : 'http://backend:8080/api/auth/me';
        
      const response = await fetch(apiUrl, {
        credentials: 'include',
      });

      if (response.ok) {
        const user = await response.json();
        authStore.set({
          isAuthenticated: true,
          user,
          loading: false,
        });
      } else {
        authStore.set({
          isAuthenticated: false,
          user: null,
          loading: false,
        });
      }
    } catch (error) {
      authStore.set({
        isAuthenticated: false,
        user: null,
        loading: false,
      });
    }
  }
}

export const auth = new AuthManager();
