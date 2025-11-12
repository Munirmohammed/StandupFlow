<template>
  <div class="p-6 min-h-screen bg-gray-100 dark:bg-gray-900 text-gray-900 dark:text-gray-100">
    <h1 class="text-2xl font-bold mb-4">Draft Editor</h1>
    <DraftEditor v-model:content="content" />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
const content = ref('Yesterday:\n\nToday:\n\nBlocked:\n')
</script>