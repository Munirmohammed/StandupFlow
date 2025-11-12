<template>
  <div class="p-6 min-h-screen bg-gray-100 dark:bg-gray-900 text-gray-900 dark:text-gray-100">
    <header class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold">StandupFlow Dashboard</h1>
      <div class="space-x-2">
        <NuxtLink to="/integrations" class="px-3 py-2 rounded bg-blue-600 text-white">Integrations</NuxtLink>
        <NuxtLink to="/draft" class="px-3 py-2 rounded bg-emerald-600 text-white">Draft Editor</NuxtLink>
      </div>
    </header>
    <section class="grid gap-4">
      <div class="p-4 rounded bg-white/80 dark:bg-gray-800">
        <h2 class="font-semibold mb-2">Health</h2>
        <div v-if="health" class="text-sm">API: {{ healthStatus }}</div>
        <div v-else class="text-sm">Loading...</div>
      </div>
      <div class="p-4 rounded bg-white/80 dark:bg-gray-800">
        <h2 class="font-semibold mb-2">Drafts</h2>
        <div class="space-y-2">
          <div v-for="d in (draftsList as { id: number; content: string }[])" :key="d.id" class="p-3 rounded border border-gray-300 dark:border-gray-700">
            <div class="text-xs text-gray-500">#{{ d.id }}</div>
            <pre class="whitespace-pre-wrap text-sm">{{ d.content }}</pre>
          </div>
        </div>
      </div>
    </section>
  </div>
  
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useApi } from '../composables/useApi'
const api = useApi()
const health = ref<{ status: string } | null>(null)
const healthStatus = computed(() => health.value?.status ?? '')
const draftsList = ref<{ id: number; content: string }[]>([])
onMounted(async () => {
  health.value = await api.get<{ status: string }>('/api/health')
  draftsList.value = await api.get<{ id: number; content: string }[]>('/api/drafts')
})
</script>