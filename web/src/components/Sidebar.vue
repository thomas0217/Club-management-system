<template>
  <aside class="sidebar">
    <div class="sidebar-header">
      <h3>MCSYS</h3>
    </div>
    
    <nav class="sidebar-nav">
      <router-link to="/" class="nav-item" active-class="active">
        <span class="icon">🏠</span>
        Dashboard
      </router-link>
      
      <router-link 
        v-if="authStore.isAdmin" 
        to="/users" 
        class="nav-item" 
        active-class="active"
      >
        <span class="icon">👥</span>
        User Management
      </router-link>

      <router-link to="/events" class="nav-item" active-class="active">
        <span class="icon">📅</span>
        Event Management
      </router-link>

      <router-link to="/reimbursements" class="nav-item" active-class="active">
        <span class="icon">💰</span>
        Reimbursements
      </router-link>

      <!-- Future modules can be added here -->
    </nav>

    <div class="sidebar-footer">
      <div class="user-info">
        <div class="user-name">{{ authStore.user?.name }}</div>
        <div class="user-role">{{ authStore.user?.role?.name }}</div>
      </div>
      <button @click="handleLogout" class="btn-logout">
        Logout
      </button>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { useAuthStore } from '../stores/auth';
import { useRouter } from 'vue-router';

const authStore = useAuthStore();
const router = useRouter();

const handleLogout = () => {
  authStore.logout();
  router.push('/login');
};
</script>

<style scoped>
.sidebar {
  width: 250px;
  height: 100vh;
  background-color: #2c3e50;
  color: white;
  display: flex;
  flex-direction: column;
  position: fixed;
  left: 0;
  top: 0;
}

.sidebar-header {
  padding: 1.5rem;
  border-bottom: 1px solid #34495e;
}

.sidebar-header h3 {
  margin: 0;
  color: #42b983;
}

.sidebar-nav {
  flex: 1;
  padding: 1rem 0;
  overflow-y: auto;
}

.nav-item {
  display: flex;
  align-items: center;
  padding: 0.75rem 1.5rem;
  color: #ecf0f1;
  text-decoration: none;
  transition: background-color 0.2s;
  gap: 0.75rem;
}

.nav-item:hover {
  background-color: #34495e;
}

.nav-item.active {
  background-color: #42b983;
  color: white;
}

.sidebar-footer {
  padding: 1.5rem;
  border-top: 1px solid #34495e;
  background-color: #2c3e50;
}

.user-info {
  margin-bottom: 1rem;
}

.user-name {
  font-weight: bold;
}

.user-role {
  font-size: 0.85rem;
  color: #bdc3c7;
}

.btn-logout {
  width: 100%;
  padding: 0.5rem;
  background-color: #c0392b;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.btn-logout:hover {
  background-color: #e74c3c;
}
</style>
