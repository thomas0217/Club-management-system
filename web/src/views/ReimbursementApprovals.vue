<template>
  <div class="h-full flex flex-col overflow-hidden">
    <!-- Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">Pending Reimbursements</h2>
        <p class="text-slate-500 text-sm mt-1">Review pending reimbursement requests.</p>
      </div>
      <div class="flex items-center gap-4">
        <router-link to="/reimbursements" class="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">
          <i data-lucide="arrow-left" class="w-4 h-4"></i>
          Back to List
        </router-link>
      </div>
    </header>

    <!-- Content Area -->
    <div class="flex-1 overflow-auto p-8 bg-slate-50">
      <div v-if="loading" class="flex items-center justify-center h-64">
        <div class="flex flex-col items-center gap-3">
          <svg class="w-12 h-12 text-blue-600 animate-spin" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
          </svg>
          <div class="text-sm text-slate-600">Loading pending reimbursements...</div>
        </div>
      </div>
      <template v-else>
      <!-- Message Bar -->
      <Transition name="fade">
        <div v-if="message" :class="messageType === 'error' ? 'bg-rose-50 border-rose-200 text-rose-700' : 'bg-emerald-50 border-emerald-200 text-emerald-700'" class="mb-6 p-4 rounded-lg border flex items-center gap-2">
          <i :data-lucide="messageType === 'error' ? 'alert-circle' : 'check-circle'" class="w-5 h-5"></i>
          {{ message }}
        </div>
      </Transition>
    </template>

      <!-- Pending Count Badge -->
      <div class="mb-6 flex items-center gap-3">
        <div class="bg-amber-100 text-amber-700 px-4 py-2 rounded-full text-sm font-medium flex items-center gap-2">
          <i data-lucide="clock" class="w-4 h-4"></i>
          {{ reimbursements.length }} Pending
        </div>
      </div>

      <!-- Table -->
      <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
        <table class="w-full text-left border-collapse">
          <thead>
            <tr class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-slate-500 uppercase tracking-wider">
              <th class="px-6 py-4">ID</th>
              <th class="px-6 py-4">Description</th>
              <th class="px-6 py-4">Amount</th>
              <th class="px-6 py-4">Category</th>
              <th class="px-6 py-4">Team / Event</th>
              <th class="px-6 py-4 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr v-for="r in reimbursements" :key="r.id" class="hover:bg-blue-50/30 transition-colors">
              <td class="px-6 py-4 font-mono text-sm text-slate-500">#{{ r.id }}</td>
              <td class="px-6 py-4">
                <div class="font-medium text-slate-800">{{ r.content }}</div>
              </td>
              <td class="px-6 py-4 font-bold text-slate-700">
                ${{ r.amount?.toLocaleString() }}
              </td>
              <td class="px-6 py-4">
                <span class="text-xs bg-gray-100 text-gray-600 px-2 py-1 rounded">{{ r.reim_type }}</span>
              </td>
              <td class="px-6 py-4 text-sm text-slate-600">
                {{ r.team?.name || r.event?.name || '-' }}
              </td>
              <td class="px-6 py-4 text-right">
                <button @click="approve(r.id)" class="px-4 py-2 bg-emerald-600 hover:bg-emerald-700 text-white rounded-lg font-medium transition-colors shadow-sm flex items-center gap-2 ml-auto">
                  <i data-lucide="check" class="w-4 h-4"></i>
                  Approve
                </button>
              </td>
            </tr>
            <tr v-if="reimbursements.length === 0">
              <td colspan="6" class="px-6 py-12 text-center text-slate-400">
                <div class="flex flex-col items-center justify-center">
                  <i data-lucide="inbox" class="w-12 h-12 mb-3 text-slate-300"></i>
                  <p>No pending reimbursement requests.</p>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import api from '../api/axios';
import type { Reimbursement } from '../types';
import { useLucideIcons } from '../composables/useLucideIcons';

useLucideIcons();

const reimbursements = ref<Reimbursement[]>([]);
const message = ref<string | null>(null);
const messageType = ref<'success' | 'error' | null>(null);
const loading = ref<boolean>(true);

async function fetchPending() {
  try {
    const res = await api.get('/reimbursements/pending');
    reimbursements.value = res.data;
    message.value = null;
    messageType.value = null;
  } catch (err) {
    console.error('Failed to fetch pending reimbursements', err);
    message.value = 'Failed to load, please try again later.';
    messageType.value = 'error';
  }
}

async function approve(id: number) {
  try {
    await api.post(`/reimbursements/${id}/approve`, { force: false });
    await fetchPending();
    message.value = 'Reimbursement approved!';
    messageType.value = 'success';
    setTimeout(() => {
      message.value = null;
    }, 3000);
  } catch (err) {
    console.error('Failed to approve reimbursement', err);
    message.value = 'Approval failed, please try again later.';
    messageType.value = 'error';
  }
}

onMounted(async () => {
  loading.value = true;
  try {
    await fetchPending();
  } finally {
    loading.value = false;
  }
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
</style>
