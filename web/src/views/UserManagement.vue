<template>
  <div class="h-full flex flex-col overflow-hidden">
    <!-- Header -->
    <header
      class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0"
    >
      <div>
        <h2 class="text-2xl font-bold text-slate-800">User Management</h2>
        <p class="text-slate-500 text-sm mt-1">
          Manage system members, roles, and permissions.
        </p>
      </div>
      <div class="flex items-center gap-4">
        <button
          class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors"
        >
          <i data-lucide="bell" class="w-5 h-5"></i>
          <span
            class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"
          ></span>
        </button>
        <button
          @click="openModal()"
          class="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors shadow-sm"
        >
          <i data-lucide="user-plus" class="w-4 h-4"></i>
          Add User
        </button>
      </div>
    </header>

    <!-- Content Area -->
    <div class="flex-1 overflow-auto p-8 bg-slate-50">
      <div v-if="loading" class="flex items-center justify-center h-64">
        <div class="flex flex-col items-center gap-3">
          <svg
            class="w-12 h-12 text-blue-600 animate-spin"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle
              class="opacity-25"
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              stroke-width="4"
            ></circle>
            <path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
            ></path>
          </svg>
          <div class="text-sm text-slate-600">Loading users...</div>
        </div>
      </div>
      <template v-else>
        <!-- Filters & Stats -->
        <div
          class="flex flex-col md:flex-row justify-between items-start md:items-center gap-4 mb-6"
        >
          <div class="flex flex-wrap gap-2">
            <div class="relative group">
              <i
                data-lucide="search"
                class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 w-4 h-4 group-focus-within:text-blue-500 transition-colors"
              ></i>
              <input
                v-model="searchQuery"
                type="text"
                placeholder="Search name, account..."
                class="pl-9 pr-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none w-64 shadow-sm transition-all"
              />
            </div>
            <select
              v-model="roleFilter"
              class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50"
            >
              <option value="">All Roles</option>
              <option v-for="role in roles" :key="role.id" :value="role.id">
                {{ role.name }}
              </option>
            </select>

            <select
              v-model="sortKey"
              class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50"
            >
              <option value="id">Sort: ID</option>
              <option value="name">Sort: User Name</option>
              <option value="account">Sort: User Account</option>
              <option value="school">Sort: School</option>
              <option value="role">Sort: Role</option>
            </select>

            <button
              type="button"
              @click="toggleSortDir"
              class="px-4 py-2 bg-white border border-gray-200 rounded-lg text-slate-600 shadow-sm hover:bg-gray-50 transition-colors"
            >
              {{ sortDir === "asc" ? "Asc" : "Desc" }}
            </button>
          </div>

          <div class="flex items-center gap-4 text-sm text-slate-500">
            <span
              >Showing
              <strong class="text-slate-800">{{ filteredUsers.length }}</strong>
              users</span
            >
          </div>
        </div>

        <!-- User Table -->
        <div
          class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden"
        >
          <table class="w-full text-left border-collapse">
            <thead>
              <tr
                class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-slate-500 uppercase tracking-wider"
              >
                <th class="px-6 py-4">ID</th>
                <th class="px-6 py-4">User Info</th>
                <th class="px-6 py-4">School</th>
                <th class="px-6 py-4">Role</th>
                <th class="px-6 py-4 text-right">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <tr
                v-for="u in sortedUsers"
                :key="u.id"
                class="hover:bg-blue-50/30 transition-colors group"
              >
                <td class="px-6 py-4 font-mono text-sm text-slate-500">
                  #{{ u.id }}
                </td>
                <td class="px-6 py-4">
                  <div class="flex items-center gap-3">
                    <div
                      class="w-10 h-10 rounded-full bg-slate-800 text-white flex items-center justify-center font-bold text-sm"
                    >
                      {{ u.name?.charAt(0).toUpperCase() }}
                    </div>
                    <div>
                      <div class="font-bold text-slate-800">{{ u.name }}</div>
                      <div class="text-xs text-slate-500">{{ u.account }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 text-sm text-slate-600">
                  {{ u.school || "-" }}
                </td>
                <td class="px-6 py-4">
                  <span
                    :class="roleBadgeClass(u.role?.name)"
                    class="px-2.5 py-1 rounded-full text-xs font-medium border"
                  >
                    {{ u.role?.name }}
                  </span>
                </td>
                <td class="px-6 py-4 text-right">
                  <div class="flex items-center justify-end gap-2 opacity-0 group-hover:opacity-100 transition-opacity">
                    <button 
                      @click="openModal(u)" 
                      class="w-8 h-8 flex items-center justify-center text-slate-400 hover:text-blue-600 hover:bg-blue-50 rounded-lg transition-colors" 
                      title="Edit"
                    >
                      <i data-lucide="edit-2" class="w-4 h-4 pointer-events-none"></i>
                    </button>
                  </div>
                </td>
              </tr>
              <tr v-if="sortedUsers.length === 0">
                <td colspan="5" class="px-6 py-12 text-center text-slate-400">
                  <div class="flex flex-col items-center justify-center">
                    <i
                      data-lucide="search-x"
                      class="w-12 h-12 mb-3 text-slate-300"
                    ></i>
                    <p>No matching users found.</p>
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
      <div
        v-if="showModal"
        class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4"
      >
        <div
          class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden transform transition-all"
          @click.stop
        >
          <div
            class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50"
          >
            <h3 class="font-bold text-lg text-slate-800">
              {{ isEditing ? "Edit User" : "Add User" }}
            </h3>
            <button
              type="button"
              @click="closeModal"
              class="w-8 h-8 flex items-center justify-center text-slate-400 hover:text-slate-600 hover:bg-gray-100 rounded-lg transition-colors"
            >
              <svg
                xmlns="http://www.w3.org/2000/svg"
                class="w-5 h-5 pointer-events-none"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
          </div>

          <form @submit.prevent="saveUser" class="p-6 space-y-4">
            <div>
              <label
                class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5"
                >Name</label
              >
              <input
                v-model="form.name"
                type="text"
                required
                class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all"
              />
            </div>

            <div>
              <label
                class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5"
                >Account</label
              >
              <input
                v-model="form.account"
                type="text"
                required
                class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all"
              />
            </div>

            <div>
              <label
                class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5"
                >Password</label
              >
              <input
                v-model="form.password"
                type="password"
                :placeholder="isEditing ? 'Leave blank to keep unchanged' : ''"
                :required="!isEditing"
                class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all"
              />
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label
                  class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5"
                  >School</label
                >
                <input
                  v-model="form.school"
                  class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all"
                />
              </div>
              <div>
                <label
                  class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5"
                  >Role</label
                >
                <select
                  v-model="form.role_id"
                  required
                  class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm cursor-pointer"
                >
                  <option v-for="role in roles" :key="role.id" :value="role.id">
                    {{ role.name }}
                  </option>
                </select>
              </div>
            </div>

            <div>
              <label
                class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5"
                >Title</label
              >
              <input
                v-model="form.leader_title"
                class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all"
              />
            </div>

            <div>
              <label
                class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5"
                >Bank Account</label
              >
              <input
                v-model="form.bank_account"
                class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all"
              />
            </div>

            <div class="pt-4 flex gap-3">
              <button
                type="button"
                @click="closeModal"
                class="flex-1 py-2.5 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors"
              >
                Cancel
              </button>
              <button
                type="submit"
                class="flex-1 py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors"
              >
                {{ isEditing ? "Save Changes" : "Create Account" }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import api from "../api/axios";
import type { User, Role } from "../types";
import { useLucideIcons } from "../composables/useLucideIcons";

useLucideIcons();

const users = ref<User[]>([]);
const roles = ref<Role[]>([]);
const loading = ref<boolean>(true);
const showModal = ref(false);
const editingId = ref<number | null>(null);
const searchQuery = ref("");
const roleFilter = ref("");

type SortKey = "id" | "name" | "account" | "school" | "role";
const sortKey = ref<SortKey>("id");
const sortDir = ref<"asc" | "desc">("asc");

const form = ref({
  name: "",
  account: "",
  password: "",
  school: "",
  leader_title: "",
  bank_account: "",
  role_id: 0,
});

const isEditing = computed(() => !!editingId.value);

const filteredUsers = computed(() => {
  return users.value.filter((user) => {
    const matchesSearch =
      user.name?.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
      user.account?.toLowerCase().includes(searchQuery.value.toLowerCase());
    const matchesRole = roleFilter.value
      ? user.role_id === Number(roleFilter.value)
      : true;
    return matchesSearch && matchesRole;
  });
});

const sortedUsers = computed(() => {
  const decorated = filteredUsers.value.map((u, index) => ({ u, index }));
  const direction = sortDir.value === "asc" ? 1 : -1;

  function normalizeString(value: unknown): string {
    return String(value ?? "")
      .trim()
      .toLowerCase();
  }

  function roleRank(roleName?: string): number {
    // Higher number => higher permission
    switch ((roleName ?? "").trim()) {
      case "Superuser":
        return 4;
      case "Admin":
        return 3;
      case "Manager":
        return 2;
      case "Member":
        return 1;
      case "Forbidden":
        return 0;
      default:
        return -1;
    }
  }

  function sortValue(user: User): string | number {
    switch (sortKey.value) {
      case "id":
        return user.id ?? 0;
      case "name":
        return normalizeString(user.name);
      case "account":
        return normalizeString(user.account);
      case "school":
        return normalizeString(user.school);
      case "role":
        return roleRank(user.role?.name);
      default:
        return user.id ?? 0;
    }
  }

  decorated.sort((a, b) => {
    const av = sortValue(a.u);
    const bv = sortValue(b.u);

    let cmp = 0;
    if (typeof av === "number" && typeof bv === "number") {
      cmp = av - bv;
    } else {
      cmp = String(av).localeCompare(String(bv), undefined, {
        numeric: true,
        sensitivity: "base",
      });
    }

    if (cmp !== 0) return cmp * direction;
    return a.index - b.index;
  });

  return decorated.map((x) => x.u);
});

function toggleSortDir() {
  sortDir.value = sortDir.value === "asc" ? "desc" : "asc";
}

onMounted(async () => {
  loading.value = true;
  try {
    await Promise.all([fetchUsers(), fetchRoles()]);
  } finally {
    loading.value = false;
  }
});

async function fetchUsers() {
  try {
    const res = await api.get("/users");
    users.value = res.data;
  } catch (err) {
    console.error("Failed to fetch users", err);
  }
}

async function fetchRoles() {
  try {
    const res = await api.get("/roles");
    roles.value = res.data;
  } catch (err) {
    console.error("Failed to fetch roles", err);
  }
}

function roleBadgeClass(role?: string) {
  switch (role) {
    case "Admin":
    case "Superuser":
      return "bg-slate-800 text-white border-slate-700";
    case "Manager":
      return "bg-indigo-100 text-indigo-700 border-indigo-200";
    case "Forbidden":
      return "bg-rose-100 text-rose-700 border-rose-200";
    default:
      return "bg-gray-100 text-gray-600 border-gray-200";
  }
}

function openModal(user?: User) {
  if (user) {
    editingId.value = user.id;
    form.value = {
      name: user.name,
      account: user.account,
      password: "",
      school: user.school,
      leader_title: user.leader_title,
      bank_account: user.bank_account,
      role_id: user.role_id,
    };
  } else {
    editingId.value = null;
    form.value = {
      name: "",
      account: "",
      password: "",
      school: "",
      leader_title: "",
      bank_account: "",
      role_id: roles.value[0]?.id || 0,
    };
  }
  showModal.value = true;
}

function closeModal() {
  showModal.value = false;
  editingId.value = null;
}

async function saveUser() {
  try {
    const payload = { ...form.value };
    if (isEditing.value && !payload.password) {
      delete (payload as any).password;
    }
    payload.role_id = Number(payload.role_id);

    if (isEditing.value) {
      await api.put(`/users/${editingId.value}`, payload);
    } else {
      await api.post("/users", payload);
    }
    await fetchUsers();
    closeModal();
  } catch (err) {
    console.error("Failed to save user", err);
    alert("Failed to save user");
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
