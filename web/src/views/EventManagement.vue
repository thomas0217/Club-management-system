<template>
  <div class="h-full flex flex-col overflow-hidden" v-if="!showEditPanel">
    <!-- Success Banner -->
    <div v-if="successMessage" class="mx-8 mt-4 p-3 bg-emerald-50 border border-emerald-200 text-emerald-700 rounded-lg flex items-center gap-2">
      <i data-lucide="check-circle" class="w-5 h-5"></i>
      {{ successMessage }}
    </div>

    <!-- Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">活動管理</h2>
        <p class="text-slate-500 text-sm mt-1">建立與管理社團活動、組別及成員配置。</p>
      </div>
      <div class="flex items-center gap-4">
        <button class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors">
          <i data-lucide="bell" class="w-5 h-5"></i>
          <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"></span>
        </button>
        <button v-if="canEdit" @click="openModal()" class="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors shadow-sm">
          <i data-lucide="plus-circle" class="w-4 h-4"></i>
          新增活動
        </button>
      </div>
    </header>

    <!-- Content Area -->
    <div class="flex-1 overflow-auto p-8 bg-slate-50">
      <!-- Event Cards Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div v-for="event in events" :key="event.id" class="bg-white rounded-xl p-5 border border-gray-200 shadow-sm hover:shadow-md transition-all group relative cursor-pointer" @click="openEditPanel(event)">
          <!-- Actions -->
          <div class="absolute top-4 right-4 opacity-0 group-hover:opacity-100 transition-opacity flex gap-1" @click.stop>
            <button v-if="canEdit" @click="openEditPanel(event)" class="p-1.5 text-slate-400 hover:text-blue-600 rounded hover:bg-blue-50">
              <i data-lucide="edit-3" class="w-4 h-4"></i>
            </button>
            <button v-if="canEdit" @click="deleteEvent(event.id)" class="p-1.5 text-slate-400 hover:text-rose-600 rounded hover:bg-rose-50">
              <i data-lucide="trash-2" class="w-4 h-4"></i>
            </button>
          </div>

          <div class="flex items-center gap-3 mb-4">
            <div class="w-2 h-10 rounded-full bg-blue-500"></div>
            <div>
              <h3 class="font-bold text-base text-slate-800">{{ event.name }}</h3>
              <span class="text-xs text-slate-400">{{ formatDate(event.event_time) }}</span>
            </div>
          </div>

          <p class="text-sm text-slate-600 mb-4 line-clamp-2">{{ event.description || '無描述' }}</p>

          <div class="flex items-center justify-between pt-3 border-t border-gray-100">
            <div class="flex flex-wrap gap-1">
              <template v-if="event.teams && event.teams.length">
                <span v-for="team in event.teams.slice(0, 2)" :key="team.id" class="text-xs bg-slate-100 text-slate-600 px-2 py-0.5 rounded-full">
                  {{ team.name.length > 8 ? team.name.slice(0, 8) + '…' : team.name }}
                </span>
                <span v-if="event.teams.length > 2" class="text-xs text-slate-400">
                  +{{ event.teams.length - 2 }}
                </span>
              </template>
              <span v-else class="text-xs text-slate-400">無組別</span>
            </div>
            <span class="text-xs font-medium text-slate-500 flex items-center gap-1">
              <i data-lucide="users" class="w-3 h-3"></i>
              {{ getTotalMembers(event) }} 成員
            </span>
          </div>
        </div>

        <!-- Add New Card -->
        <button v-if="canEdit" @click="openModal()" class="border-2 border-dashed border-gray-200 rounded-xl p-5 flex flex-col items-center justify-center text-slate-400 hover:border-blue-400 hover:text-blue-500 hover:bg-blue-50/30 transition-all min-h-[200px]">
          <div class="w-10 h-10 rounded-full bg-gray-50 flex items-center justify-center mb-2">
            <i data-lucide="plus" class="w-5 h-5"></i>
          </div>
          <span class="text-sm font-medium">建立新活動</span>
        </button>
      </div>
    </div>

    <!-- Create Modal -->
    <Transition name="fade">
      <div v-if="showModal" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4">
        <div class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden" @click.stop>
          <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
            <h3 class="font-bold text-lg text-slate-800">{{ isEditing ? '編輯活動' : '新增活動' }}</h3>
            <button @click="closeModal" class="text-slate-400 hover:text-slate-600 transition-colors">
              <i data-lucide="x" class="w-5 h-5"></i>
            </button>
          </div>
          <form @submit.prevent="saveEvent" class="p-6 space-y-4">
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">活動名稱</label>
              <input v-model="form.name" type="text" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">活動描述</label>
              <textarea v-model="form.description" rows="3" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm"></textarea>
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">活動時間</label>
              <input type="datetime-local" v-model="form.event_time" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
            <p class="text-xs text-slate-400 italic">
              組別與成員管理請在建立後使用「編輯」功能。
            </p>
            <div class="pt-4 flex gap-3">
              <button type="button" @click="closeModal" class="flex-1 py-2.5 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">取消</button>
              <button type="submit" class="flex-1 py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors">
                儲存
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>
  </div>

  <!-- Edit Event Panel -->
  <div v-else class="h-full flex flex-col overflow-hidden">
    <!-- Edit Panel Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-4 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div class="flex items-center gap-2 text-sm text-slate-500">
        <button @click="closeEditPanel" class="hover:text-slate-800 cursor-pointer flex items-center gap-1">
          <i data-lucide="arrow-left" class="w-4 h-4"></i>
          活動列表
        </button>
        <i data-lucide="chevron-right" class="w-4 h-4"></i>
        <span class="font-bold text-slate-800">{{ form.name }}</span>
      </div>
      <div class="flex items-center gap-3">
        <button @click="closeEditPanel" class="px-4 py-2 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">
          返回
        </button>
        <button @click="saveEvent" class="px-4 py-2 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors">
          儲存變更
        </button>
      </div>
    </header>

    <!-- Edit Panel Body -->
    <div class="flex-1 flex overflow-hidden">
      <!-- Left Panel: Event Info -->
      <div class="w-80 bg-white border-r border-gray-200 flex flex-col overflow-y-auto shrink-0">
        <div class="p-6 space-y-6">
          <div>
            <h3 class="text-sm font-bold text-slate-800 mb-4 flex items-center gap-2">
              <i data-lucide="info" class="w-4 h-4 text-blue-500"></i>
              活動基本資訊
            </h3>
            <div class="space-y-4">
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">活動名稱</label>
                <input v-model="form.name" type="text" class="w-full px-3 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm font-medium transition-all">
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">活動描述</label>
                <textarea v-model="form.description" rows="3" class="w-full px-3 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm transition-all"></textarea>
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">活動時間</label>
                <input type="datetime-local" v-model="form.event_time" class="w-full px-3 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm transition-all">
              </div>
            </div>
          </div>

          <div class="pt-6 border-t border-gray-100">
            <h3 class="text-sm font-bold text-slate-800 mb-4 flex items-center gap-2">
              <i data-lucide="pie-chart" class="w-4 h-4 text-emerald-500"></i>
              預算概況
            </h3>
            <div class="p-4 bg-slate-50 rounded-xl border border-gray-100">
              <div class="flex justify-between items-end mb-2">
                <span class="text-xs text-slate-500 font-medium">總預算</span>
                <span class="text-lg font-bold text-slate-800">${{ totalBudget.toLocaleString() }}</span>
              </div>
              <div class="text-xs text-slate-400">
                共 {{ form.teams.length }} 個組別
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Panel: Teams Grid -->
      <div class="flex-1 flex flex-col bg-slate-50/50 min-w-0 overflow-y-auto">
        <div class="p-8">
          <div class="flex justify-between items-end mb-6">
            <div>
              <h2 class="text-lg font-bold text-slate-800">組別列表</h2>
              <p class="text-sm text-slate-500">定義活動的功能性分組與預算上限。</p>
            </div>
            <button @click="addTeam" class="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 text-slate-700 rounded-lg hover:bg-gray-50 transition-colors shadow-sm text-sm font-medium">
              <i data-lucide="plus" class="w-4 h-4"></i>
              新增組別
            </button>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
            <div v-for="(team, index) in form.teams" :key="team.id || index" class="bg-white rounded-xl p-5 border border-gray-200 shadow-sm hover:shadow-md transition-all group relative">
              <!-- Delete Button -->
              <button @click="removeTeam(index)" class="absolute top-3 right-3 p-1 text-slate-400 hover:text-rose-600 hover:bg-rose-50 rounded opacity-0 group-hover:opacity-100 transition-all">
                <i data-lucide="x" class="w-4 h-4"></i>
              </button>

              <div class="mb-4">
                <input v-model="team.name" placeholder="組別名稱" class="text-base font-bold text-slate-800 bg-transparent border-b border-transparent hover:border-gray-200 focus:border-blue-500 outline-none w-full pb-1 transition-all">
              </div>

              <div class="bg-slate-50 rounded-lg p-3 mb-4 border border-slate-100">
                <div class="flex justify-between items-center mb-1">
                  <span class="text-xs text-slate-500 font-medium">預算上限</span>
                </div>
                <div class="relative">
                  <span class="absolute left-2 top-1/2 -translate-y-1/2 text-slate-500 text-sm">$</span>
                  <input type="number" v-model.number="team.budget" min="0" class="w-full pl-6 pr-2 py-1.5 bg-white border border-gray-200 rounded text-sm font-bold text-slate-800 focus:ring-2 focus:ring-blue-500 outline-none">
                </div>
              </div>

              <button @click="toggleTeamDetails(index)" class="w-full py-2 text-sm text-slate-500 hover:text-blue-600 hover:bg-blue-50 rounded-lg transition-colors flex items-center justify-center gap-1">
                <i :data-lucide="expandedTeamIndex === index ? 'chevron-up' : 'chevron-down'" class="w-4 h-4"></i>
                {{ expandedTeamIndex === index ? '收起成員' : '展開成員' }} ({{ team.team_users?.length || 0 }})
              </button>

              <!-- Expanded Members -->
              <div v-if="expandedTeamIndex === index" class="mt-4 pt-4 border-t border-gray-100">
                <h4 class="text-xs font-semibold text-slate-500 uppercase tracking-wider mb-3">成員列表</h4>
                <div class="max-h-48 overflow-y-auto space-y-2">
                  <label v-for="user in users" :key="user.id" class="flex items-center gap-2 p-2 rounded hover:bg-slate-50 cursor-pointer transition-colors">
                    <input type="checkbox" :checked="isUserInSpecificTeam(index, user.id)" @change="toggleUserInSpecificTeam(index, user.id)" class="w-4 h-4 text-blue-600 rounded border-gray-300 focus:ring-blue-500">
                    <span class="text-sm text-slate-700">{{ user.name }}</span>
                    <span class="text-xs text-slate-400">({{ user.school || '-' }})</span>
                  </label>
                </div>
              </div>
            </div>

            <!-- Add New Team Card -->
            <button @click="addTeam" class="border-2 border-dashed border-gray-200 rounded-xl p-5 flex flex-col items-center justify-center text-slate-400 hover:border-blue-400 hover:text-blue-500 hover:bg-blue-50/30 transition-all min-h-[160px]">
              <div class="w-10 h-10 rounded-full bg-gray-50 flex items-center justify-center mb-2">
                <i data-lucide="plus" class="w-5 h-5"></i>
              </div>
              <span class="text-sm font-medium">建立新組別</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUpdated, computed } from 'vue';
import api from '../api/axios';
import type { Event, Team, User, TeamUser } from '../types';
import { useAuthStore } from '../stores/auth';

const events = ref<Event[]>([]);
const users = ref<User[]>([]);
const successMessage = ref('');
const showModal = ref(false);
const showEditPanel = ref(false);
const editingId = ref<number | null>(null);
const expandedTeamIndex = ref<number | null>(null);
const authStore = useAuthStore();

interface TeamForm extends Omit<Team, 'id' | 'event_id'> {
  id?: number;
  event_id?: number;
  team_users: TeamUser[];
}

const form = ref({
  name: '',
  description: '',
  event_time: '',
  teams: [] as TeamForm[],
});

const isEditing = computed(() => !!editingId.value);
const canEdit = computed(() => {
  const role = authStore.user?.role?.name;
  return role === 'Admin' || role === 'Superuser';
});

const totalBudget = computed(() => {
  return form.value.teams.reduce((sum, t) => sum + (t.budget || 0), 0);
});

onMounted(async () => {
  await Promise.all([fetchEvents(), fetchUsers()]);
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

async function fetchEvents() {
  try {
    const res = await api.get('/events');
    events.value = res.data;
  } catch (err) {
    console.error('Failed to fetch events', err);
  }
}

async function fetchUsers() {
  try {
    const res = await api.get('/users');
    users.value = res.data;
  } catch (err) {
    console.error('Failed to fetch users', err);
  }
}

function formatDate(dateString: string) {
  if (!dateString) return '';
  return new Date(dateString).toLocaleString('zh-TW');
}

function getTotalMembers(event: Event) {
  if (!event.teams) return 0;
  return event.teams.reduce((sum, t) => sum + (t.team_users?.length || 0), 0);
}

function openModal(event?: Event) {
  if (event) {
    editingId.value = event.id;
    const date = new Date(event.event_time);
    const offset = date.getTimezoneOffset() * 60000;
    const localISOTime = (new Date(date.getTime() - offset)).toISOString().slice(0, 16);
    
    const teams = event.teams?.map(t => ({
      ...t,
      team_users: t.team_users ? [...t.team_users] : []
    })) || [];

    form.value = {
      name: event.name,
      description: event.description,
      event_time: localISOTime,
      teams: teams,
    };
  } else {
    editingId.value = null;
    form.value = {
      name: '',
      description: '',
      event_time: '',
      teams: [],
    };
  }
  showModal.value = true;
}

function closeModal() {
  showModal.value = false;
  editingId.value = null;
}

function addTeam() {
  form.value.teams.push({
    name: '',
    budget: 0,
    team_users: []
  });
}

function removeTeam(index: number) {
  form.value.teams.splice(index, 1);
}

function openEditPanel(event: Event) {
  openModal(event);
  showModal.value = false;
  showEditPanel.value = true;
}

function closeEditPanel() {
  showEditPanel.value = false;
  expandedTeamIndex.value = null;
}

function toggleTeamDetails(index: number) {
  expandedTeamIndex.value = expandedTeamIndex.value === index ? null : index;
}

function isUserInSpecificTeam(teamIndex: number, userId: number) {
  const team = form.value.teams[teamIndex];
  if (!team) return false;
  return team.team_users.some(tu => tu.user_id === userId);
}

function toggleUserInSpecificTeam(teamIndex: number, userId: number) {
  const team = form.value.teams[teamIndex];
  if (!team) return;
  const index = team.team_users.findIndex(tu => tu.user_id === userId);

  if (index === -1) {
    team.team_users.push({
      team_id: team.id || 0,
      user_id: userId,
    });
  } else {
    team.team_users.splice(index, 1);
  }
}

async function saveEvent() {
  try {
    const eventPayload = {
      name: form.value.name,
      description: form.value.description,
      event_time: new Date(form.value.event_time).toISOString(),
    };

    let eventId = editingId.value;

    if (isEditing.value && eventId) {
      await api.put(`/events/${eventId}`, eventPayload);
      
      const originalEvent = events.value.find(e => e.id === eventId);
      const originalTeams = originalEvent?.teams || [];
      
      const currentTeamIds = form.value.teams.map(t => t.id).filter(id => id);
      const teamsToDelete = originalTeams.filter(t => !currentTeamIds.includes(t.id));
      for (const t of teamsToDelete) {
        await api.delete(`/teams/${t.id}`);
      }

      for (const team of form.value.teams) {
        let teamId = team.id;
        const teamPayload = {
          name: team.name,
          budget: team.budget,
          event_id: eventId,
        };

        if (teamId) {
          await api.put(`/teams/${teamId}`, teamPayload);
        } else {
          const res = await api.post('/teams', teamPayload);
          teamId = res.data.id;
        }

        const originalTeam = originalTeams.find(t => t.id === teamId);
        const originalUserIds = originalTeam?.team_users?.map(tu => tu.user_id) || [];
        const currentUserIds = team.team_users.map(tu => tu.user_id);

        const usersToAdd = currentUserIds.filter(uid => !originalUserIds.includes(uid));
        for (const uid of usersToAdd) {
          try {
            await api.post('/team-users', { team_id: teamId, user_id: uid });
          } catch (e) {
            console.warn(`Failed to add user ${uid} to team ${teamId}`, e);
          }
        }

        const usersToRemove = originalUserIds.filter(uid => !currentUserIds.includes(uid));
        for (const uid of usersToRemove) {
          try {
            await api.delete(`/team-users/${teamId}/${uid}`);
          } catch (e) {
            console.warn(`Failed to remove user ${uid} from team ${teamId}`, e);
          }
        }
      }

    } else {
      const res = await api.post('/events', eventPayload);
      eventId = res.data.id;

      for (const team of form.value.teams) {
        const teamPayload = {
          name: team.name,
          budget: team.budget,
          event_id: eventId,
        };
        const teamRes = await api.post('/teams', teamPayload);
        const teamId = teamRes.data.id;

        for (const tu of team.team_users) {
          await api.post('/team-users', { team_id: teamId, user_id: tu.user_id });
        }
      }
    }

    await fetchEvents();

    if (showEditPanel.value) {
      showEditPanel.value = false;
      expandedTeamIndex.value = null;
      successMessage.value = '變更已儲存成功！';
      setTimeout(() => {
        successMessage.value = '';
      }, 3000);
    } else {
      closeModal();
      successMessage.value = '活動已建立成功！';
      setTimeout(() => {
        successMessage.value = '';
      }, 3000);
    }
  } catch (err) {
    console.error('Failed to save event', err);
    alert('儲存失敗，請稍後再試');
  }
}

async function deleteEvent(id: number) {
  if (!confirm('確定要刪除這個活動嗎？此操作無法復原。')) return;
  
  try {
    await api.delete(`/events/${id}`);
    await fetchEvents();
  } catch (err) {
    console.error('Failed to delete event', err);
    alert('刪除失敗');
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

.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
