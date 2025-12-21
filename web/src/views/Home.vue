<template>
  <div class="h-full flex flex-col overflow-hidden">
    <!-- Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">儀表板</h2>
        <p class="text-slate-500 text-sm mt-1">歡迎回來，{{ authStore.user?.name }}！</p>
      </div>
      <div class="flex items-center gap-4">
        <button class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors">
          <i data-lucide="bell" class="w-5 h-5"></i>
          <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"></span>
        </button>
      </div>
    </header>

    <!-- Content Area -->
    <div class="flex-1 overflow-auto p-8 bg-slate-50">
      <!-- Welcome Card -->
      <div class="bg-gradient-to-r from-blue-600 to-blue-700 rounded-2xl p-8 text-white mb-8 shadow-lg">
        <div class="flex items-center gap-6">
          <div class="w-20 h-20 rounded-2xl bg-white/20 flex items-center justify-center text-3xl font-bold">
            {{ userInitial }}
          </div>
          <div>
            <h1 class="text-2xl font-bold mb-1">哈囉，{{ authStore.user?.name }}！</h1>
            <p class="text-blue-100">歡迎使用 ClubMaster 社團管理系統</p>
            <div class="mt-3 flex items-center gap-2">
              <span class="px-3 py-1 bg-white/20 rounded-full text-sm font-medium">
                {{ authStore.user?.role?.name }}
              </span>
              <span class="text-blue-200 text-sm">{{ authStore.user?.school || '' }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Quick Actions -->
      <h3 class="text-lg font-bold text-slate-800 mb-4 flex items-center gap-2">
        <i data-lucide="zap" class="w-5 h-5 text-amber-500"></i>
        快速操作
      </h3>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <router-link to="/events" class="bg-white p-6 rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-all group cursor-pointer">
          <div class="w-12 h-12 rounded-xl bg-blue-100 text-blue-600 flex items-center justify-center mb-4 group-hover:scale-110 transition-transform">
            <i data-lucide="calendar" class="w-6 h-6"></i>
          </div>
          <h4 class="font-bold text-slate-800 mb-1">活動管理</h4>
          <p class="text-sm text-slate-500">建立與編輯社團活動</p>
        </router-link>

        <router-link to="/reimbursements" class="bg-white p-6 rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-all group cursor-pointer">
          <div class="w-12 h-12 rounded-xl bg-emerald-100 text-emerald-600 flex items-center justify-center mb-4 group-hover:scale-110 transition-transform">
            <i data-lucide="receipt" class="w-6 h-6"></i>
          </div>
          <h4 class="font-bold text-slate-800 mb-1">報帳管理</h4>
          <p class="text-sm text-slate-500">申請與審核報帳單據</p>
        </router-link>

        <router-link v-if="authStore.isAdmin" to="/users" class="bg-white p-6 rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-all group cursor-pointer">
          <div class="w-12 h-12 rounded-xl bg-violet-100 text-violet-600 flex items-center justify-center mb-4 group-hover:scale-110 transition-transform">
            <i data-lucide="users" class="w-6 h-6"></i>
          </div>
          <h4 class="font-bold text-slate-800 mb-1">使用者管理</h4>
          <p class="text-sm text-slate-500">管理系統成員與權限</p>
        </router-link>
      </div>

      <!-- System Info -->
      <div class="bg-white p-6 rounded-xl border border-gray-200 shadow-sm">
        <h3 class="font-bold text-slate-800 mb-4 flex items-center gap-2">
          <i data-lucide="info" class="w-5 h-5 text-blue-500"></i>
          系統資訊
        </h3>
        <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
          <div class="p-4 bg-slate-50 rounded-lg">
            <p class="text-xs text-slate-500 mb-1">系統名稱</p>
            <p class="font-bold text-slate-800">ClubMaster</p>
          </div>
          <div class="p-4 bg-slate-50 rounded-lg">
            <p class="text-xs text-slate-500 mb-1">版本</p>
            <p class="font-bold text-slate-800">v1.0.0</p>
          </div>
          <div class="p-4 bg-slate-50 rounded-lg">
            <p class="text-xs text-slate-500 mb-1">您的帳號</p>
            <p class="font-bold text-slate-800">{{ authStore.user?.account }}</p>
          </div>
          <div class="p-4 bg-slate-50 rounded-lg">
            <p class="text-xs text-slate-500 mb-1">權限等級</p>
            <p class="font-bold text-slate-800">{{ authStore.user?.role?.name }}</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUpdated } from 'vue';
import { useAuthStore } from '../stores/auth';

const authStore = useAuthStore();

const userInitial = computed(() => {
  const name = authStore.user?.name || '';
  return name.charAt(0).toUpperCase();
});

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
/* Handled by Tailwind classes */
</style>
