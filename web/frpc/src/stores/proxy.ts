import { defineStore, storeToRefs } from 'pinia'
import { computed, reactive, ref } from 'vue'
import { useRequestError } from '../i18n-pages'
import type { ProxyStatus, ProxyDefinition } from '../types'
import {
  getStatus,
  listStoreProxies,
  getStoreProxy,
  createStoreProxy,
  updateStoreProxy,
  deleteStoreProxy,
} from '../api/frpc'
import { useStoreAvailabilityStore } from './store-availability'

export const useProxyStore = defineStore('proxy', () => {
  const storeAvailability = useStoreAvailabilityStore()
  const { storeEnabled, storeChecked } = storeToRefs(storeAvailability)

  const proxies = ref<ProxyStatus[]>([])
  const storeProxies = ref<ProxyDefinition[]>([])
  // Keep each tab's filters in memory across list/detail navigation.
  const runtimeFilters = reactive({ search: '', type: '', status: '', source: '' })
  const storeFilters = reactive({ search: '', type: '', status: '' })
  const loading = ref(false)
  const storeLoading = ref(false)
  const error = useRequestError('Failed to fetch status')
  const storeError = useRequestError('Failed to fetch store proxies')

  const fetchStatus = async () => {
    loading.value = true
    error.value = null
    try {
      const json = await getStatus()
      const list: ProxyStatus[] = []
      for (const key in json) {
        for (const ps of json[key]) {
          list.push(ps)
        }
      }
      proxies.value = list
    } catch (err: any) {
      error.value = err?.message || ''
      throw err
    } finally {
      loading.value = false
    }
  }

  const fetchStoreProxies = async () => {
    storeLoading.value = true
    storeError.value = null
    try {
      const res = await storeAvailability.runStoreRequest(
        () => listStoreProxies(),
        () => {
          storeProxies.value = []
        },
      )
      if (res) {
        storeProxies.value = res.proxies || []
      }
    } catch (err: any) {
      storeError.value = err?.message || ''
      throw err
    } finally {
      storeLoading.value = false
    }
  }

  const checkStoreEnabled = async () => {
    return storeAvailability.ensureStoreEnabled(fetchStoreProxies)
  }

  const refreshAfterMutation = async (includeStatus = false) => {
    if (includeStatus) {
      try {
        await fetchStatus()
      } catch {
        // Preserve error.value without failing a committed store mutation
      }
    }
    try {
      await fetchStoreProxies()
    } catch {
      // Preserve storeError.value without failing a committed store mutation
    }
  }

  // Keep the verified assignment while asynchronous registration is pending.
  // Runtime status takes precedence. Never cache credentials or persist a guessed port.
  const assignments = new Map<string, string>()
  const remember = (data: ProxyDefinition, address?: string) => {
    const id = data[data.type]?.tunnelID
    if (id && address) assignments.set(id, address)
  }
  const createProxy = async (data: ProxyDefinition, address?: string) => {
    await createStoreProxy(data)
    remember(data, address)
    await refreshAfterMutation(true)
  }

  const updateProxy = async (name: string, data: ProxyDefinition, address?: string) => {
    await updateStoreProxy(name, data)
    remember(data, address)
    await refreshAfterMutation(true)
  }

  const deleteProxy = async (name: string) => {
    await deleteStoreProxy(name)
    await refreshAfterMutation()
  }

  const toggleProxy = async (name: string, enabled: boolean) => {
    const def = await getStoreProxy(name)
    const block = (def as any)[def.type]
    if (block) {
      block.enabled = enabled
    }
    await updateStoreProxy(name, def)
    await refreshAfterMutation(true)
  }

  const storeStatusByName = computed(() => new Map(
    proxies.value.filter(p => p.source === 'store').map(p => [p.name, p]),
  ))

  const storeProxyWithStatus = (def: ProxyDefinition): ProxyStatus => {
    const block = def[def.type]
    const enabled = block?.enabled !== false

    const localIP = block?.localIP || '127.0.0.1'
    const localPort = block?.localPort
    const local_addr = localPort != null ? `${localIP}:${localPort}` : ''
    const remotePort = block?.remotePort
    const remote_addr = remotePort > 0 ? `:${remotePort}` : ''
    const plugin = block?.plugin?.type || ''

    const runtimeStatus = enabled ? storeStatusByName.value.get(def.name) : undefined

    return {
      name: def.name,
      type: def.type,
      status: !enabled ? 'disabled' : runtimeStatus?.status || 'waiting',
      err: runtimeStatus ? runtimeStatus.err : '',
      local_addr: runtimeStatus?.local_addr || local_addr,
      remote_addr: runtimeStatus?.remote_addr || assignments.get(block?.tunnelID) || remote_addr,
      plugin: runtimeStatus?.plugin || plugin,
      source: 'store',
    }
  }

  return {
    proxies,
    storeProxies,
    runtimeFilters,
    storeFilters,
    storeEnabled,
    storeChecked,
    loading,
    storeLoading,
    error,
    storeError,
    fetchStatus,
    fetchStoreProxies,
    checkStoreEnabled,
    createProxy,
    updateProxy,
    deleteProxy,
    toggleProxy,
    storeProxyWithStatus,
  }
})
