<template>
  <div class="h-full flex flex-col overflow-hidden">
    <!-- Header -->
    <header
      class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0"
    >
      <div>
        <h2 class="text-2xl font-bold text-slate-800">Reimbursement Archive</h2>
        <p class="text-slate-500 text-sm mt-1">Archived records (read-only).</p>
      </div>

      <div class="flex items-center gap-4">
        <router-link
          to="/reimbursements"
          class="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors"
        >
          <i data-lucide="arrow-left" class="w-4 h-4"></i>
          Back
        </router-link>
      </div>
    </header>

    <!-- Content -->
    <div class="flex-1 overflow-auto p-8 bg-slate-50">
     
      <div v-if="loading" class="flex items-center justify-center h-64">
        <div class="flex flex-col items-center gap-3">
          <svg
            class="w-12 h-12 text-blue-600 animate-spin"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
          </svg>
          <div class="text-sm text-slate-600">Loading archived reimbursements...</div>
        </div>
      </div>


      <div v-else>
        <!-- Summary Cards -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-6">
          <div class="bg-white border border-gray-200 rounded-xl p-6 shadow-sm">
            <div class="flex items-center justify-between">
              <div>
                <div class="text-sm text-slate-500">Archived Records</div>
                <div class="text-2xl font-bold text-slate-800 mt-1">{{ archivedCount }}</div>
              </div>
              <div class="w-12 h-12 rounded-full bg-blue-50 flex items-center justify-center">
                <i data-lucide="archive" class="w-6 h-6 text-blue-600"></i>
              </div>
            </div>
          </div>

          <div class="bg-white border border-gray-200 rounded-xl p-6 shadow-sm">
            <div class="flex items-center justify-between">
              <div>
                <div class="text-sm text-slate-500">Total Archived Amount</div>
                <div class="text-2xl font-bold text-slate-800 mt-1">{{ formatMoney(totalArchivedAmount) }}</div>
              </div>
              <div class="w-12 h-12 rounded-full bg-emerald-50 flex items-center justify-center">
                <i data-lucide="dollar-sign" class="w-6 h-6 text-emerald-600"></i>
              </div>
            </div>
          </div>

          <div class="bg-white border border-gray-200 rounded-xl p-6 shadow-sm">
            <div class="flex items-center justify-between">
              <div>
                <div class="text-sm text-slate-500">Filtered Results</div>
                <div class="text-2xl font-bold text-slate-800 mt-1">{{ filteredItems.length }}</div>
              </div>
              <div class="w-12 h-12 rounded-full bg-slate-100 flex items-center justify-center">
                <i data-lucide="filter" class="w-6 h-6 text-slate-600"></i>
              </div>
            </div>
          </div>
        </div>

        <!-- Filters -->
        <div class="bg-white border border-gray-200 rounded-xl p-4 shadow-sm mb-6">
          <div class="flex flex-col lg:flex-row gap-3 lg:items-center">
            <div class="flex-1">
              <div class="relative">
                <i data-lucide="search" class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2"></i>
                <input
                  v-model="searchQuery"
                  type="text"
                  placeholder="Search content / applicant..."
                  class="w-full pl-9 pr-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-200 focus:border-blue-400"
                />
              </div>
            </div>

            <div class="flex gap-3">
              <select
                v-model="statusFilter"
                class="px-3 py-2 border border-gray-300 rounded-lg text-sm bg-white text-slate-700 focus:outline-none focus:ring-2 focus:ring-blue-200 focus:border-blue-400"
              >
                <option value="">All Status</option>
                <option value="Pending">Pending</option>
                <option value="Approved">Approved</option>
                <option value="Rejected">Rejected</option>
                <option value="Paid">Paid</option>
              </select>

              <select
                v-model="typeFilter"
                class="px-3 py-2 border border-gray-300 rounded-lg text-sm bg-white text-slate-700 focus:outline-none focus:ring-2 focus:ring-blue-200 focus:border-blue-400"
              >
                <option value="">All Categories</option>
                <option v-for="t in typeOptions" :key="t" :value="t">{{ t }}</option>
              </select>

              <button
                @click="resetFilters"
                class="px-3 py-2 border border-gray-300 rounded-lg text-sm bg-white text-slate-600 hover:bg-gray-50 transition-colors flex items-center gap-2"
              >
                <i data-lucide="rotate-ccw" class="w-4 h-4"></i>
                Reset
              </button>
            </div>
          </div>
        </div>

        <!-- Empty state -->
        <div
          v-if="filteredItems.length === 0"
          class="bg-white border border-gray-200 rounded-xl p-10 shadow-sm text-center"
        >
          <div class="flex flex-col items-center gap-3">
            <div class="w-12 h-12 rounded-full bg-slate-100 flex items-center justify-center">
              <i data-lucide="inbox" class="w-6 h-6 text-slate-500"></i>
            </div>
            <div class="text-slate-800 font-semibold">No archived reimbursements found</div>
            <div class="text-slate-500 text-sm">Try changing the filters or search keywords.</div>
          </div>
        </div>

        <!-- Table -->
        <div v-else class="bg-white border border-gray-200 rounded-xl shadow-sm overflow-hidden">
          <div class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead class="bg-slate-50 border-b border-gray-200">
                <tr class="text-left text-slate-500">
                  <th class="px-6 py-4 font-semibold">ID</th>
                  <th class="px-6 py-4 font-semibold">APPLICANT / TEAM</th>
                  <th class="px-6 py-4 font-semibold">DESCRIPTION</th>
                  <th class="px-6 py-4 font-semibold">AMOUNT</th>
                  <th class="px-6 py-4 font-semibold">STATUS</th>
                  <th class="px-6 py-4 font-semibold text-right">ACTIONS</th>
                </tr>
              </thead>

              <tbody>
                <tr
                  v-for="item in filteredItems"
                  :key="item.id"
                  class="border-b border-gray-100 hover:bg-slate-50 transition-colors"
                >
                  <td class="px-6 py-4 text-slate-600">#{{ item.id }}</td>

                  <td class="px-6 py-4">
                    <div class="flex items-center gap-3">
                      <div class="w-9 h-9 rounded-full bg-slate-800 text-white flex items-center justify-center font-bold text-xs">
                        {{ (item.adder?.name?.charAt(0) || 'U').toUpperCase() }}
                      </div>
                      <div class="min-w-0">
                        <div class="font-semibold text-slate-800 truncate">
                          {{ item.adder?.name || 'Unknown' }}
                        </div>
                        <div class="text-xs text-slate-500 truncate">
                          {{ item.team?.name || '-' }}
                        </div>
                      </div>
                    </div>
                  </td>

                  <td class="px-6 py-4">
                    <div class="text-slate-800 font-semibold">
                      {{ item.content || '(no description)' }}
                    </div>
                    <div v-if="item.reim_type" class="mt-1 inline-flex items-center px-2 py-0.5 rounded-md bg-slate-100 text-slate-600 text-xs">
                      {{ item.reim_type }}
                    </div>
                  </td>

                  <td class="px-6 py-4 font-semibold text-slate-800">
                    {{ formatMoney(Number(item.amount || 0)) }}
                  </td>

                  <td class="px-6 py-4">
                    <span
                      class="inline-flex items-center gap-2 px-3 py-1 rounded-full text-xs font-semibold"
                      :class="statusBadgeClass(item.status)"
                    >
                      <span class="w-2 h-2 rounded-full" :class="statusDotClass(item.status)"></span>
                      {{ item.status || 'Unknown' }}
                    </span>
                  </td>

                  <td class="px-6 py-4">
                    <div class="flex justify-end gap-2">
                      <button
                        @click="unarchiveReimbursement(item.id)"
                        class="px-3 py-2 rounded-lg border border-gray-300 text-slate-600 hover:bg-gray-50 transition-colors flex items-center gap-2"
                        title="Restore (Unarchive)"
                      >
                        <i data-lucide="rotate-ccw" class="w-4 h-4"></i>
                        Restore
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="px-6 py-4 bg-white text-xs text-slate-500 border-t border-gray-100">
            Showing {{ filteredItems.length }} archived records
          </div>
        </div>
      </div>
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

const archivedItems = computed(() => items.value.filter(r => !!(r as any).isArchived));
const archivedCount = computed(() => archivedItems.value.length);

const totalArchivedAmount = computed(() => {
  return archivedItems.value.reduce((sum, r: any) => sum + Number(r.amount || 0), 0);
});

const filteredItems = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();

  return archivedItems.value.filter((item: any) => {
    const matchesSearch =
      !q ||
      (item.content || '').toLowerCase().includes(q) ||
      (item.adder?.name || '').toLowerCase().includes(q) ||
      (item.team?.name || '').toLowerCase().includes(q);

    const matchesStatus = statusFilter.value ? item.status === statusFilter.value : true;
    const matchesType = typeFilter.value ? item.reim_type === typeFilter.value : true;

    return matchesSearch && matchesStatus && matchesType;
  });
});

function resetFilters() {
  searchQuery.value = '';
  statusFilter.value = '';
  typeFilter.value = '';
}

function formatMoney(value: number) {
  const n = Number.isFinite(value) ? value : 0;
  return `$${n.toLocaleString(undefined, { minimumFractionDigits: 0, maximumFractionDigits: 2 })}`;
}

function statusBadgeClass(status?: string) {
  switch (status) {
    case 'Approved':
      return 'bg-emerald-50 text-emerald-700';
    case 'Pending':
      return 'bg-amber-50 text-amber-700';
    case 'Rejected':
      return 'bg-rose-50 text-rose-700';
    case 'Paid':
      return 'bg-blue-50 text-blue-700';
    default:
      return 'bg-slate-100 text-slate-600';
  }
}

function statusDotClass(status?: string) {
  switch (status) {
    case 'Approved':
      return 'bg-emerald-500';
    case 'Pending':
      return 'bg-amber-500';
    case 'Rejected':
      return 'bg-rose-500';
    case 'Paid':
      return 'bg-blue-500';
    default:
      return 'bg-slate-400';
  }
}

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
