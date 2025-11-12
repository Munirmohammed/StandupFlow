<template>
  <div class="p-6 min-h-screen bg-gray-100 dark:bg-gray-900 text-gray-900 dark:text-gray-100">
    <h1 class="text-2xl font-bold mb-4">Team Summary (opt-in)</h1>
    <div class="grid grid-cols-2 gap-3">
      <div v-for="r in rowsList.value" :key="r.day" class="p-3 rounded bg-white/80 dark:bg-gray-800">
        <div class="font-mono text-sm">{{ r.day }}</div>
        <div class="mt-1">Drafts: {{ r.count }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useApi } from '../composables/useApi'
const api = useApi()
const rowsList = ref<{ day: string, count: number }[]>([])
onMounted(async () => {
  rowsList.value = await api.get<{ day: string, count: number }[]>('/api/team/summary')
})
</script>