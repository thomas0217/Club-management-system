<template>
  <div class="user-management">
    <div class="header">
      <h1>User Management</h1>
      <button @click="openModal()" class="btn-primary">Add User</button>
    </div>

    <div class="table-container">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Name</th>
            <th>Account</th>
            <th>School</th>
            <th>Role</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id">
            <td>{{ u.id }}</td>
            <td>{{ u.name }}</td>
            <td>{{ u.account }}</td>
            <td>{{ u.school }}</td>
            <td>{{ u.role?.name }}</td>
            <td>
              <button @click="openModal(u)" class="btn-edit">Edit</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="modal-overlay">
      <div class="modal">
        <h2>{{ isEditing ? 'Edit User' : 'Add User' }}</h2>
        <form @submit.prevent="saveUser">
          <div class="form-group">
            <label>Name</label>
            <input v-model="form.name" required />
          </div>
          <div class="form-group">
            <label>Account</label>
            <input v-model="form.account" required />
          </div>
          <div class="form-group">
            <label>Password</label>
            <input v-model="form.password" type="password" :placeholder="isEditing ? 'Leave blank to keep unchanged' : ''" :required="!isEditing" />
          </div>
          <div class="form-group">
            <label>School</label>
            <input v-model="form.school" />
          </div>
          <div class="form-group">
            <label>Leader Title</label>
            <input v-model="form.leader_title" />
          </div>
          <div class="form-group">
            <label>Bank Account</label>
            <input v-model="form.bank_account" />
          </div>
          <div class="form-group">
            <label>Role</label>
            <select v-model="form.role_id" required>
              <option v-for="role in roles" :key="role.id" :value="role.id">
                {{ role.name }}
              </option>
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
import type { User, Role } from '../types';

const users = ref<User[]>([]);
const roles = ref<Role[]>([]);
const showModal = ref(false);
const editingId = ref<number | null>(null);

const form = ref({
  name: '',
  account: '',
  password: '',
  school: '',
  leader_title: '',
  bank_account: '',
  role_id: 0,
});

const isEditing = computed(() => !!editingId.value);

onMounted(async () => {
  await fetchUsers();
  await fetchRoles();
});

async function fetchUsers() {
  try {
    const res = await api.get('/users');
    users.value = res.data;
  } catch (err) {
    console.error('Failed to fetch users', err);
  }
}

async function fetchRoles() {
  try {
    const res = await api.get('/roles');
    roles.value = res.data;
  } catch (err) {
    console.error('Failed to fetch roles', err);
  }
}

function openModal(user?: User) {
  if (user) {
    editingId.value = user.id;
    form.value = {
      name: user.name,
      account: user.account,
      password: '', // Don't fill password
      school: user.school,
      leader_title: user.leader_title,
      bank_account: user.bank_account,
      role_id: user.role_id,
    };
  } else {
    editingId.value = null;
    form.value = {
      name: '',
      account: '',
      password: '',
      school: '',
      leader_title: '',
      bank_account: '',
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
    // If editing and password is empty, remove it so it doesn't get updated to empty string
    if (isEditing.value && !payload.password) {
      delete (payload as any).password;
    }

    // Ensure role_id is number
    payload.role_id = Number(payload.role_id);

    if (isEditing.value) {
      await api.put(`/users/${editingId.value}`, payload);
    } else {
      await api.post('/users', payload);
    }
    await fetchUsers();
    closeModal();
  } catch (err) {
    console.error('Failed to save user', err);
    alert('Failed to save user');
  }
}
</script>

<style scoped>
.user-management {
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

.btn-edit {
  background-color: #3498db;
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
  margin-left: 1.0rem;
  margin-bottom: 0.5rem;
  text-align: left;
    font-weight: 500;
    font-size: large;
    color: rgb(46, 46, 46);
}

.form-group input, .form-group select {
    width: 90%;
    padding: 0.55rem;
    border: 1px solid #2c3e50;
    border-radius: 4px;
    text-align: left;
    display: block;
    margin: 0 auto 0 auto;
    font-size: 0.95rem;
    background-color: #34495e;
    color: white;
    color-scheme: dark;
}

.form-group input:focus, .form-group select:focus {
  outline: none;
  border-color: #42b983;
}

.form-group select {
    width: 95%;
    font-size: 0.95rem;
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
