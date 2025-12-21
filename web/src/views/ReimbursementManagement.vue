<template>
  <div class="h-full flex flex-col overflow-hidden">
    <!-- Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">報帳管理</h2>
        <p class="text-slate-500 text-sm mt-1">審核活動支出申請，追蹤預算執行狀況。</p>
      </div>
      <div class="flex items-center gap-4">
        <button class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors">
          <i data-lucide="bell" class="w-5 h-5"></i>
          <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"></span>
        </button>
        <router-link to="/reimbursements/approvals" class="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">
          <i data-lucide="clipboard-check" class="w-4 h-4"></i>
          待審核
        </router-link>
        <button @click="openModal()" class="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors shadow-sm">
          <i data-lucide="plus-circle" class="w-4 h-4"></i>
          申請報帳
        </button>
      </div>
    </header>

    <!-- Content Area -->
    <div class="flex-1 overflow-auto p-8 bg-slate-50">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
          <div class="w-12 h-12 rounded-full bg-amber-100 text-amber-600 flex items-center justify-center">
            <i data-lucide="clock" class="w-6 h-6"></i>
          </div>
          <div>
            <p class="text-sm font-medium text-slate-500">待審核申請</p>
            <h3 class="text-2xl font-bold text-slate-800">{{ pendingCount }} <span class="text-sm font-normal text-slate-400">筆</span></h3>
          </div>
        </div>
        <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
          <div class="w-12 h-12 rounded-full bg-blue-100 text-blue-600 flex items-center justify-center">
            <i data-lucide="dollar-sign" class="w-6 h-6"></i>
          </div>
          <div>
            <p class="text-sm font-medium text-slate-500">待審核總金額</p>
            <h3 class="text-2xl font-bold text-slate-800">${{ totalPendingAmount.toLocaleString() }}</h3>
          </div>
        </div>
        <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
          <div class="w-12 h-12 rounded-full bg-emerald-100 text-emerald-600 flex items-center justify-center">
            <i data-lucide="check-circle-2" class="w-6 h-6"></i>
          </div>
          <div>
            <p class="text-sm font-medium text-slate-500">已核准（未付款）</p>
            <h3 class="text-2xl font-bold text-slate-800">${{ totalApprovedUnpaidAmount.toLocaleString() }}</h3>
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
              placeholder="搜尋申請項目、申請人..." 
              class="pl-9 pr-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none w-64 shadow-sm transition-all"
            >
          </div>
          <select v-model="statusFilter" class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50">
            <option value="">所有狀態</option>
            <option value="Pending">待審核 (Pending)</option>
            <option value="Approved">已核准 (Approved)</option>
            <option value="Rejected">已退回 (Rejected)</option>
            <option value="Paid">已付款 (Paid)</option>
          </select>
          <select v-model="typeFilter" class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50">
            <option value="">所有類別</option>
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
              <th class="px-6 py-4">申請人 / 組別</th>
              <th class="px-6 py-4">項目說明</th>
              <th class="px-6 py-4">金額</th>
              <th class="px-6 py-4">狀態</th>
              <th class="px-6 py-4 text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr v-for="r in filteredItems" :key="r.id" class="hover:bg-blue-50/30 transition-colors group cursor-pointer">
              <td class="px-6 py-4 font-mono text-sm text-slate-500">#{{ r.id }}</td>
              <td class="px-6 py-4">
                <div class="flex items-center gap-3">
                  <div class="w-9 h-9 rounded-full bg-slate-800 text-white flex items-center justify-center font-bold text-sm">
                    {{ r.adder?.name?.charAt(0).toUpperCase() || '?' }}
                  </div>
                  <div>
                    <div class="font-bold text-sm text-slate-800">{{ r.adder?.name || '-' }}</div>
                    <div class="text-xs text-slate-500">{{ r.team?.name || r.event?.name || '-' }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4">
                <div class="font-medium text-slate-800">{{ r.content }}</div>
                <div class="text-xs text-slate-500 bg-gray-100 inline-block px-1.5 py-0.5 rounded mt-1">{{ r.reim_type }}</div>
              </td>
              <td class="px-6 py-4 font-bold text-slate-700">
                ${{ r.amount?.toLocaleString() }}
              </td>
              <td class="px-6 py-4">
                <span :class="statusBadgeClass(r.status)" class="px-2.5 py-1 rounded-full text-xs font-medium border flex items-center gap-1.5 w-fit">
                  <div :class="statusDotClass(r.status)" class="w-1.5 h-1.5 rounded-full"></div>
                  {{ statusText(r.status) }}
                </span>
              </td>
              <td class="px-6 py-4 text-right" @click.stop>
                <div class="flex items-center justify-end gap-2">
                  <button @click="openModal(r)" class="p-2 text-slate-400 hover:text-blue-600 hover:bg-blue-50 rounded-lg transition-colors" title="編輯">
                    <i data-lucide="edit-2" class="w-4 h-4"></i>
                  </button>
                  <button @click="deleteReimbursement(r.id)" class="p-2 text-slate-400 hover:text-rose-600 hover:bg-rose-50 rounded-lg transition-colors" title="刪除">
                    <i data-lucide="trash-2" class="w-4 h-4"></i>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="filteredItems.length === 0">
              <td colspan="6" class="px-6 py-12 text-center text-slate-400">
                <div class="flex flex-col items-center justify-center">
                  <i data-lucide="file-x" class="w-12 h-12 mb-3 text-slate-300"></i>
                  <p>沒有找到符合條件的申請紀錄。</p>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Summary Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mt-8">
        <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm">
          <h3 class="font-bold text-slate-800 mb-4 flex items-center gap-2">
            <i data-lucide="pie-chart" class="w-5 h-5 text-blue-500"></i>
            金額摘要
          </h3>
          <div class="space-y-3">
            <div class="flex justify-between items-center">
              <span class="text-sm text-slate-500">已付款總額</span>
              <span class="font-bold text-slate-800">${{ totalPaidAmount.toLocaleString() }}</span>
            </div>
            <div class="flex justify-between items-center">
              <span class="text-sm text-slate-500">已核准（未付款）</span>
              <span class="font-bold text-slate-800">${{ totalApprovedUnpaidAmount.toLocaleString() }}</span>
            </div>
            <div class="flex justify-between items-center">
              <span class="text-sm text-slate-500">待審核金額</span>
              <span class="font-bold text-slate-800">${{ totalPendingAmount.toLocaleString() }}</span>
            </div>
          </div>
        </div>
        <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm">
          <h3 class="font-bold text-slate-800 mb-4 flex items-center gap-2">
            <i data-lucide="bar-chart-3" class="w-5 h-5 text-emerald-500"></i>
            數量統計
          </h3>
          <div class="space-y-3">
            <div class="flex justify-between items-center">
              <span class="text-sm text-slate-500">已付款筆數</span>
              <span class="font-bold text-slate-800">{{ paidCount }}</span>
            </div>
            <div class="flex justify-between items-center">
              <span class="text-sm text-slate-500">已核准（未付款）</span>
              <span class="font-bold text-slate-800">{{ approvedUnpaidCount }}</span>
            </div>
            <div class="flex justify-between items-center">
              <span class="text-sm text-slate-500">待審核筆數</span>
              <span class="font-bold text-slate-800">{{ pendingCount }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Modal -->
    <Transition name="fade">
      <div v-if="showModal" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4">
        <div class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden" @click.stop>
          <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
            <h3 class="font-bold text-lg text-slate-800">{{ isEditing ? '編輯報帳申請' : '新增報帳申請' }}</h3>
            <button @click="closeModal" class="text-slate-400 hover:text-slate-600 transition-colors">
              <i data-lucide="x" class="w-5 h-5"></i>
            </button>
          </div>
          <form @submit.prevent="saveReimbursement" class="p-6 space-y-4">
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">項目標題</label>
              <input v-model="form.content" type="text" placeholder="例如：迎新活動餐費" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">金額</label>
                <div class="relative">
                  <span class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500">$</span>
                  <input v-model.number="form.amount" type="number" required min="0" step="0.01" class="w-full pl-7 pr-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                </div>
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">類別</label>
                <select v-model="form.reim_type" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                  <option value="" disabled>選擇類別</option>
                  <option v-for="t in typeOptions" :key="t" :value="t">{{ t }}</option>
                </select>
              </div>
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">用途說明</label>
              <textarea v-model="form.purpose" rows="2" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm"></textarea>
            </div>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">活動</label>
                <select v-model="form.event_id" @change="filterTeams" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                  <option :value="0">無</option>
                  <option v-for="event in events" :key="event.id" :value="event.id">{{ event.name }}</option>
                </select>
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">組別</label>
                <select v-model="form.team_id" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                  <option :value="0">無</option>
                  <option v-for="team in filteredTeams" :key="team.id" :value="team.id">{{ team.name }}</option>
                </select>
              </div>
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">狀態</label>
              <select v-model="form.status" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                <option value="Pending">待審核</option>
                <option value="Approved">已核准</option>
                <option value="Rejected">已退回</option>
                <option value="Paid">已付款</option>
              </select>
            </div>
            <button type="submit" class="w-full py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors mt-2">
              送出申請
            </button>
          </form>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUpdated, computed } from 'vue';
import api from '../api/axios';
import type { Reimbursement, Event, Team } from '../types';
import { useAuthStore } from '../stores/auth';

const reimbursements = ref<Reimbursement[]>([]);
const events = ref<Event[]>([]);
const teams = ref<Team[]>([]);
const typeOptions = ref<string[]>([]);
const showModal = ref(false);
const editingId = ref<number | null>(null);
const authStore = useAuthStore();

const searchQuery = ref('');
const statusFilter = ref('');
const typeFilter = ref('');

const form = ref({
  content: '',
  amount: 0,
  reim_type: '',
  purpose: '',
  status: 'Pending',
  event_id: 0,
  team_id: 0,
});

const isEditing = computed(() => !!editingId.value);

// Computed filters
const filteredItems = computed(() => {
  return reimbursements.value.filter(item => {
    const matchesSearch = item.content?.toLowerCase().includes(searchQuery.value.toLowerCase()) || 
                          item.adder?.name?.toLowerCase().includes(searchQuery.value.toLowerCase());
    const matchesStatus = statusFilter.value ? item.status === statusFilter.value : true;
    const matchesType = typeFilter.value ? item.reim_type === typeFilter.value : true;
    return matchesSearch && matchesStatus && matchesType;
  });
});

// Summaries
const totalPaidAmount = computed(() =>
  reimbursements.value
    .filter(r => r.status === 'Paid')
    .reduce((sum, r) => sum + (r.amount || 0), 0)
);

const totalApprovedUnpaidAmount = computed(() =>
  reimbursements.value
    .filter(r => r.status === 'Approved')
    .reduce((sum, r) => sum + (r.amount || 0), 0)
);

const totalPendingAmount = computed(() =>
  reimbursements.value
    .filter(r => r.status === 'Pending')
    .reduce((sum, r) => sum + (r.amount || 0), 0)
);

const paidCount = computed(() =>
  reimbursements.value.filter(r => r.status === 'Paid').length
);

const approvedUnpaidCount = computed(() =>
  reimbursements.value.filter(r => r.status === 'Approved').length
);

const pendingCount = computed(() =>
  reimbursements.value.filter(r => r.status === 'Pending').length
);

const filteredTeams = computed(() => {
  if (!form.value.event_id) return [];
  return teams.value.filter(t => t.event_id === form.value.event_id);
});

onMounted(async () => {
  await Promise.all([
    fetchReimbursements(),
    fetchEvents(),
    fetchTeams(),
    fetchTypeOptions(),
  ]);
  initIcons();
});

onUpdated(() => {
  initIcons();
});

const initIcons = () => {
  if ((window as any).lucide) {
    (window as any).lucide.createIcons();
  }
};

async function fetchReimbursements() {
  try {
    const res = await api.get('/reimbursements');
    reimbursements.value = res.data;
  } catch (err) {
    console.error('Failed to fetch reimbursements', err);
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

async function fetchTeams() {
  try {
    const res = await api.get('/teams');
    teams.value = res.data;
  } catch (err) {
    console.error('Failed to fetch teams', err);
  }
}

async function fetchTypeOptions() {
  try {
    const res = await api.get('/reimbursement-types-config');
    typeOptions.value = res.data.types || [];
  } catch (err) {
    console.error('Failed to fetch reimbursement types config', err);
  }
}

function statusBadgeClass(status: string) {
  switch(status) {
    case 'Pending': return 'bg-amber-100 text-amber-700 border-amber-200';
    case 'Approved': return 'bg-emerald-100 text-emerald-700 border-emerald-200';
    case 'Rejected': return 'bg-rose-100 text-rose-700 border-rose-200';
    case 'Paid': return 'bg-blue-100 text-blue-700 border-blue-200';
    default: return 'bg-gray-100 text-gray-600 border-gray-200';
  }
}

function statusDotClass(status: string) {
  switch(status) {
    case 'Pending': return 'bg-amber-500';
    case 'Approved': return 'bg-emerald-500';
    case 'Rejected': return 'bg-rose-500';
    case 'Paid': return 'bg-blue-500';
    default: return 'bg-gray-400';
  }
}

function statusText(status: string) {
  switch(status) {
    case 'Pending': return '待審核';
    case 'Approved': return '已核准';
    case 'Rejected': return '已退回';
    case 'Paid': return '已付款';
    default: return status;
  }
}

function openModal(reim?: Reimbursement) {
  if (reim) {
    editingId.value = reim.id;
    form.value = {
      content: reim.content,
      amount: reim.amount,
      reim_type: reim.reim_type,
      purpose: reim.purpose,
      status: reim.status,
      event_id: reim.event_id || 0,
      team_id: reim.team_id || 0,
    };
  } else {
    editingId.value = null;
    form.value = {
      content: '',
      amount: 0,
      reim_type: '',
      purpose: '',
      status: 'Pending',
      event_id: 0,
      team_id: 0,
    };
  }
  showModal.value = true;
}

function closeModal() {
  showModal.value = false;
  editingId.value = null;
}

function filterTeams() {
  const currentTeam = teams.value.find(t => t.id === form.value.team_id);
  if (currentTeam && currentTeam.event_id !== form.value.event_id) {
    form.value.team_id = 0;
  }
}

async function saveReimbursement() {
  try {
    const payload = {
      ...form.value,
      event_id: form.value.event_id || null,
      team_id: form.value.team_id || null,
      adder_id: authStore.user?.id,
    };

    if (isEditing.value) {
      await api.put(`/reimbursements/${editingId.value}`, payload);
    } else {
      await api.post('/reimbursements', payload);
    }
    await fetchReimbursements();
    closeModal();
  } catch (err) {
    console.error('Failed to save reimbursement', err);
    alert('Failed to save reimbursement');
  }
}

async function deleteReimbursement(id: number) {
  if (!confirm('確定要刪除這筆報帳紀錄嗎？')) return;
  
  try {
    await api.delete(`/reimbursements/${id}`);
    await fetchReimbursements();
  } catch (err) {
    console.error('Failed to delete reimbursement', err);
    alert('Failed to delete reimbursement');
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
