<template>
  <div class="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100 flex items-center justify-center p-4">
    <div class="bg-white rounded-2xl shadow-xl w-full max-w-md overflow-hidden">
      <!-- Header -->
      <div class="bg-gradient-to-r from-blue-600 to-blue-700 px-8 py-8 text-center">
        <div class="w-16 h-16 bg-white/20 rounded-2xl flex items-center justify-center mx-auto mb-4">
          <span class="text-white text-2xl font-bold">C</span>
        </div>
        <h1 class="text-2xl font-bold text-white">ClubMaster</h1>
        <p class="text-blue-100 text-sm mt-1">社團活動管理系統</p>
      </div>

      <!-- Form -->
      <form @submit.prevent="handleLogin" class="p-8 space-y-5">
        <div>
          <label for="account" class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">帳號</label>
          <div class="relative">
            <i data-lucide="user" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 w-5 h-5"></i>
            <input 
              type="text" 
              id="account" 
              v-model="account" 
              required 
              placeholder="請輸入您的帳號"
              class="w-full pl-11 pr-4 py-3 bg-slate-50 border border-gray-200 rounded-xl focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all"
            />
          </div>
        </div>

        <div>
          <label for="password" class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">密碼</label>
          <div class="relative">
            <i data-lucide="lock" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 w-5 h-5"></i>
            <input 
              type="password" 
              id="password" 
              v-model="password" 
              required 
              placeholder="請輸入您的密碼"
              class="w-full pl-11 pr-4 py-3 bg-slate-50 border border-gray-200 rounded-xl focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all"
            />
          </div>
        </div>

        <button 
          type="submit" 
          :disabled="loading"
          class="w-full py-3 bg-blue-600 hover:bg-blue-700 disabled:bg-blue-400 text-white rounded-xl font-medium transition-colors shadow-lg shadow-blue-500/25 flex items-center justify-center gap-2"
        >
          <i v-if="loading" data-lucide="loader-2" class="w-5 h-5 animate-spin"></i>
          <span>{{ loading ? '登入中...' : '登入' }}</span>
        </button>

        <Transition name="fade">
          <div v-if="error" class="p-3 bg-rose-50 border border-rose-200 text-rose-700 rounded-lg text-sm text-center flex items-center justify-center gap-2">
            <i data-lucide="alert-circle" class="w-4 h-4"></i>
            {{ error }}
          </div>
        </Transition>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUpdated } from 'vue';
import { useAuthStore } from '../stores/auth';
import { useRouter } from 'vue-router';

const account = ref('');
const password = ref('');
const loading = ref(false);
const error = ref('');

const authStore = useAuthStore();
const router = useRouter();

const handleLogin = async () => {
  loading.value = true;
  error.value = '';
  try {
    await authStore.login(account.value, password.value);
    router.push('/');
  } catch (err: any) {
    error.value = err.response?.data?.error || '登入失敗，請檢查您的帳號密碼。';
  } finally {
    loading.value = false;
  }
};

const initIcons = () => {
  if ((window as any).lucide) {
    (window as any).lucide.createIcons();
  }
};

onMounted(() => {
  initIcons();
});

onUpdated(() => {
  initIcons();
});
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}
</style>
