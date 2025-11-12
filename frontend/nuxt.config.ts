import { defineNuxtConfig } from 'nuxt/config'

export default defineNuxtConfig({
  devtools: true,
  runtimeConfig: {
    public: {
      apiBase: process.env.API_BASE || 'http://localhost:8080'
    }
  },
  app: {
    head: {
      title: 'StandupFlow',
      meta: [{ name: 'viewport', content: 'width=device-width, initial-scale=1' }]
    }
  }
})