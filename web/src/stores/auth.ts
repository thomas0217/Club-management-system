import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import api from '../api/axios';
import { useRouter } from 'vue-router';

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '');
  const user = ref(null);
  const router = useRouter();

  const isAuthenticated = computed(() => !!token.value);

  async function login(account: string, password: string) {
    try {
      // Assuming the backend will have this endpoint
      const response = await api.post('/login', { account, password });
      token.value = response.data.token;
      localStorage.setItem('token', token.value);
      
      // Optional: Fetch user profile after login
      // await fetchUser();
      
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
    // router.push('/login'); // Can be handled in component or here
  }

  return { token, user, isAuthenticated, login, logout };
});
