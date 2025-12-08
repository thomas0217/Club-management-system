<template>
  <div class="event-management" v-if="!showEditPanel">
    <div v-if="successMessage" class="success-banner">
      {{ successMessage }}
    </div>
    <div class="header">
      <h1>Event Management</h1>
      <button v-if="canEdit" @click="openModal()" class="btn-primary">Add Event</button>
    </div>

    <div class="table-container">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Name</th>
            <th>Description</th>
            <th>Event Time</th>
            <th>Teams</th>
            <th v-if="canEdit">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="event in events" :key="event.id">
            <td>{{ event.id }}</td>
            <td>{{ event.name }}</td>
            <td>{{ event.description }}</td>
            <td>{{ formatDate(event.event_time) }}</td>
            <td>
              <template v-if="event.teams && event.teams.length">
                <template v-if="event.teams.length <= 3">
                  <span
                    v-for="team in event.teams"
                    :key="team.id"
                    class="team-badge"
                  >
                    {{ team.name }}
                  </span>
                </template>
                <template v-else>
                  <span
                    v-for="team in event.teams.slice(0, 2)"
                    :key="team.id"
                    class="team-badge"
                  >
                    {{ team.name.length > 8 ? team.name.slice(0, 8) + '…' : team.name }}
                  </span>
                  <span class="team-others">
                    and {{ event.teams.length - 2 }} other teams...
                  </span>
                </template>
              </template>
            </td>
            <td v-if="canEdit">
              <button @click="openEditPanel(event)" class="btn-secondary">Edit</button>
              <button @click="deleteEvent(event.id)" class="btn-delete">Delete</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="modal-overlay">
      <div class="modal">
        <h2>{{ isEditing ? 'Edit Event' : 'Add Event' }}</h2>
        <form @submit.prevent="saveEvent">
          <div class="form-group">
            <label>Name</label>
            <input v-model="form.name" required />
          </div>
          <div class="form-group">
            <label>Description</label>
            <textarea v-model="form.description" rows="3"></textarea>
          </div>
          <div class="form-group">
            <label>Event Time</label>
            <input type="datetime-local" v-model="form.event_time" required />
          </div>

          <!-- Teams Section moved to Edit Event panel -->
          <p class="hint-text">
            To manage teams and members, use the "Edit Event" button in the event list.
          </p>
          
          <div class="modal-actions">
            <button type="button" @click="closeModal" class="btn-cancel">Cancel</button>
            <button type="submit" class="btn-save">Save</button>
          </div>
        </form>
      </div>
    </div>

  </div>

  <!-- Edit Event Panel -->
  <div v-else class="edit-event-panel">
    <div class="edit-event-header">
      <div>
        <h2>Edit Event - {{ form.name }}</h2>
        <p class="edit-event-subtitle">Manage teams, members, and budgets for this event.</p>
      </div>
      <div class="edit-event-actions">
        <button class="btn-cancel" @click="closeEditPanel">Back</button>
        <button class="btn-save" @click="saveEvent">Save Changes</button>
      </div>
    </div>

    <div class="edit-event-body">
      <div class="event-info-card">
        <div class="form-group">
          <label>Name</label>
          <input v-model="form.name" />
        </div>
        <div class="form-group">
          <label>Description</label>
          <textarea v-model="form.description" rows="3"></textarea>
        </div>
        <div class="form-group">
          <label>Event Time</label>
          <input type="datetime-local" v-model="form.event_time" />
        </div>
      </div>

      <div class="teams-grid">
        <div class="teams-grid-header">
          <h3>Teams</h3>
          <button class="btn-add-team" @click="addTeam">Add Team</button>
        </div>

        <div class="teams-grid-list">
          <div
            v-for="(team, index) in form.teams"
            :key="team.id || index"
            class="team-card"
          >
            <div class="team-card-header">
              <input
                v-model="team.name"
                placeholder="Team Name"
                class="team-name-input"
              />
              <button class="btn-delete-team" @click="removeTeam(index)">X</button>
            </div>

            <div class="team-card-summary">
              <div class="summary-item">
                <span class="summary-label">Members</span>
                <span class="summary-value">{{ team.team_users?.length || 0 }}</span>
              </div>
              <div class="summary-item">
                <span class="summary-label">Budget</span>
                <input
                  type="number"
                  v-model.number="team.budget"
                  class="budget-input"
                  min="0"
                />
              </div>
            </div>

            <button class="btn-members" @click="toggleTeamDetails(index)">
              {{ expandedTeamIndex === index ? 'Hide Details' : 'Show Details' }}
            </button>

            <div v-if="expandedTeamIndex === index" class="team-card-details">
              <h4>Members</h4>
              <div class="member-list">
                <div
                  v-for="user in users"
                  :key="user.id"
                  class="member-item"
                >
                  <label>
                    <input
                      type="checkbox"
                      :checked="isUserInSpecificTeam(index, user.id)"
                      @change="toggleUserInSpecificTeam(index, user.id)"
                    />
                    {{ user.name }} ({{ user.school }})
                  </label>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import api from '../api/axios';
import type { Event, Team, User, TeamUser } from '../types';
import { useAuthStore } from '../stores/auth';

const events = ref<Event[]>([]);
const users = ref<User[]>([]);
const successMessage = ref('');
const showModal = ref(false);
const showEditPanel = ref(false);
const showMemberModal = ref(false);
const editingId = ref<number | null>(null);
const currentTeamIndex = ref<number>(0);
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

onMounted(async () => {
  await Promise.all([fetchEvents(), fetchUsers()]);
});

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
  return new Date(dateString).toLocaleString();
}

function openModal(event?: Event) {
  if (event) {
    editingId.value = event.id;
    const date = new Date(event.event_time);
    const offset = date.getTimezoneOffset() * 60000;
    const localISOTime = (new Date(date.getTime() - offset)).toISOString().slice(0, 16);
    
    // Deep copy teams to avoid mutating original data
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

// Team Management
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

// Member Management
function openMemberModal(index: number) {
  currentTeamIndex.value = index;
  showMemberModal.value = true;
}

function closeMemberModal() {
  showMemberModal.value = false;
}

function isUserInTeam(userId: number) {
  const team = form.value.teams[currentTeamIndex.value];
  if (!team) return false;
  return team.team_users.some(tu => tu.user_id === userId);
}

function toggleUserInTeam(userId: number) {
  const team = form.value.teams[currentTeamIndex.value];
  if (!team) return;
  const index = team.team_users.findIndex(tu => tu.user_id === userId);
  
  if (index === -1) {
    // Add user
    team.team_users.push({
      team_id: team.id || 0, // 0 for new teams
      user_id: userId
    });
  } else {
    // Remove user
    team.team_users.splice(index, 1);
  }
}

// Edit Event panel helpers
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
      // Update Event
      await api.put(`/events/${eventId}`, eventPayload);
      
      // Handle Teams Sync
      const originalEvent = events.value.find(e => e.id === eventId);
      const originalTeams = originalEvent?.teams || [];
      
      // 1. Delete removed teams
      const currentTeamIds = form.value.teams.map(t => t.id).filter(id => id);
      const teamsToDelete = originalTeams.filter(t => !currentTeamIds.includes(t.id));
      for (const t of teamsToDelete) {
        await api.delete(`/teams/${t.id}`);
      }

      // 2. Update or Create teams
      for (const team of form.value.teams) {
        let teamId = team.id;
        const teamPayload = {
          name: team.name,
          budget: team.budget,
          event_id: eventId,
        };

        if (teamId) {
          // Update Team
          await api.put(`/teams/${teamId}`, teamPayload);
        } else {
          // Create Team
          const res = await api.post('/teams', teamPayload);
          teamId = res.data.id;
        }

        // 3. Sync Members for this team
        // Get original members for this team (if it existed)
        const originalTeam = originalTeams.find(t => t.id === teamId);
        const originalUserIds = originalTeam?.team_users?.map(tu => tu.user_id) || [];
        const currentUserIds = team.team_users.map(tu => tu.user_id);

        // Add new members
        const usersToAdd = currentUserIds.filter(uid => !originalUserIds.includes(uid));
        for (const uid of usersToAdd) {
          try {
            await api.post('/team-users', { team_id: teamId, user_id: uid });
          } catch (e) {
            console.warn(`Failed to add user ${uid} to team ${teamId}`, e);
          }
        }

        // Remove deleted members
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
      // Create Event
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
      successMessage.value = 'Changes saved successfully.';
      setTimeout(() => {
        successMessage.value = '';
      }, 3000);
    } else {
      closeModal();
      successMessage.value = 'Event saved successfully.';
      setTimeout(() => {
        successMessage.value = '';
      }, 3000);
    }
  } catch (err) {
    console.error('Failed to save event', err);
    alert('Failed to save event');
  }
}

async function deleteEvent(id: number) {
  if (!confirm('Are you sure you want to delete this event?')) return;
  
  try {
    await api.delete(`/events/${id}`);
    await fetchEvents();
  } catch (err) {
    console.error('Failed to delete event', err);
    alert('Failed to delete event');
  }
}
</script>

<style scoped>
.event-management {
  padding: 2rem;
  color: #000000;
  font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
}

.success-banner {
  margin-bottom: 1rem;
  padding: 0.75rem 1rem;
  border-radius: 4px;
  background-color: #e8f8f2;
  color: #1e7f56;
  border: 1px solid #1e7f56;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.table-container {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

th,
td {
  padding: 1rem;
  text-align: left;
  border-bottom: 1px solid #eee;
  color: #2c3e50;
  font-size: 0.95rem;
}

th {
  background-color: #f8f9fa;
  font-weight: 600;
}
.btn-primary {
  background-color: #42b983;
  color: white;
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.btn-secondary {
  background-color: #8e44ad;
  color: white;
  padding: 0.25rem 1.1rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  margin-right: 0.5rem;
}

.btn-edit {
  background-color: #3498db;
  color: white;
  padding: 0.25rem 0.5rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  margin-right: 0.5rem;
}

.btn-delete {
  background-color: #e74c3c;
  color: white;
  padding: 0.25rem 0.5rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.modal {
  background: white;
  padding: 2rem;
  border-radius: 8px;
  width: 100%;
  max-width: 600px;
  max-height: 90vh;
  overflow-y: auto;
  color: #2c3e50;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
}

.form-group input, .form-group textarea {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid #2c3e50;
  border-radius: 4px;
  background-color: #34495e;
  color: white;
  color-scheme: dark;
}

.form-group input:focus, .form-group textarea:focus {
  outline: none;
  border-color: #42b983;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 2rem;
}

.btn-cancel {
  background: #95a5a6;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
}

.btn-save {
  background: #42b983;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
}

.hint-text {
  margin-top: 1rem;
  font-size: 0.9rem;
  color: #7f8c8d;
}

/* Teams Section Styles */
.teams-section {
  margin-top: 2rem;
  border-top: 1px solid #eee;
  padding-top: 1rem;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.btn-add-team {
  background-color: #2ecc71;
  color: white;
  border: none;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  cursor: pointer;
}

.team-row {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
  align-items: center;
}

.team-input {
  flex: 1;
}

.btn-members {
  background-color: #9b59b6;
  color: white;
  border: none;
  padding: 0.5rem;
  border-radius: 4px;
  cursor: pointer;
  font-size: 0.9rem;
}

.btn-delete-team {
  background-color: #e74c3c;
  color: white;
  border: none;
  padding: 0.5rem;
  border-radius: 4px;
  cursor: pointer;
}

.team-badge {
  display: inline-block;
  background-color: #34495e;
  color: white;
  padding: 0.2rem 0.5rem;
  border-radius: 12px;
  font-size: 0.8rem;
  margin-right: 0.25rem;
  margin-bottom: 0.25rem;
}

/* Member Modal Styles */
.member-modal {
  max-width: 400px;
}

.member-list {
  max-height: 300px;
  overflow-y: auto;
  margin: 1rem 0;
  border: 1px solid #eee;
  padding: 0.5rem;
}

.member-item {
  padding: 0.5rem;
  border-bottom: 1px solid #f5f5f5;
}

.member-item:last-child {
  border-bottom: none;
}

.member-item label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
  margin: 0;
}

.member-item input[type="checkbox"] {
  width: auto;
  margin: 0;
}

/* Edit Event Panel */
.edit-event-panel {
  padding: 2rem;
  color: #2c3e50;
}

.edit-event-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.edit-event-subtitle {
  margin-top: 0.25rem;
  color: #7f8c8d;
}

.edit-event-actions {
  display: flex;
  gap: 0.75rem;
}

.edit-event-body {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 2fr);
  gap: 1.5rem;
}

.event-info-card {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
}

.teams-grid {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
}

.teams-grid-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.teams-grid-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 1rem;
}

.team-card {
  border: 1px solid #ecf0f1;
  border-radius: 8px;
  padding: 0.75rem;
  background: #fdfdfd;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.team-card-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.team-name-input {
  flex: 1;
  padding: 0.35rem 0.5rem;
  border-radius: 4px;
  border: 1px solid #2c3e50;
}

.team-card-summary {
  display: flex;
  justify-content: space-between;
  gap: 0.75rem;
}

.summary-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  font-size: 0.85rem;
}

.summary-label {
  color: #7f8c8d;
}

.summary-value {
  font-weight: 600;
}

.budget-input {
  width: 100%;
  padding: 0.35rem 0.5rem;
  border-radius: 4px;
  border: 1px solid #2c3e50;
}

.team-card-details {
  margin-top: 0.5rem;
}

.team-card-details h4 {
  margin-bottom: 0.5rem;
}
</style>
