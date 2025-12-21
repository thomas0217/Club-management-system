<template>
  <div class="flex h-screen overflow-hidden">
    <Sidebar />
    <main class="flex-1 ml-64 flex flex-col h-full overflow-hidden">
      <router-view></router-view>
    </main>
  </div>
</template>

<script setup lang="ts">
import Sidebar from '../components/Sidebar.vue';
</script>

<style scoped>
/* Layout handled by Tailwind classes */
</style>
