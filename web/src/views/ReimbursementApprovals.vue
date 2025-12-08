<template>
  <div class="reimbursement-approvals">
    <div class="header">
      <h1>Pending Reimbursements Approval</h1>
      <router-link to="/reimbursements" class="btn-secondary">Back to List</router-link>
    </div>

    <div
      v-if="message"
      :class="['message-bar', messageType === 'error' ? 'error' : 'success']"
    >
      {{ message }}
    </div>

    <div class="table-container">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Content</th>
            <th>Amount</th>
            <th>Type</th>
            <th>Team</th>
            <th>Event</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="r in reimbursements"
            :key="r.id"
          >
            <td>{{ r.id }}</td>
            <td>{{ r.content }}</td>
            <td>{{ r.amount }}</td>
            <td>{{ r.reim_type }}</td>
            <td>{{ r.team?.name || '-' }}</td>
            <td>{{ r.event?.name || '-' }}</td>
            <td>
              <button class="btn-approve" @click="approve(r.id)">Approve</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import api from '../api/axios';
import type { Reimbursement } from '../types';

const reimbursements = ref<Reimbursement[]>([]);
const message = ref<string | null>(null);
const messageType = ref<'success' | 'error' | null>(null);

async function fetchPending() {
  try {
    const res = await api.get('/reimbursements/pending');
    reimbursements.value = res.data;
    message.value = null;
    messageType.value = null;
  } catch (err) {
    console.error('Failed to fetch pending reimbursements', err);
    message.value = 'Failed to load pending reimbursements.';
    messageType.value = 'error';
  }
}

async function approve(id: number) {
  try {
    await api.post(`/reimbursements/${id}/approve`, { force: false });
    await fetchPending();
    message.value = 'Reimbursement approved.';
    messageType.value = 'success';
  } catch (err) {
    console.error('Failed to approve reimbursement', err);
    message.value = 'Failed to approve reimbursement.';
    messageType.value = 'error';
  }
}

onMounted(fetchPending);
</script>

<style scoped>
.reimbursement-approvals {
  padding: 2rem;
  color: #000000;
  font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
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
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

th, td {
  padding: 1rem;
  border-bottom: 1px solid #eee;
  color: #2c3e50;
  font-size: 0.95rem;
}

th {
  background-color: #f8f9fa;
  font-weight: 600;
}

.btn-secondary {
  background-color: #6c757d;
  color: white;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  text-decoration: none;
}

.btn-approve {
  background-color: #28a745;
  color: white;
  padding: 0.25rem 0.75rem;
  border-radius: 4px;
  border: none;
  cursor: pointer;
}

.message-bar {
  margin-bottom: 1rem;
  padding: 0.75rem 1rem;
  border-radius: 4px;
  font-size: 0.9rem;
}

.message-bar.success {
  background-color: #e6ffed;
  border: 1px solid #28a745;
  color: #155724;
}

.message-bar.error {
  background-color: #ffe6e6;
  border: 1px solid #e74c3c;
  color: #721c24;
}
</style>
