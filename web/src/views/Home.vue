<template>
  <div class="h-full flex flex-col overflow-hidden">
    <!-- Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">Dashboard</h2>
        <p class="text-slate-500 text-sm mt-1">Welcome back, {{ authStore.user?.name }}!</p>
      </div>
      <div class="flex items-center gap-4">
        <button class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors">
          <i data-lucide="bell" class="w-5 h-5"></i>
          <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"></span>
        </button>
        <button @click="openProfileModal" class="px-4 py-2 bg-white border border-gray-300 text-slate-700 rounded-lg font-medium hover:bg-gray-50 transition-colors shadow-sm flex items-center gap-2">
          <i data-lucide="user-pen" class="w-4 h-4"></i>
          Edit Profile
        </button>
      </div>
    </header>

    <!-- Content Area -->
    <div class="flex-1 overflow-auto p-8 bg-slate-50">
      <div v-if="successMessage" class="mb-4 p-3 bg-emerald-50 border border-emerald-200 text-emerald-700 rounded-lg flex items-center gap-2">
        <i data-lucide="check-circle" class="w-5 h-5"></i>
        {{ successMessage }}
      </div>

      <!-- Welcome Card -->
      <div class="bg-gradient-to-r from-blue-600 to-blue-700 rounded-2xl p-8 text-white mb-8 shadow-lg">
        <div class="flex items-center gap-6">
          <div class="w-20 h-20 rounded-2xl bg-white/20 flex items-center justify-center text-3xl font-bold">
            {{ userInitial }}
          </div>
          <div>
            <h1 class="text-2xl font-bold mb-1">Hello, {{ authStore.user?.name }}!</h1>
            <p class="text-blue-100">Welcome to the ClubMaster System</p>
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
        Quick Actions
      </h3>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <router-link to="/events" class="bg-white p-6 rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-all group cursor-pointer">
          <div class="w-12 h-12 rounded-xl bg-blue-100 text-blue-600 flex items-center justify-center mb-4 group-hover:scale-110 transition-transform">
            <i data-lucide="calendar" class="w-6 h-6"></i>
          </div>
          <h4 class="font-bold text-slate-800 mb-1">Event Management</h4>
          <p class="text-sm text-slate-500">Create and edit club events</p>
        </router-link>

        <router-link to="/reimbursements" class="bg-white p-6 rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-all group cursor-pointer">
          <div class="w-12 h-12 rounded-xl bg-emerald-100 text-emerald-600 flex items-center justify-center mb-4 group-hover:scale-110 transition-transform">
            <i data-lucide="receipt" class="w-6 h-6"></i>
          </div>
          <h4 class="font-bold text-slate-800 mb-1">Reimbursement</h4>
          <p class="text-sm text-slate-500">Submit and review reimbursement requests</p>
        </router-link>

        <router-link v-if="authStore.isAdmin" to="/users" class="bg-white p-6 rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-all group cursor-pointer">
          <div class="w-12 h-12 rounded-xl bg-violet-100 text-violet-600 flex items-center justify-center mb-4 group-hover:scale-110 transition-transform">
            <i data-lucide="users" class="w-6 h-6"></i>
          </div>
          <h4 class="font-bold text-slate-800 mb-1">User Management</h4>
          <p class="text-sm text-slate-500">Manage system members and permissions</p>
        </router-link>
      </div>

      <!-- System Info -->
      <div class="bg-white p-6 rounded-xl border border-gray-200 shadow-sm">
        <h3 class="font-bold text-slate-800 mb-4 flex items-center gap-2">
          <i data-lucide="info" class="w-5 h-5 text-blue-500"></i>
          System Info
        </h3>
        <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
          <div class="p-4 bg-slate-50 rounded-lg">
            <p class="text-xs text-slate-500 mb-1">System Name</p>
            <p class="font-bold text-slate-800">ClubMaster</p>
          </div>
          <div class="p-4 bg-slate-50 rounded-lg">
            <p class="text-xs text-slate-500 mb-1">Version</p>
            <p class="font-bold text-slate-800">v1.0.0</p>
          </div>
          <div class="p-4 bg-slate-50 rounded-lg">
            <p class="text-xs text-slate-500 mb-1">Your Account</p>
            <p class="font-bold text-slate-800">{{ authStore.user?.account }}</p>
          </div>
          <div class="p-4 bg-slate-50 rounded-lg">
            <p class="text-xs text-slate-500 mb-1">Role Level</p>
            <p class="font-bold text-slate-800">{{ authStore.user?.role?.name }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Edit Profile Modal -->
    <Transition name="fade">
      <div v-if="showProfileModal" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4" @click.self="closeProfileModal">
        <div class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden" @click.stop>
          <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
            <h3 class="font-bold text-lg text-slate-800">Edit Profile</h3>
            <button @click="closeProfileModal" class="text-slate-400 hover:text-slate-600 transition-colors p-1">
              <svg class="w-5 h-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
          <form @submit.prevent="saveProfile" class="p-6 space-y-4">
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Name</label>
              <input v-model="profileForm.name" type="text" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">School</label>
              <input v-model="profileForm.school" type="text" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Leader Title</label>
              <input v-model="profileForm.leader_title" type="text" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm" placeholder="e.g., President">
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Bank Account</label>
              <input v-model="profileForm.bank_account" type="text" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm" placeholder="e.g., 0123456789">
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">New Password</label>
              <input v-model="profileForm.password" type="password" placeholder="Leave blank to keep current" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
              <p class="text-xs text-slate-400 mt-1">Optional — leave empty to keep existing password.</p>
            </div>
            <div class="pt-2 flex gap-3">
              <button type="button" @click="closeProfileModal" class="flex-1 py-2.5 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">Cancel</button>
              <button type="submit" :disabled="savingProfile" class="flex-1 py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors disabled:bg-blue-400 flex items-center justify-center gap-2">
                <svg v-if="savingProfile" class="w-4 h-4 animate-spin" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ savingProfile ? 'Saving...' : 'Save Changes' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import api from '../api/axios';
import { useAuthStore } from '../stores/auth';
import { useLucideIcons } from '../composables/useLucideIcons';

useLucideIcons();

const authStore = useAuthStore();

const userInitial = computed(() => {
  const name = authStore.user?.name || '';
  return name.charAt(0).toUpperCase();
});

const showProfileModal = ref(false);
const savingProfile = ref(false);
const successMessage = ref('');
const profileForm = ref({
  name: authStore.user?.name || '',
  school: authStore.user?.school || '',
  leader_title: authStore.user?.leader_title || '',
  bank_account: authStore.user?.bank_account || '',
  password: ''
});

function openProfileModal() {
  profileForm.value = {
    name: authStore.user?.name || '',
    school: authStore.user?.school || '',
    leader_title: authStore.user?.leader_title || '',
    bank_account: authStore.user?.bank_account || '',
    password: ''
  };
  showProfileModal.value = true;
}

function closeProfileModal() {
  showProfileModal.value = false;
}

async function saveProfile() {
  if (!profileForm.value.name.trim()) return;
  savingProfile.value = true;
  try {
    const payload: Record<string, string> = {
      name: profileForm.value.name.trim(),
      school: profileForm.value.school || '',
      leader_title: profileForm.value.leader_title || '',
      bank_account: profileForm.value.bank_account || '',
    };
    if (profileForm.value.password) {
      payload.password = profileForm.value.password;
    }

    const res = await api.put('/profile', payload);
    authStore.user = res.data;
    successMessage.value = 'Profile updated successfully';
    setTimeout(() => {
      successMessage.value = '';
    }, 3000);
    closeProfileModal();
  } catch (err) {
    console.error('Failed to update profile', err);
    alert('Failed to update profile, please try again.');
  } finally {
    savingProfile.value = false;
  }
}
</script>

<style scoped>
/* Handled by Tailwind classes */
</style>
