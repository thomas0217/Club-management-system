<template>
  <aside class="w-64 bg-white border-r border-gray-200 flex flex-col z-10 shadow-sm h-screen fixed left-0 top-0">
    <!-- Logo Area -->
    <div class="p-6 border-b border-gray-100">
      <h1 class="text-xl font-bold text-slate-800 flex items-center gap-2">
        <div class="w-8 h-8 bg-blue-600 rounded-lg flex items-center justify-center text-white font-bold">C</div>
        ClubMaster
      </h1>
    </div>

    <!-- Navigation -->
    <nav class="flex-1 p-4 space-y-1 overflow-y-auto">
      <router-link 
        to="/" 
        class="nav-item flex items-center gap-3 px-4 py-3 rounded-lg transition-colors"
        :class="$route.path === '/' ? 'bg-blue-50 text-blue-600' : 'text-slate-500 hover:bg-slate-50 hover:text-blue-600'"
      >
        <i data-lucide="layout-dashboard" class="w-5 h-5"></i>
        <span class="font-medium">儀表板</span>
      </router-link>

      <router-link 
        v-if="authStore.isAdmin"
        to="/users" 
        class="nav-item flex items-center gap-3 px-4 py-3 rounded-lg transition-colors"
        :class="$route.path === '/users' ? 'bg-blue-50 text-blue-600' : 'text-slate-500 hover:bg-slate-50 hover:text-blue-600'"
      >
        <i data-lucide="users" class="w-5 h-5"></i>
        <span class="font-medium">使用者管理</span>
      </router-link>

      <router-link 
        to="/events" 
        class="nav-item flex items-center gap-3 px-4 py-3 rounded-lg transition-colors"
        :class="$route.path.startsWith('/events') ? 'bg-blue-50 text-blue-600' : 'text-slate-500 hover:bg-slate-50 hover:text-blue-600'"
      >
        <i data-lucide="calendar" class="w-5 h-5"></i>
        <span class="font-medium">活動管理</span>
      </router-link>

      <router-link 
        to="/reimbursements" 
        class="nav-item flex items-center gap-3 px-4 py-3 rounded-lg transition-colors"
        :class="$route.path.startsWith('/reimbursements') ? 'bg-blue-50 text-blue-600' : 'text-slate-500 hover:bg-slate-50 hover:text-blue-600'"
      >
        <i data-lucide="receipt" class="w-5 h-5"></i>
        <span class="font-medium">報帳管理</span>
      </router-link>

      <!-- Settings Section -->
      <div class="pt-4 mt-4 border-t border-gray-100">
        <p class="px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider mb-2">設定</p>
        <a href="#" class="flex items-center gap-3 px-4 py-3 text-slate-500 hover:bg-slate-50 hover:text-blue-600 rounded-lg transition-colors">
          <i data-lucide="settings" class="w-5 h-5"></i>
          <span class="font-medium">系統設定</span>
        </a>
      </div>
    </nav>

    <!-- User Info Footer -->
    <div class="p-4 border-t border-gray-200">
      <div class="flex items-center gap-3 px-2 mb-3">
        <div class="w-10 h-10 rounded-full bg-slate-800 text-white flex items-center justify-center font-bold text-sm">
          {{ userInitial }}
        </div>
        <div class="overflow-hidden flex-1">
          <p class="text-sm font-bold text-slate-800 truncate">{{ authStore.user?.name }}</p>
          <p class="text-xs text-slate-500 truncate">{{ authStore.user?.role?.name }}</p>
        </div>
      </div>
      <button 
        @click="handleLogout" 
        class="w-full py-2 px-4 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors flex items-center justify-center gap-2"
      >
        <i data-lucide="log-out" class="w-4 h-4"></i>
        登出
      </button>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, onMounted, onUpdated } from 'vue';
import { useAuthStore } from '../stores/auth';
import { useRouter } from 'vue-router';

const authStore = useAuthStore();
const router = useRouter();

const userInitial = computed(() => {
  const name = authStore.user?.name || '';
  return name.charAt(0).toUpperCase();
});

const handleLogout = () => {
  authStore.logout();
  router.push('/login');
};

// Initialize Lucide icons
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
/* Icons styling */
.nav-item i {
  flex-shrink: 0;
}
</style>
