<template>
  <div class="h-full flex flex-col overflow-hidden">
    <!-- Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">Reimbursement Management</h2>
        <p class="text-slate-500 text-sm mt-1">Review expense requests and track budget execution.</p>
      </div>
      <div class="flex items-center gap-4">
        <button class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors">
          <i data-lucide="bell" class="w-5 h-5"></i>
          <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"></span>
        </button>
        <!-- Pending 按鈕 - 只有 Admin/Superuser 可以看到 -->
        <router-link 
          v-if="!isMember"
          to="/reimbursements/approvals" 
          class="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors"
        >
          <i data-lucide="clipboard-check" class="w-4 h-4"></i>
          Pending
        </router-link>

        <!-- NEW -->
        <router-link
          v-if="authStore.isAdmin"
          to="/reimbursements/archive"
          class="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors"
        >
          <i data-lucide="archive" class="w-4 h-4"></i>
          Archive
        </router-link>

        <button @click="openModal()" class="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors shadow-sm">
          <i data-lucide="plus-circle" class="w-4 h-4"></i>
          New Request
        </button>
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
          <div class="text-sm text-slate-600">Loading archived reimbursements...</div>
        </div>
      </div>

      <template v-else>
        <!-- Stats Cards -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
            <div class="w-12 h-12 rounded-full bg-amber-100 text-amber-600 flex items-center justify-center">
              <i data-lucide="clock" class="w-6 h-6"></i>
            </div>
            <div>
              <p class="text-sm font-medium text-slate-500">Pending Requests</p>
              <h3 class="text-2xl font-bold text-slate-800">{{ pendingCount }} <span class="text-sm font-normal text-slate-400">items</span></h3>
            </div>
          </div>

          <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
            <div class="w-12 h-12 rounded-full bg-blue-100 text-blue-600 flex items-center justify-center">
              <i data-lucide="dollar-sign" class="w-6 h-6"></i>
            </div>
            <div>
              <p class="text-sm font-medium text-slate-500">Total Pending Amount</p>
              <h3 class="text-2xl font-bold text-slate-800">${{ totalPendingAmount.toLocaleString() }}</h3>
            </div>
          </div>

          <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
            <div class="w-12 h-12 rounded-full bg-emerald-100 text-emerald-600 flex items-center justify-center">
              <i data-lucide="check-circle-2" class="w-6 h-6"></i>
            </div>
            <div>
              <p class="text-sm font-medium text-slate-500">Approved (Unpaid)</p>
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
                placeholder="Search items, applicants..."
                class="pl-9 pr-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none w-64 shadow-sm transition-all"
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

                    <!-- View Receipt button - shows if receipts exist -->
                    <button
                      v-if="r.receipts && r.receipts.length > 0"
                      @click="viewReceipts(r)"
                      class="w-8 h-8 flex items-center justify-center text-slate-400 hover:text-emerald-600 hover:bg-emerald-50 rounded-lg transition-colors"
                      title="View Receipts"
                    >
                      <i data-lucide="paperclip" class="w-4 h-4 pointer-events-none"></i>
                    </button>

                    <!--OLD:
                    <button @click="openModal(r)" class="p-2 text-slate-400 hover:text-blue-600 hover:bg-blue-50 rounded-lg transition-colors" title="Edit">
                      <i data-lucide="edit-2" class="w-4 h-4"></i>
                    </button>
                    -->

                    <!-- Edit button - 權限檢查:
                         Admin: 任意狀態可編輯
                         Superuser/Member: 僅 Pending 可編輯 -->
                    <button
                      v-if="canEdit(r)"
                      @click="openModal(r)"
                      class="w-8 h-8 flex items-center justify-center text-slate-400 hover:text-blue-600 hover:bg-blue-50 rounded-lg transition-colors"
                      title="Edit"
                      :disabled="!!(r as any).isArchived"
                      :class="(r as any).isArchived ? 'opacity-40 cursor-not-allowed' : ''"
                    >
                      <i data-lucide="edit-2" class="w-4 h-4 pointer-events-none"></i>
                    </button>

                    <!-- Archive (只有 Admin 才能用) -->
                    <button
                      v-if="authStore.isAdmin"
                      type="button"
                      @click="archiveReimbursement(r.id)"
                      class="w-8 h-8 flex items-center justify-center text-slate-400 hover:text-amber-600 hover:bg-amber-50 rounded-lg transition-colors"
                      title="Archive"
                    >
                      <i data-lucide="archive" class="w-4 h-4 pointer-events-none"></i>
                    </button>

                    <!-- Delete button - 權限檢查:
                         Admin: 任意狀態可刪除
                         Superuser/Member: 僅 Pending 可刪除 -->
                    <button
                      v-if="canDelete(r)"
                      @click="deleteReimbursement(r.id)"
                      class="w-8 h-8 flex items-center justify-center text-slate-400 hover:text-rose-600 hover:bg-rose-50 rounded-lg transition-colors"
                      title="Delete"
                      :disabled="!!(r as any).isArchived"
                      :class="(r as any).isArchived ? 'opacity-40 cursor-not-allowed' : ''"
                    >
                      <i data-lucide="trash-2" class="w-4 h-4 pointer-events-none"></i>
                    </button>

                  </div>
                </td>
              </tr>

              <tr v-if="filteredItems.length === 0">
                <td colspan="6" class="px-6 py-12 text-center text-slate-400">
                  <div class="flex flex-col items-center justify-center">
                    <i data-lucide="file-x" class="w-12 h-12 mb-3 text-slate-300"></i>
                    <p>No matching records found.</p>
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
              Financial Summary
            </h3>
            <div class="space-y-3">
              <div class="flex justify-between items-center">
                <span class="text-sm text-slate-500">Total Paid</span>
                <span class="font-bold text-slate-800">${{ totalPaidAmount.toLocaleString() }}</span>
              </div>
              <div class="flex justify-between items-center">
                <span class="text-sm text-slate-500">Approved (Unpaid)</span>
                <span class="font-bold text-slate-800">${{ totalApprovedUnpaidAmount.toLocaleString() }}</span>
              </div>
              <div class="flex justify-between items-center">
                <span class="text-sm text-slate-500">Pending Amount</span>
                <span class="font-bold text-slate-800">${{ totalPendingAmount.toLocaleString() }}</span>
              </div>
            </div>
          </div>

          <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm">
            <h3 class="font-bold text-slate-800 mb-4 flex items-center gap-2">
              <i data-lucide="bar-chart-3" class="w-5 h-5 text-emerald-500"></i>
              Quantity Statistics
            </h3>
            <div class="space-y-3">
              <div class="flex justify-between items-center">
                <span class="text-sm text-slate-500">Paid Count</span>
                <span class="font-bold text-slate-800">{{ paidCount }}</span>
              </div>
              <div class="flex justify-between items-center">
                <span class="text-sm text-slate-500">Approved (Unpaid)</span>
                <span class="font-bold text-slate-800">{{ approvedUnpaidCount }}</span>
              </div>
              <div class="flex justify-between items-center">
                <span class="text-sm text-slate-500">Pending Count</span>
                <span class="font-bold text-slate-800">{{ pendingCount }}</span>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Modal -->
    <Transition name="fade">
      <div v-if="showModal" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4">
        <div class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden" @click.stop>
          <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
            <h3 class="font-bold text-lg text-slate-800">{{ isEditing ? 'Edit Reimbursement' : 'New Reimbursement' }}</h3>
            <button type="button" @click="closeModal" class="w-8 h-8 flex items-center justify-center text-slate-400 hover:text-slate-600 hover:bg-gray-100 rounded-lg transition-colors">
              <svg class="w-5 h-5 pointer-events-none" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
          <form @submit.prevent="saveReimbursement" class="p-6 space-y-4">
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Subject</label>
              <input v-model="form.content" type="text" placeholder="e.g., Orientation Food Expense" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Amount</label>
                <div class="relative">
                  <span class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500">$</span>
                  <input v-model.number="form.amount" type="number" required min="0" step="0.01" class="w-full pl-7 pr-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                </div>
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Category</label>
                <select v-model="form.reim_type" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                  <option value="" disabled>Select Category</option>
                  <option v-for="t in typeOptions" :key="t" :value="t">{{ t }}</option>
                </select>
              </div>
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Purpose Description</label>
              <textarea v-model="form.purpose" rows="2" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm"></textarea>
            </div>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Event</label>
                <select v-model="form.event_id" @change="filterTeams" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                  <option :value="0">None</option>
                  <option v-for="event in availableEvents" :key="event.id" :value="event.id">{{ event.name }}</option>
                </select>
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Team</label>
                <select v-model="form.team_id" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                  <option :value="0">None</option>
                  <option v-for="team in filteredTeams" :key="team.id" :value="team.id">{{ team.name }}</option>
                </select>
              </div>
            </div>
            <!-- Status - Member 只能看到固定的 Pending，Admin/Superuser 可以選擇 -->
            <div v-if="!isMember">
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Status</label>
              <select v-model="form.status" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                <option value="Pending">Pending</option>
                <option value="Approved">Approved</option>
                <option value="Rejected">Rejected</option>
                <option value="Paid">Paid</option>
              </select>
            </div>
            <div v-else>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Status</label>
              <div class="w-full px-4 py-2 bg-slate-100 border border-gray-200 rounded-lg text-sm text-slate-600 cursor-not-allowed">
                Pending
              </div>
            </div>

            <!-- Receipt Upload Section -->
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Receipt / Invoice</label>
              
              <!-- Existing receipts when editing -->
              <div v-if="existingReceipts.length > 0" class="mb-3">
                <div class="text-xs text-slate-500 mb-1">Existing receipts:</div>
                <div class="flex flex-wrap gap-2">
                  <div 
                    v-for="receipt in existingReceipts" 
                    :key="receipt.id"
                    class="flex items-center gap-1 px-2 py-1 bg-blue-50 text-blue-600 rounded text-xs group relative z-0"
                  >
                    <a 
                      :href="'http://localhost:8080' + receipt.path"
                      target="_blank"
                      class="flex items-center gap-1 hover:underline relative z-10"
                    >
                      <i data-lucide="file-text" class="w-3 h-3 pointer-events-none"></i>
                      Receipt #{{ receipt.id }}
                    </a>
                    <button 
                      type="button"
                      @click.stop="deleteExistingReceipt(receipt.id)"
                      class="ml-1 p-0.5 text-slate-400 hover:text-red-500 hover:bg-red-50 rounded transition-colors relative z-20"
                      title="Delete receipt"
                    >
                      <i data-lucide="x" class="w-3 h-3 pointer-events-none"></i>
                    </button>
                  </div>
                </div>
              </div>

              <!-- File input -->
              <div 
                class="border-2 border-dashed border-gray-200 rounded-lg p-4 text-center hover:border-blue-400 transition-colors cursor-pointer"
                @click="triggerFileInput"
                @dragover.prevent
                @drop.prevent="handleFileDrop"
              >
                <input 
                  ref="fileInputRef"
                  type="file" 
                  accept="image/jpeg,image/png,application/pdf"
                  multiple
                  class="hidden"
                  @change="handleFileSelect"
                />
                <div v-if="selectedFiles.length === 0" class="text-slate-400">
                  <i data-lucide="upload-cloud" class="w-8 h-8 mx-auto mb-2"></i>
                  <p class="text-sm">Click or drag files here</p>
                  <p class="text-xs mt-1">JPG, PNG, or PDF (max 10MB each)</p>
                </div>
                <div v-else class="space-y-2">
                  <div 
                    v-for="(file, index) in selectedFiles" 
                    :key="index"
                    class="flex items-center justify-between bg-slate-50 rounded-lg p-2"
                  >
                    <div class="flex items-center gap-2">
                      <!-- Preview thumbnail for images -->
                      <img 
                        v-if="file.type.startsWith('image/')" 
                        :src="getFilePreview(file)"
                        class="w-10 h-10 object-cover rounded"
                      />
                      <div v-else class="w-10 h-10 bg-red-50 rounded flex items-center justify-center">
                        <i data-lucide="file-text" class="w-5 h-5 text-red-500"></i>
                      </div>
                      <div class="text-left">
                        <p class="text-xs font-medium text-slate-700 truncate max-w-[150px]">{{ file.name }}</p>
                        <p class="text-xs text-slate-400">{{ formatFileSize(file.size) }}</p>
                      </div>
                    </div>
                    <button 
                      type="button"
                      @click.stop="removeFile(index)"
                      class="p-1 text-slate-400 hover:text-red-500 transition-colors"
                    >
                      <i data-lucide="x" class="w-4 h-4"></i>
                    </button>
                  </div>
                </div>
              </div>
            </div>

            <button type="submit" :disabled="isUploading" class="w-full py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors mt-2 disabled:opacity-50 disabled:cursor-not-allowed">
              <span v-if="isUploading" class="flex items-center justify-center gap-2">
                <svg class="w-4 h-4 animate-spin" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                </svg>
                Uploading...
              </span>
              <span v-else>Submit Request</span>
            </button>
          </form>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import api from '../api/axios';
import type { Reimbursement, Event, Team, TeamUser, Receipt } from '../types';
import { useAuthStore } from '../stores/auth';
import { useLucideIcons } from '../composables/useLucideIcons';
import Swal from 'sweetalert2';

useLucideIcons();

const reimbursements = ref<Reimbursement[]>([]);
const events = ref<EventModel[]>([]);
const teams = ref<Team[]>([]);
const myTeams = ref<TeamUser[]>([]); // Teams the current user belongs to
const loading = ref<boolean>(true);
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

// File upload state
const selectedFiles = ref<File[]>([]);
const existingReceipts = ref<Receipt[]>([]);
const isUploading = ref(false);
const fileInputRef = ref<HTMLInputElement | null>(null);

const isEditing = computed(() => !!editingId.value);

// ========== 角色判斷 ==========
const isMember = computed(() => {
  const role = authStore.user?.role?.name;
  return role === 'Member';
});

const isSuperuser = computed(() => {
  const role = authStore.user?.role?.name;
  return role === 'Superuser';
});

const isAdmin = computed(() => authStore.isAdmin);

// ========== 權限矩陣 ==========
// | Action    | Admin      | Superuser      | Member       |
// |-----------|------------|----------------|--------------|
// | Read      | ✅ 所有人  | ✅ 同組        | ✅ 自己      |
// | Edit      | ✅ 任意狀態| ✅ 僅Pending   | ✅ 僅Pending |
// | Delete    | ✅         | ✅ 僅Pending   | ✅ 僅Pending |
// | Archive   | ✅         | ❌             | ❌           |
// | Approve   | ✅         | ✅ 同組        | ❌           |

// NEW
const activeReimbursements = computed(() =>
  reimbursements.value.filter(r => !(r as any).isArchived)
);

// Computed filters - 根據角色過濾可見的報帳記錄
const filteredItems = computed(() => {
  const currentUserId = authStore.user?.id;
  const userTeamIds = myTeams.value.map(mt => mt.team_id);
  
  // 第一層過濾：根據角色決定可見範圍
  let visibleItems = activeReimbursements.value;
  
  if (isMember.value) {
    // Member: 只能看到自己的記錄
    visibleItems = visibleItems.filter(item => item.adder_id === currentUserId);
  } else if (isSuperuser.value) {
    // Superuser: 只能看到同組的記錄
    visibleItems = visibleItems.filter(item => userTeamIds.includes(item.team_id));
  }
  // Admin: 可以看到所有記錄 (不需過濾)
  
  // 第二層過濾：搜尋、狀態、類型
  return visibleItems.filter(item => {
    const matchesSearch = item.content?.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                          item.adder?.name?.toLowerCase().includes(searchQuery.value.toLowerCase());
    const matchesStatus = statusFilter.value ? item.status === statusFilter.value : true;
    const matchesType = typeFilter.value ? item.reim_type === typeFilter.value : true;
    return matchesSearch && matchesStatus && matchesType;
  });
});

// ========== 權限檢查函式 ==========

/**
 * 檢查當前用戶是否可以編輯該記錄
 * Admin: 任意狀態可編輯
 * Superuser/Member: 僅 Pending 可編輯
 */
function canEdit(r: Reimbursement): boolean {
  if ((r as any).isArchived) return false;
  if (isAdmin.value) return true;
  // Superuser/Member 只能編輯 Pending 狀態
  return r.status === 'Pending';
}

/**
 * 檢查當前用戶是否可以刪除該記錄
 * Admin: 任意狀態可刪除
 * Superuser/Member: 僅 Pending 可刪除
 */
function canDelete(r: Reimbursement): boolean {
  if ((r as any).isArchived) return false;
  if (isAdmin.value) return true;
  // Superuser/Member 只能刪除 Pending 狀態
  return r.status === 'Pending';
}

// Summaries只算未封存
const totalPaidAmount = computed(() =>
  activeReimbursements.value
    .filter(r => r.status === 'Paid')
    .reduce((sum, r) => sum + (r.amount || 0), 0)
);

const totalApprovedUnpaidAmount = computed(() =>
  activeReimbursements.value
    .filter(r => r.status === 'Approved')
    .reduce((sum, r) => sum + (r.amount || 0), 0)
);

const totalPendingAmount = computed(() =>
  activeReimbursements.value
    .filter(r => r.status === 'Pending')
    .reduce((sum, r) => sum + (r.amount || 0), 0)
);

const paidCount = computed(() =>
  activeReimbursements.value.filter(r => r.status === 'Paid').length
);

const approvedUnpaidCount = computed(() =>
  activeReimbursements.value.filter(r => r.status === 'Approved').length
);

const pendingCount = computed(() =>
  activeReimbursements.value.filter(r => r.status === 'Pending').length
);

const filteredTeams = computed(() => {
  if (!form.value.event_id) return [];
  const eventTeams = teams.value.filter(t => t.event_id === form.value.event_id);
  
  // 所有使用者都只能看到自己所屬的 team (不論 role 層級)
  return eventTeams.filter(t => 
    myTeams.value.some(mt => mt.team_id === t.id)
  );
});

// Available events for dropdown - 所有使用者都只能看到自己加入的 event
const availableEvents = computed(() => {
  // 所有使用者都只能看到自己所屬的 event (不論 role 層級)
  // 透過 myTeams 查找對應的 team，再取得 event_id
  const myEventIds = new Set<number>();
  myTeams.value.forEach(mt => {
    const team = teams.value.find(t => t.id === mt.team_id);
    if (team && team.event_id) {
      myEventIds.add(team.event_id);
    }
  });
  
  return events.value.filter(e => myEventIds.has(e.id));
});

/**
 * 頁面載入時抓取的資料表 (Database Tables Fetched On Mount):
 * 
 * 1. fetchReimbursements() => GET /reimbursements
 *    - Table: `reimbursements` (主表)
 *    - Preload: `users` (adder), `teams`, `events`, `receipts`
 * 
 * 2. fetchEvents() => GET /events  
 *    - Table: `events` (主表)
 *    - Preload: `teams`, `team_users`
 * 
 * 3. fetchTeams() => GET /teams
 *    - Table: `teams` (主表)
 *    - Preload: `events`
 * 
 * 4. fetchTypeOptions() => GET /reimbursement-types-config
 *    - Source: config file (不是資料庫)
 * 
 * 5. extractMyTeamsFromEvents() => 從 events 資料提取
 *    - Source: events.value (已 preload teams 和 team_users)
 *    - 過濾: 只保留當前使用者的 team_user 記錄
 *    - 注意: Member 角色沒有 /team-users API 權限 (403)，所以改從 events 提取
 */
onMounted(async () => {
  loading.value = true;
  try {
    // 第一階段：抓取所有基本資料
    await Promise.all([
      fetchReimbursements(),  // reimbursements + users + teams + events + receipts
      fetchEvents(),          // events + teams + team_users (preloaded)
      fetchTeams(),           // teams + events  
      fetchTypeOptions(),     // config (非 DB)
    ]);
    
    // 第二階段：從已抓取的 events 資料中提取當前用戶的團隊成員關係
    // (必須在 fetchEvents 完成後才能執行)
    extractMyTeamsFromEvents();
  } finally {
    loading.value = false;
  }
});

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

/**
 * 抓取當前使用者所屬的團隊 (Fetch Current User's Teams)
 * 
 * 由於 Member 角色沒有 /team-users API 的讀取權限 (返回 403)，
 * 改用已抓取的 events 資料來提取使用者的團隊成員關係。
 * events API 已經 preload 了 teams 和 team_users。
 */
function extractMyTeamsFromEvents() {
  console.log('=== extractMyTeamsFromEvents DEBUG ===');
  
  const currentUserId = authStore.user?.id;
  console.log('1. currentUserId:', currentUserId);
  console.log('2. events.value:', events.value);
  
  if (!currentUserId) {
    console.warn('3. 警告: 沒有找到 currentUserId!');
    myTeams.value = [];
    return;
  }
  
  // 從 events 中提取該用戶所屬的所有 team_users
  const userTeamUsers: TeamUser[] = [];
  
  events.value.forEach(event => {
    console.log(`   Event "${event.name}" (id=${event.id}):`, event.teams);
    (event.teams || []).forEach(team => {
      console.log(`     Team "${team.name}" (id=${team.id}), team_users:`, team.team_users);
      (team.team_users || []).forEach(tu => {
        if (tu.user_id === currentUserId) {
          // 加入 team_id 資訊，用於後續查找 event_id
          userTeamUsers.push({
            ...tu,
            team_id: team.id
          });
        }
      });
    });
  });
  
  myTeams.value = userTeamUsers;
  console.log('3. 提取出的 myTeams:', myTeams.value);
  console.log('=== END extractMyTeamsFromEvents DEBUG ===');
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
    case 'Pending': return 'Pending';
    case 'Approved': return 'Approved';
    case 'Rejected': return 'Rejected';
    case 'Paid': return 'Paid';
    default: return status;
  }
}

async function openModal(reim?: Reimbursement) {
  if (reim && (reim as any).isArchived) {
    await Swal.fire({
      title: 'Archived',
      text: 'This record is archived and cannot be edited.',
      icon: 'info',
      confirmButtonText: 'OK',
      buttonsStyling: false,
      customClass: {
        popup: 'rounded-2xl shadow-2xl',
        confirmButton:
          'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
      },
    })
    return
  }

  if (reim) {
    editingId.value = reim.id
    form.value = {
      content: reim.content,
      amount: reim.amount,
      reim_type: reim.reim_type,
      purpose: reim.purpose,
      status: reim.status,
      event_id: reim.event_id || 0,
      team_id: reim.team_id || 0,
    }
    // Load existing receipts for this reimbursement
    try {
      const res = await api.get(`/receipts/by-reimbursement/${reim.id}`);
      existingReceipts.value = res.data || [];
    } catch (err) {
      console.error('Failed to load existing receipts', err);
      existingReceipts.value = [];
    }
  } else {
    editingId.value = null
    form.value = {
      content: '',
      amount: 0,
      reim_type: '',
      purpose: '',
      status: 'Pending',
      event_id: 0,
      team_id: 0,
    }
    existingReceipts.value = [];
  }
  selectedFiles.value = [];
  showModal.value = true
}

// ========== Receipt Functions ==========

function viewReceipt(receipt: Receipt) {
  const url = getReceiptUrl(receipt.path);
  window.open(url, '_blank');
}

// ========== Receipt Upload Functions ==========

function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement;
  if (input.files) {
    const newFiles = Array.from(input.files);
    // Validate file size (5MB limit)
    const validFiles = newFiles.filter(file => {
      if (file.size > 5 * 1024 * 1024) {
        Swal.fire({
          title: 'File Too Large',
          text: `${file.name} exceeds 5MB limit`,
          icon: 'warning',
          confirmButtonText: 'OK',
          buttonsStyling: false,
          customClass: {
            popup: 'rounded-2xl shadow-2xl',
            confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
          },
        });
        return false;
      }
      return true;
    });
    selectedFiles.value = [...selectedFiles.value, ...validFiles];
  }
  // Reset input to allow selecting the same file again
  input.value = '';
}

function removeSelectedFile(index: number) {
  selectedFiles.value.splice(index, 1);
}

function isImageFile(file: File): boolean {
  return file.type.startsWith('image/');
}

function isImagePath(path: string): boolean {
  const ext = path.toLowerCase().split('.').pop();
  return ['jpg', 'jpeg', 'png', 'gif', 'webp'].includes(ext || '');
}

function getFilePreviewUrl(file: File): string {
  return URL.createObjectURL(file);
}

function getReceiptUrl(path: string): string {
  // Path is like /uploads/receipts/xxx.pdf - serve from backend
  return `http://localhost:8080${path}`;
}

async function deleteExistingReceipt(receiptId: number) {
  if (!editingId.value) return;
  
  const ok = await confirmDanger(
    'Delete Receipt?',
    'This will permanently remove the receipt file.',
    'Delete'
  );
  if (!ok) return;

  try {
    await api.delete(`/reimbursements/${editingId.value}/receipts/${receiptId}`);
    existingReceipts.value = existingReceipts.value.filter(r => r.id !== receiptId);
  } catch (err) {
    console.error('Failed to delete receipt', err);
    await Swal.fire({
      title: 'Error',
      text: 'Failed to delete receipt',
      icon: 'error',
      confirmButtonText: 'OK',
      buttonsStyling: false,
      customClass: {
        popup: 'rounded-2xl shadow-2xl',
        confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
      },
    });
  }
}

async function uploadReceipts(reimId: number) {
  for (const file of selectedFiles.value) {
    const formData = new FormData();
    formData.append('file', file);
    
    try {
      await api.post(`/reimbursements/${reimId}/receipts`, formData, {
        headers: { 'Content-Type': 'multipart/form-data' }
      });
    } catch (err) {
      console.error(`Failed to upload ${file.name}`, err);
    }
  }
  selectedFiles.value = [];
}

function closeModal() {
  showModal.value = false;
  editingId.value = null;
  selectedFiles.value = [];
  existingReceipts.value = [];
  isUploading.value = false;
}

function filterTeams() {
  const currentTeam = teams.value.find(t => t.id === form.value.team_id);
  if (currentTeam && currentTeam.event_id !== form.value.event_id) {
    form.value.team_id = 0;
  }
}

async function saveReimbursement() {
  try {
    isUploading.value = true;
    
    // 安全性檢查：Member 角色只能提交 status='Pending'
    const statusToSubmit = isMember.value ? 'Pending' : form.value.status;
    
    const payload = {
      ...form.value,
      status: statusToSubmit,
      event_id: form.value.event_id || null,
      team_id: form.value.team_id || null,
      //adder_id: authStore.user?.id,
    };

    let reimId: number;
    if (isEditing.value) {
      await api.put(`/reimbursements/${editingId.value}`, payload);
      reimId = editingId.value!;
    } else {
      const res = await api.post('/reimbursements', payload);
      reimId = res.data.id;
    }
    
    // Upload files if any selected
    if (selectedFiles.value.length > 0) {
      await uploadReceipts(reimId);
    }
    
    await fetchReimbursements();
    closeModal();
  } catch (err: any) {
    console.error('Failed to save reimbursement', err);
    isUploading.value = false;
    
    // Handle MEMBERSHIP_INVALID error (race condition: user removed from team)
    if (err.response?.data?.error === 'MEMBERSHIP_INVALID') {
      await Swal.fire({
        title: 'Membership Invalid',
        text: err.response.data.message || 'You are no longer a member of this team. Please refresh your page.',
        icon: 'warning',
        confirmButtonText: 'Refresh',
        buttonsStyling: false,
        customClass: {
          popup: 'rounded-2xl shadow-2xl',
          confirmButton: 'px-6 py-3 rounded-xl bg-amber-600 text-white font-semibold hover:bg-amber-700',
        },
      });
      await fetchTeams(); // Refresh available teams
      closeModal();
    } else {
      await Swal.fire({
        title: 'Error',
        text: 'Failed to save reimbursement. Please try again.',
        icon: 'error',
        confirmButtonText: 'OK',
        buttonsStyling: false,
        customClass: {
          popup: 'rounded-2xl shadow-2xl',
          confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
        },
      });
    }
  }
}

// ========== File Upload Functions ==========

async function uploadReceipts(reimId: number) {
  for (const file of selectedFiles.value) {
    const formData = new FormData();
    formData.append('file', file);
    formData.append('reim_id', reimId.toString());
    
    try {
      await api.post('/receipts/upload', formData, {
        headers: { 'Content-Type': 'multipart/form-data' }
      });
    } catch (err) {
      console.error('Failed to upload file:', file.name, err);
      // Continue with other files even if one fails
    }
  }
}

function triggerFileInput() {
  fileInputRef.value?.click();
}

function handleFileSelect(e: unknown) {
  const event = e as { target: HTMLInputElement | null };
  if (event.target?.files) {
    addFiles(Array.from(event.target.files));
  }
}

function handleFileDrop(event: DragEvent) {
  if (event.dataTransfer?.files) {
    addFiles(Array.from(event.dataTransfer.files));
  }
}

function addFiles(files: File[]) {
  const maxSize = 10 * 1024 * 1024; // 10MB
  const allowedTypes = ['image/jpeg', 'image/png', 'application/pdf'];
  
  for (const file of files) {
    // Validate file type
    if (!allowedTypes.includes(file.type)) {
      Swal.fire({
        title: 'Invalid File Type',
        text: `"${file.name}" is not a valid file type. Only JPG, PNG, and PDF are allowed.`,
        icon: 'warning',
        confirmButtonText: 'OK',
        buttonsStyling: false,
        customClass: {
          popup: 'rounded-2xl shadow-2xl',
          confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
        },
      });
      continue;
    }
    
    // Validate file size
    if (file.size > maxSize) {
      Swal.fire({
        title: 'File Too Large',
        text: `"${file.name}" exceeds the 10MB limit.`,
        icon: 'warning',
        confirmButtonText: 'OK',
        buttonsStyling: false,
        customClass: {
          popup: 'rounded-2xl shadow-2xl',
          confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
        },
      });
      continue;
    }
    
    selectedFiles.value.push(file);
  }
}

function removeFile(index: number) {
  selectedFiles.value.splice(index, 1);
}

async function deleteExistingReceipt(receiptId: number) {
  const confirmed = await Swal.fire({
    title: 'Delete Receipt?',
    text: 'This will permanently delete this receipt.',
    icon: 'warning',
    showCancelButton: true,
    confirmButtonText: 'Delete',
    cancelButtonText: 'Cancel',
    reverseButtons: true,
    buttonsStyling: false,
    customClass: {
      popup: 'rounded-2xl shadow-2xl',
      confirmButton: 'px-6 py-3 rounded-xl bg-red-600 text-white font-semibold hover:bg-red-700',
      cancelButton: 'px-6 py-3 rounded-xl border border-gray-300 text-gray-700 font-semibold hover:bg-gray-50 mr-3',
    },
  });
  
  if (!confirmed.isConfirmed) return;
  
  try {
    await api.delete(`/receipts/${receiptId}`);
    // Remove from local array
    existingReceipts.value = existingReceipts.value.filter(r => r.id !== receiptId);
    // Also refresh the main reimbursements list so the paperclip icon updates
    await fetchReimbursements();
  } catch (err) {
    console.error('Failed to delete receipt', err);
    await Swal.fire({
      title: 'Error',
      text: 'Failed to delete receipt. Please try again.',
      icon: 'error',
      confirmButtonText: 'OK',
      buttonsStyling: false,
      customClass: {
        popup: 'rounded-2xl shadow-2xl',
        confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
      },
    });
  }
}

function getFilePreview(file: File): string {
  return URL.createObjectURL(file);
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B';
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
}

function viewReceipts(reim: Reimbursement) {
  const receipts = reim.receipts;
  if (!receipts || receipts.length === 0) return;
  
  // If single receipt, open directly
  if (receipts.length === 1) {
    window.open('http://localhost:8080' + receipts[0]!.path, '_blank');
    return;
  }
  
  // If multiple receipts, show a selection dialog
  const links = receipts.map(r => 
    `<a href="http://localhost:8080${r.path}" target="_blank" class="block p-2 text-blue-600 hover:bg-blue-50 rounded">${r.path.split('/').pop()}</a>`
  ).join('');
  
  Swal.fire({
    title: 'Attached Receipts',
    html: `<div class="text-left max-h-60 overflow-y-auto">${links}</div>`,
    confirmButtonText: 'Close',
    buttonsStyling: false,
    customClass: {
      popup: 'rounded-2xl shadow-2xl',
      confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
    },
  });
}

async function confirmDanger(title: string, text: string, confirmText: string) {
  const res = await Swal.fire({
    title,
    text,
    icon: 'warning',
    showCancelButton: true,
    confirmButtonText: confirmText,
    cancelButtonText: 'Cancel',
    reverseButtons: true,
    buttonsStyling: false,
    customClass: {
      popup: 'rounded-2xl shadow-2xl',
      confirmButton:
        'px-6 py-3 rounded-xl bg-red-600 text-white font-semibold hover:bg-red-700',
      cancelButton:
        'px-6 py-3 rounded-xl border border-gray-300 text-gray-700 font-semibold hover:bg-gray-50 mr-3',
    },
  })
  return res.isConfirmed
}


async function deleteReimbursement(id: number) {
  /*if (!confirm('Are you sure you want to delete this reimbursement record?')) return;*/
  const ok = await confirmDanger(
  'Delete this reimbursement?',
  'This action cannot be undone.',
  'Confirm Delete'
  )
  if (!ok) return
  try {
    await api.delete(`/reimbursements/${id}`);
    await fetchReimbursements();
  } catch (err) {
    console.error('Failed to delete reimbursement', err);
    alert('Failed to delete reimbursement');
  }
}


async function archiveReimbursement(id: number) {
  const ok = await confirmDanger(
    'Archive this reimbursement?',
    'Archived records cannot be edited.',
    'Confirm Archive'
  )
  if (!ok) return

  try {
    await api.post(`/reimbursements/${id}/archive`)
    await fetchReimbursements()

    await Swal.fire({
      title: 'Archived!',
      text: 'The reimbursement has been archived.',
      icon: 'success',
      confirmButtonText: 'OK',
      buttonsStyling: false,
      customClass: {
        popup: 'rounded-2xl shadow-2xl',
        confirmButton:
          'px-6 py-3 rounded-xl bg-emerald-600 text-white font-semibold hover:bg-emerald-700',
      },
    })
  } catch (err) {
    console.error('Failed to archive reimbursement', err)
    await Swal.fire({
      title: 'Error',
      text: 'Failed to archive reimbursement.',
      icon: 'error',
      confirmButtonText: 'OK',
      buttonsStyling: false,
      customClass: {
        popup: 'rounded-2xl shadow-2xl',
        confirmButton:
          'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
      },
    })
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
