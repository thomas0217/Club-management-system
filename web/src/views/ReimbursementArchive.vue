<template>
  <div class="h-full flex flex-col overflow-hidden">
    <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">Reimbursement Archive</h2>
        <p class="text-slate-500 text-sm mt-1">Archived records (read-only).</p>
      </div>
      <div class="flex items-center gap-4">
        <router-link to="/reimbursements" class="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">
          <i data-lucide="arrow-left" class="w-4 h-4"></i>
          Back
        </router-link>
      </div>
    </header>

    <div class="flex-1 overflow-auto p-8 bg-slate-50">
      <div v-if="loading" class="flex items-center justify-center h-64">
        <div class="text-sm text-slate-600">Loading archived reimbursements...</div>
      </div>

      <template v-else>
        <!-- Filters -->
        <div class="flex flex-col md:flex-row justify-between items-start md:items-center gap-4 mb-6">
          <div class="flex flex-wrap gap-2">
            <div class="relative group">
              <i data-lucide="search" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 w-4 h-4"></i>
              <input
                v-model="searchQuery"
                type="text"
                placeholder="Search items, applicants..."
                class="pl-9 pr-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none w-64 shadow-sm transition-all"
              >
            </div>

            <select v-model="statusFilter" class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50">
              <option value="">All Status</option>
              <option value="Pending">Pending</option>
              <option value="Approved">Approved</option>
              <option value="Rejected">Rejected</option>
              <option value="Paid">Paid</option>
            </select>

            <select v-model="typeFilter" class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50">
              <option value="">All Categories</option>
              <option v-for="t in typeOptions" :key="t" :value="t">{{ t }}</option>
            </select>
          </div>
        </div>

        <!-- Table -->
        <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
          <table class="w-full text-left border-collapse">
            <thead>
              <tr class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-slate-500 uppercase tracking-wider">
                <th class="px-6 py-4">ID</th>
                <th class="px-6 py-4">Applicant / Team</th>
                <th class="px-6 py-4">Description</th>
                <th class="px-6 py-4">Amount</th>
                <th class="px-6 py-4">Status</th>
                <th class="px-6 py-4 text-right">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr v-for="r in filteredItems" :key="r.id" class="hover:bg-blue-50/30 transition-colors">
                <td class="px-6 py-4 font-mono text-sm text-slate-500">#{{ r.id }}</td>
                <td class="px-6 py-4">
                  <div class="font-bold text-sm text-slate-800">{{ r.adder?.name || '-' }}</div>
                  <div class="text-xs text-slate-500">{{ r.team?.name || r.event?.name || '-' }}</div>
                </td>
                <td class="px-6 py-4">
                  <div class="font-medium text-slate-800">{{ r.content }}</div>
                  <div class="text-xs text-slate-500 bg-gray-100 inline-block px-1.5 py-0.5 rounded mt-1">{{ r.reim_type }}</div>
                </td>
                <td class="px-6 py-4 font-bold text-slate-700">${{ r.amount?.toLocaleString() }}</td>
                <td class="px-6 py-4">
                  <span class="px-2.5 py-1 rounded-full text-xs font-medium border">
                    {{ r.status }}
                  </span>
                </td>
                <td class="px-6 py-4 text-right">
                  <!-- 可選：提供復原 -->
                  <button
                    @click="unarchiveReimbursement(r.id)"
                    class="px-4 py-2 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors inline-flex items-center gap-2"
                    title="Restore"
                  >
                    <i data-lucide="rotate-ccw" class="w-4 h-4"></i>
                    Restore
                  </button>
                </td>
              </tr>

              <tr v-if="filteredItems.length === 0">
                <td colspan="6" class="px-6 py-12 text-center text-slate-400">No archived records.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import api from '../api/axios';
import type { Reimbursement } from '../types';
import { useLucideIcons } from '../composables/useLucideIcons';

useLucideIcons();

const loading = ref(true);
const typeOptions = ref<string[]>([]);
const items = ref<Reimbursement[]>([]);

const searchQuery = ref('');
const statusFilter = ref('');
const typeFilter = ref('');

const archivedItems = computed(() => items.value.filter(r => !!r.isArchived));

const filteredItems = computed(() => {
  return archivedItems.value.filter(item => {
    const matchesSearch =
      item.content?.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
      item.adder?.name?.toLowerCase().includes(searchQuery.value.toLowerCase());

    const matchesStatus = statusFilter.value ? item.status === statusFilter.value : true;
    const matchesType = typeFilter.value ? item.reim_type === typeFilter.value : true;

    return matchesSearch && matchesStatus && matchesType;
  });
});

async function fetchTypeOptions() {
  const res = await api.get('/reimbursement-types-config');
  typeOptions.value = res.data.types || [];
}

async function fetchAllIncludeArchived() {
  const res = await api.get('/reimbursements', { params: { includeArchived: true } });
  items.value = res.data;
}

async function unarchiveReimbursement(id: number) {
  if (!confirm('Restore this archived record?')) return;
  try {
    await api.post(`/reimbursements/${id}/unarchive`);
    await fetchAllIncludeArchived();
  } catch (err) {
    console.error('Failed to unarchive reimbursement', err);
    alert('Failed to restore reimbursement');
  }
}

onMounted(async () => {
  loading.value = true;
  try {
    await Promise.all([fetchAllIncludeArchived(), fetchTypeOptions()]);
  } finally {
    loading.value = false;
  }
});
</script>
