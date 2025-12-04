<template>
  <div class="event-management">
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
            <th v-if="canEdit">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="event in events" :key="event.id">
            <td>{{ event.id }}</td>
            <td>{{ event.name }}</td>
            <td>{{ event.description }}</td>
            <td>{{ formatDate(event.event_time) }}</td>
            <td v-if="canEdit">
              <button @click="openModal(event)" class="btn-edit">Edit</button>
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
import type { Event } from '../types';
import { useAuthStore } from '../stores/auth';

const events = ref<Event[]>([]);
const showModal = ref(false);
const editingId = ref<number | null>(null);
const authStore = useAuthStore();

const form = ref({
  name: '',
  description: '',
  event_time: '',
});

const isEditing = computed(() => !!editingId.value);
const canEdit = computed(() => {
  const role = authStore.user?.role?.name;
  return role === 'Admin' || role === 'Superuser';
});

onMounted(async () => {
  await fetchEvents();
});

async function fetchEvents() {
  try {
    const res = await api.get('/events');
    events.value = res.data;
  } catch (err) {
    console.error('Failed to fetch events', err);
  }
}

function formatDate(dateString: string) {
  if (!dateString) return '';
  return new Date(dateString).toLocaleString();
}

function openModal(event?: Event) {
  if (event) {
    editingId.value = event.id;
    // Format date for datetime-local input (YYYY-MM-DDThh:mm)
    const date = new Date(event.event_time);
    // Adjust for timezone offset to show local time correctly in input
    const offset = date.getTimezoneOffset() * 60000;
    const localISOTime = (new Date(date.getTime() - offset)).toISOString().slice(0, 16);
    
    form.value = {
      name: event.name,
      description: event.description,
      event_time: localISOTime,
    };
  } else {
    editingId.value = null;
    form.value = {
      name: '',
      description: '',
      event_time: '',
    };
  }
  showModal.value = true;
}

function closeModal() {
  showModal.value = false;
  editingId.value = null;
}

async function saveEvent() {
  try {
    const payload = {
      ...form.value,
      event_time: new Date(form.value.event_time).toISOString(),
    };

    if (isEditing.value) {
      await api.put(`/events/${editingId.value}`, payload);
    } else {
      await api.post('/events', payload);
    }
    await fetchEvents();
    closeModal();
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
  color: #2c3e50;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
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
</style>
