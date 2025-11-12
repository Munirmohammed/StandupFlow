import { useRuntimeConfig } from 'nuxt/app'

export const useApi = () => {
  const config = useRuntimeConfig()
  const base = config.public.apiBase
  const get = async <T = any>(path: string): Promise<T> => {
    return await $fetch<T>(`${base}${path}`, { credentials: 'include' })
  }
  const post = async <T = any>(path: string, body?: any): Promise<T> => {
    return await $fetch<T>(`${base}${path}`, { method: 'POST', body, credentials: 'include' })
  }
  const put = async <T = any>(path: string, body?: any): Promise<T> => {
    return await $fetch<T>(`${base}${path}`, { method: 'PUT', body, credentials: 'include' })
  }
  return { get, post, put }
}