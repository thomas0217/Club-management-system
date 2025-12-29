import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import api from '../api/axios';
import { jwtDecode } from 'jwt-decode';
import type { User, DecodedToken } from '../types';

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '');
  const user = ref<User | null>(null);

  const isAuthenticated = computed(() => !!token.value);
  const isAdmin = computed(() => user.value?.role?.name === 'Admin');
  const isSuperuser = computed(() => user.value?.role?.name === 'Superuser');
  const canManageTransactions = computed(() => isAdmin.value || isSuperuser.value);

  async function fetchUser() {
    if (!token.value) return;
    try {
      const decoded: DecodedToken = jwtDecode(token.value);
      const response = await api.get(`/users/${decoded.user_id}`);
      user.value = response.data;
    } catch (error) {
      console.error('Failed to fetch user:', error);
      logout();
    }
  }

  async function login(account: string, password: string) {
    try {
      const response = await api.post('/login', { account, password });
      token.value = response.data.token;
      localStorage.setItem('token', token.value);

      await fetchUser();

      return true;
    } catch (error) {
      console.error('Login failed:', error);
      throw error;
    }
  }

  function logout() {
    token.value = '';
    user.value = null;
    localStorage.removeItem('token');
  }

  // Attempt to restore user session on init
  if (token.value) {
    fetchUser();
  }

  return { token, user, isAuthenticated, isAdmin, isSuperuser, canManageTransactions, login, logout, fetchUser };
});
