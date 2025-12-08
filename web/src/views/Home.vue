<template>
  <div class="home">
    <h1>Welcome to MCSYS</h1>
    <div class="welcome-card">
      <p class="info">Hello, <strong>{{ authStore.user?.name }}</strong>!</p>
      <p class="info">Role: <span class="role-badge">{{ authStore.user?.role?.name }}</span></p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '../stores/auth';

const authStore = useAuthStore();
</script>

<style scoped>
.home {
  max-width: 800px;
  margin: 0 auto;
}

h1 {
  color: #2c3e50;
  margin-bottom: 2rem;
}

.welcome-card {
  background: white;
  padding: 2rem;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.info {
  color: black;
}

.role-badge {
  background-color: #3498db;
  color: white;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.9rem;
}
</style>
