<template>
  <div class="space-y-3">
    <div class="flex space-x-2">
      <button class="px-3 py-2 rounded bg-emerald-600 text-white" @click="generate">Generate from activity</button>
      <button class="px-3 py-2 rounded bg-gray-900 text-white" @click="copy">Copy to clipboard</button>
      <button class="px-3 py-2 rounded bg-blue-600 text-white" @click="postSlack">Post to Slack</button>
    </div>
    <textarea v-model="text" rows="14" class="w-full px-3 py-2 rounded border"></textarea>
    <div>
      <button class="px-3 py-2 rounded bg-indigo-600 text-white" @click="save">Save Draft</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useApi } from '../composables/useApi'
const api = useApi()
const props = defineProps<{ content: string }>()
const emit = defineEmits<{ (e: 'update:content', v: string): void }>()
const text: any = ref('')
watch(() => props.content, (val) => { text.value = val ?? '' }, { immediate: true })
watch(text, (val) => emit('update:content', val))
const generate = async () => {
  const d = await api.post('/api/drafts/generate') as any
  text.value = d.content
}
const save = async () => {
  const id = (await api.get('/api/drafts') as any[])[0]?.id
  if (id) await api.put(`/api/drafts/${id}`, { Content: text.value })
}
const copy = async () => {
  await navigator.clipboard.writeText(text.value || '')
}
const postSlack = async () => {
  await api.post('/api/output/slack', { Content: text.value || '' })
}
</script>