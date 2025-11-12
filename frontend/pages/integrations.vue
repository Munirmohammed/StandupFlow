<template>
  <div class="p-6 min-h-screen bg-gray-100 dark:bg-gray-900 text-gray-900 dark:text-gray-100">
    <h1 class="text-2xl font-bold mb-4">Integrations</h1>
    <div class="space-y-6">
      <div class="p-4 rounded bg-white/80 dark:bg-gray-800">
        <h2 class="font-semibold mb-2">GitHub</h2>
        <button class="px-3 py-2 rounded bg-gray-900 text-white" @click="loginGitHub">Login with GitHub</button>
      </div>
      <div class="p-4 rounded bg-white/80 dark:bg-gray-800">
        <h2 class="font-semibold mb-2">Jira Cloud</h2>
        <form @submit.prevent="saveJira" class="space-y-2">
          <input v-model="jira.baseUrl" placeholder="https://your-domain.atlassian.net" class="w-full px-3 py-2 rounded border" />
          <input v-model="jira.email" placeholder="email" class="w-full px-3 py-2 rounded border" />
          <input v-model="jira.token" placeholder="api token" class="w-full px-3 py-2 rounded border" />
          <button class="px-3 py-2 rounded bg-blue-600 text-white">Save Jira</button>
        </form>
      </div>
      <div class="p-4 rounded bg-white/80 dark:bg-gray-800">
        <h2 class="font-semibold mb-2">Linear</h2>
        <form @submit.prevent="saveLinear" class="space-y-2">
          <input v-model="linear.token" placeholder="personal access token" class="w-full px-3 py-2 rounded border" />
          <button class="px-3 py-2 rounded bg-blue-600 text-white">Save Linear</button>
        </form>
      </div>
      <div class="p-4 rounded bg-white/80 dark:bg-gray-800">
        <h2 class="font-semibold mb-2">Slack</h2>
        <form @submit.prevent="saveSlack" class="space-y-2">
          <input v-model="slack.webhook" placeholder="incoming webhook URL" class="w-full px-3 py-2 rounded border" />
          <button class="px-3 py-2 rounded bg-blue-600 text-white">Save Slack</button>
        </form>
      </div>
      <div class="p-4 rounded bg-white/80 dark:bg-gray-800">
        <h2 class="font-semibold mb-2">Team Sharing (opt-in)</h2>
        <label class="flex items-center space-x-2">
          <input type="checkbox" v-model="shareAggregates" />
          <span>Share anonymized activity for team view</span>
        </label>
        <button class="mt-2 px-3 py-2 rounded bg-indigo-600 text-white" @click="saveShare">Save</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRuntimeConfig } from 'nuxt/app'
import { useApi } from '../composables/useApi'
const api = useApi()
const jira = reactive({ baseUrl: '', email: '', token: '' })
const linear = reactive({ token: '' })
const slack = reactive({ webhook: '' })
const shareAggregates = ref(false)
const loginGitHub = () => {
  const base = useRuntimeConfig().public.apiBase
  window.location.href = `${base}/api/auth/github/login`
}
const saveJira = async () => {
  await api.post('/api/integrations/jira', { BaseURL: jira.baseUrl, Email: jira.email, Token: jira.token })
}
const saveLinear = async () => {
  await api.post('/api/integrations/linear', { Token: linear.token })
}
const saveSlack = async () => {
  await api.post('/api/integrations/slack', { Webhook: slack.webhook })
}
const saveShare = async () => {
  await api.post('/api/user/settings', { ShareAggregates: shareAggregates.value })
}
</script>