<template>
  <div class="reimbursement-management">
    <div class="header">
      <h1>Reimbursement Management</h1>
      <div class="header-actions">
        <button @click="openModal()" class="btn-primary">Add Reimbursement</button>
        <router-link to="/reimbursements/approvals" class="btn-secondary">Pending Approvals</router-link>
      </div>
    </div>

    <div class="table-container">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Content</th>
            <th>Amount</th>
            <th>Type</th>
            <th>Status</th>
            <th>Adder</th>
            <th>Team</th>
            <th>Event</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in reimbursements" :key="r.id">
            <td>{{ r.id }}</td>
            <td>{{ r.content }}</td>
            <td>{{ r.amount }}</td>
            <td>{{ r.reim_type }}</td>
            <td>
              <span :class="['status-badge', r.status.toLowerCase()]">{{ r.status }}</span>
            </td>
            <td>{{ r.adder?.name }}</td>
            <td>{{ r.team?.name }}</td>
            <td>{{ r.event?.name }}</td>
            <td>
              <button @click="openModal(r)" class="btn-edit">Edit</button>
              <button @click="deleteReimbursement(r.id)" class="btn-delete">Delete</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="summary-section">
      <div class="summary-card">
        <h3>Amount Summary</h3>
        <div class="summary-row">
          <span>Total Paid Amount</span>
          <span>{{ totalPaidAmount.toFixed(2) }}</span>
        </div>
        <div class="summary-row">
          <span>Total Approved (Unpaid) Amount</span>
          <span>{{ totalApprovedUnpaidAmount.toFixed(2) }}</span>
        </div>
        <div class="summary-row">
          <span>Total Pending Amount</span>
          <span>{{ totalPendingAmount.toFixed(2) }}</span>
        </div>
      </div>

      <div class="summary-card">
        <h3>Count Summary</h3>
        <div class="summary-row">
          <span>Paid Count</span>
          <span>{{ paidCount }}</span>
        </div>
        <div class="summary-row">
          <span>Approved (Unpaid) Count</span>
          <span>{{ approvedUnpaidCount }}</span>
        </div>
        <div class="summary-row">
          <span>Pending Count</span>
          <span>{{ pendingCount }}</span>
        </div>
      </div>
    </div>

    <br></br>
    <br></br>
    <div class="graffiti"> 大腸桿竣到此一遊 </div>

    <!-- Modal -->
    <div v-if="showModal" class="modal-overlay">
      <div class="modal">
        <h2>{{ isEditing ? 'Edit Reimbursement' : 'Add Reimbursement' }}</h2>
        <form @submit.prevent="saveReimbursement">
          <div class="form-group">
            <label>Content</label>
            <input v-model="form.content" required />
          </div>
          <div class="form-group">
            <label>Amount</label>
            <input type="number" v-model.number="form.amount" required min="0" step="0.01" />
          </div>
          <div class="form-group">
            <label>Type</label>
            <select v-model="form.reim_type" required>
              <option value="" disabled>Select Type</option>
              <option v-for="t in typeOptions" :key="t" :value="t">
                {{ t }}
              </option>
            </select>
          </div>
          <div class="form-group">
            <label>Purpose</label>
            <textarea v-model="form.purpose" rows="2"></textarea>
          </div>
          
          <div class="form-group">
            <label>Event</label>
            <select v-model="form.event_id" @change="filterTeams">
              <option :value="0">No Event</option>
              <option v-for="event in events" :key="event.id" :value="event.id">
                {{ event.name }}
              </option>
            </select>
          </div>

          <div class="form-group">
            <label>Team</label>
            <select v-model="form.team_id">
              <option :value="0">No Team</option>
              <option v-for="team in filteredTeams" :key="team.id" :value="team.id">
                {{ team.name }}
              </option>
            </select>
          </div>

          <div class="form-group">
            <label>Status</label>
            <select v-model="form.status" required>
              <option value="Pending">Pending</option>
              <option value="Approved">Approved</option>
              <option value="Rejected">Rejected</option>
              <option value="Paid">Paid</option>
            </select>
          </div>
          
          <div class="modal-actions">
            <button type="button" @click="closeModal" class="btn-cancel">Cancel</button>
            <button type="submit" class="btn-save">Save</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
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

// Filter teams based on selected event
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
  // Reset team selection if it doesn't belong to the new event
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
      adder_id: authStore.user?.id, // Always set adder_id to current user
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
  if (!confirm('Are you sure you want to delete this reimbursement?')) return;
  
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
.reimbursement-management {
  padding: 2rem;
  color: #000000;
  font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
}

th, td {
  padding: 1rem;
  text-align: left;
  border-bottom: 1px solid #eee;
  color: #000000; 
  font-size: 0.95rem;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.header-actions {
  display: flex;
  gap: 0.75rem;
  align-items: center;
}

table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

th, td {
  padding: 1rem;
  text-align: left;
  border-bottom: 1px solid #eee;
  color: #2c3e50;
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
  background-color: #6c757d;
  color: white;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  text-decoration: none;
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
  max-width: 500px;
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

.form-group input, .form-group textarea, .form-group select {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid #2c3e50;
  border-radius: 4px;
  background-color: #34495e;
  color: white;
  color-scheme: dark;
}

.form-group input:focus, .form-group textarea:focus, .form-group select:focus {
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

.status-badge {
  padding: 0.25rem 0.5rem;
  border-radius: 12px;
  font-size: 0.85rem;
  font-weight: 500;
}

.status-badge.pending {
  background-color: #f1c40f;
  color: #fff;
}

.status-badge.approved {
  background-color: #2ecc71;
  color: #fff;
}

.status-badge.rejected {
  background-color: #e74c3c;
  color: #fff;
}

.status-badge.paid {
  background-color: #3498db;
  color: #fff;
}

.summary-section {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 1rem;
  margin-top: 2rem;
}

.summary-card {
  background: white;
  padding: 1.25rem;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}

.summary-card h3 {
  margin-bottom: 0.75rem;
}

.summary-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 0.5rem;
}

.graffiti {
  color:white;
}

</style>
