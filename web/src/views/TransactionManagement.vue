<template>
  <div class="h-full flex flex-col overflow-hidden">
    <!-- Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">Transaction Management</h2>
        <p class="text-slate-500 text-sm mt-1">Track and manage financial transactions.</p>
      </div>
      <div class="flex items-center gap-4">
        <button @click="openModal()" class="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors shadow-sm">
          <i data-lucide="plus-circle" class="w-4 h-4"></i>
          New Transaction
        </button>
      </div>
    </header>

    <!-- Content Area -->
    <div class="flex-1 overflow-auto p-8 bg-slate-50">
      <!-- Loading placeholder shown until data is loaded -->
        <div v-if="loading" class="flex items-center justify-center h-64">
          <div class="flex flex-col items-center gap-3">
            <svg class="w-12 h-12 text-blue-600 animate-spin" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
            </svg>
            <div class="text-sm text-slate-600">Loading transactions...</div>
          </div>
        </div>
        <template v-else>
        <!-- Stats Cards -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
          <div class="w-12 h-12 rounded-full bg-sky-100 text-sky-600 flex items-center justify-center">
            <i data-lucide="credit-card" class="w-6 h-6"></i>
          </div>
          <div>
            <p class="text-sm font-medium text-slate-500">Balance</p>
            <h3 :class="['text-2xl font-bold', balance >= 0 ? 'text-emerald-700' : 'text-rose-700']">${{ balance.toLocaleString() }}</h3>
          </div>
        </div>
        <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
          <div class="w-12 h-12 rounded-full bg-emerald-100 text-emerald-600 flex items-center justify-center">
            <i data-lucide="arrow-down-left" class="w-6 h-6"></i>
          </div>
          <div>
            <p class="text-sm font-medium text-slate-500">Total Income</p>
            <h3 class="text-2xl font-bold text-slate-800">${{ totalIncome.toLocaleString() }}</h3>
          </div>
        </div>
        <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
          <div class="w-12 h-12 rounded-full bg-rose-100 text-rose-600 flex items-center justify-center">
            <i data-lucide="arrow-up-right" class="w-6 h-6"></i>
          </div>
          <div>
            <p class="text-sm font-medium text-slate-500">Total Expense</p>
            <h3 class="text-2xl font-bold text-slate-800">${{ totalExpense.toLocaleString() }}</h3>
          </div>
        </div>
      </div>

      <!-- Filters -->
      <div class="flex flex-col md:flex-row justify-between items-start md:items-center gap-4 mb-6">
        <div class="flex flex-wrap gap-2">
          <div class="relative group">
            <i data-lucide="search" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 w-4 h-4 group-focus-within:text-blue-500 transition-colors"></i>
            <input 
              v-model="searchQuery" 
              type="text" 
              placeholder="Search transactions..." 
              class="pl-9 pr-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none w-64 shadow-sm transition-all"
            >
          </div>
          <select v-model="eventFilter" class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50">
            <option :value="0">All Events</option>
            <option v-for="event in events" :key="event.id" :value="event.id">{{ event.name }}</option>
          </select>
        </div>
      </div>

      <!-- Table -->
      <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
        <table class="w-full text-left border-collapse">
          <thead>
            <tr class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-slate-500 uppercase tracking-wider">
              <th class="px-6 py-4">ID</th>
              <th class="px-6 py-4">Name</th>
              <th class="px-6 py-4">Type</th>
              <th class="px-6 py-4">Amount</th>
              <th class="px-6 py-4">Event</th>
              <th class="px-6 py-4">Operator</th>
              <th class="px-6 py-4">Date</th>
              <th class="px-6 py-4 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr v-for="t in filteredTransactions" :key="t.id" class="hover:bg-blue-50/30 transition-colors group">
              <td class="px-6 py-4 font-mono text-sm text-slate-500">#{{ t.id }}</td>
              <td class="px-6 py-4 font-medium text-slate-800">{{ t.name }}</td>
              <td class="px-6 py-4">
                <span :class="t.trans_type === 'Income' ? 'bg-emerald-100 text-emerald-700 border-emerald-200' : 'bg-rose-100 text-rose-700 border-rose-200'" class="px-2.5 py-1 rounded-full text-xs font-medium border">
                  {{ t.trans_type }}
                </span>
              </td>
              <td class="px-6 py-4 font-bold text-slate-700">${{ t.amount.toLocaleString() }}</td>
              <td class="px-6 py-4 text-slate-600">{{ t.event?.name || '-' }}</td>
              <td class="px-6 py-4 text-slate-600">{{ t.operator?.name || '-' }}</td>
              <td class="px-6 py-4 text-sm text-slate-500">{{ formatDate(t.created_at) }}</td>
              <td class="px-6 py-4 text-right">
                <div class="flex items-center justify-end gap-2">
                  <button @click="openModal(t)" class="p-2 text-slate-400 hover:text-blue-600 hover:bg-blue-50 rounded-lg transition-colors" title="Edit">
                    <i data-lucide="edit-2" class="w-4 h-4"></i>
                  </button>
                  <button @click="deleteTransaction(t.id)" class="p-2 text-slate-400 hover:text-rose-600 hover:bg-rose-50 rounded-lg transition-colors" title="Delete">
                    <i data-lucide="trash-2" class="w-4 h-4"></i>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="filteredTransactions.length === 0">
              <td colspan="8" class="px-6 py-12 text-center text-slate-400">
                <div class="flex flex-col items-center justify-center">
                  <i data-lucide="file-x" class="w-12 h-12 mb-3 text-slate-300"></i>
                  <p>No matching records found.</p>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      </template>
    </div>

    <!-- Modal -->
    <Transition name="fade">
      <div v-if="showModal" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4">
        <div class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden" @click.stop>
          <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
            <h3 class="font-bold text-lg text-slate-800">{{ isEditing ? 'Edit Transaction' : 'New Transaction' }}</h3>
            <button @click="closeModal" class="text-slate-400 hover:text-slate-600 transition-colors p-1">
              <svg class="w-5 h-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
          <form @submit.prevent="saveTransaction" class="p-6 space-y-4">
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Name</label>
              <input v-model="form.name" type="text" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Transaction Type</label>
              <select v-model="form.trans_type" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                <option value="" disabled>Select Type</option>
                <option value="Income">Income</option>
                <option value="Expense">Expense</option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Amount</label>
              <input v-model.number="form.amount" type="number" min="0" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Event (Optional)</label>
              <select v-model="form.event_id" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                <option :value="0">None</option>
                <option v-for="event in events" :key="event.id" :value="event.id">{{ event.name }}</option>
              </select>
            </div>
            <div class="pt-4 flex gap-3">
              <button type="submit" class="flex-1 py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors">
                Save
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import api from '../api/axios';
import { useAuthStore } from '../stores/auth';
import type { Transaction, Event } from '../types';
import { useLucideIcons } from '../composables/useLucideIcons';

const authStore = useAuthStore();
const transactions = ref<Transaction[]>([]);
const events = ref<Event[]>([]);
const loading = ref<boolean>(true);
const searchQuery = ref('');
const eventFilter = ref(0);
const showModal = ref(false);
const editingId = ref<number | null>(null);

const form = ref({
  name: '',
  trans_type: '',
  amount: 0,
  event_id: 0,
});

const isEditing = computed(() => !!editingId.value);

const filteredTransactions = computed(() => {
  return transactions.value.filter(t => {
    const matchesSearch = 
      t.name.toLowerCase().includes(searchQuery.value.toLowerCase());
    const matchesEvent = eventFilter.value ? t.event_id === eventFilter.value : true;
    return matchesSearch && matchesEvent;
  });
});

const totalIncome = computed(() => {
  return transactions.value.reduce((sum, t) => sum + (t.trans_type === 'Income' ? (t.amount || 0) : 0), 0);
});

const totalExpense = computed(() => {
  return transactions.value.reduce((sum, t) => sum + (t.trans_type === 'Expense' ? (t.amount || 0) : 0), 0);
});

const balance = computed(() => totalIncome.value - totalExpense.value);

onMounted(async () => {
  loading.value = true;
  try {
    await Promise.all([
      fetchTransactions(),
      fetchEvents(),
    ]);
    useLucideIcons();
  } finally {
    loading.value = false;
  }
});

async function fetchTransactions() {
  try {
    const res = await api.get('/transactions');
    transactions.value = res.data;
  } catch (err) {
    console.error('Failed to fetch transactions', err);
  }
}

async function fetchEvents() {
  try {
    const res = await api.get('/events');
    events.value = res.data;
  } catch (err) {
    console.error('Failed to fetch events', err);
  }
}

function formatDate(dateStr: string) {
  if (!dateStr) return '-';
  return new Date(dateStr).toLocaleDateString();
}

function openModal(transaction?: Transaction) {
  if (transaction) {
    editingId.value = transaction.id;
    form.value = {
      name: transaction.name,
      trans_type: transaction.trans_type,
      amount: transaction.amount,
      event_id: transaction.event_id || 0,
    };
  } else {
    editingId.value = null;
    form.value = {
      name: '',
      trans_type: '',
      amount: 0,
      event_id: 0,
    };
  }
  showModal.value = true;
}

function closeModal() {
  showModal.value = false;
  editingId.value = null;
}

async function saveTransaction() {
  if (form.value.amount < 0) {
    alert('Amount cannot be negative');
    return;
  }

  try {
    const payload = {
      ...form.value,
      event_id: form.value.event_id || null,
      operator_id: authStore.user?.id,
    };

    if (isEditing.value) {
      await api.put(`/transactions/${editingId.value}`, payload);
    } else {
      await api.post('/transactions', payload);
    }
    await fetchTransactions();
    closeModal();
  } catch (err: any) {
    console.error('Failed to save transaction', err);
    const msg = err.response?.data?.error || 'Failed to save transaction';
    alert(msg);
  }
}

async function deleteTransaction(id: number) {
  if (!confirm('Are you sure you want to delete this transaction?')) return;
  
  try {
    await api.delete(`/transactions/${id}`);
    await fetchTransactions();
  } catch (err) {
    console.error('Failed to delete transaction', err);
    alert('Failed to delete transaction');
  }
}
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
