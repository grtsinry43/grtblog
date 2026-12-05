import {
  EXTENSION_ID_REGEX,
  type ExtensionIsolation,
  type ExtensionResolvedRef,
} from '@shared/extensions'
import { computed, ref } from 'vue'

export interface DevExtensionOverride {
  extId: string
  entryUrl: string
  styleUrl: string
  isolation: ExtensionIsolation
  enabled: boolean
  updatedAt: string
}

const STORAGE_KEY = 'grtblog:extension-dev-overrides:v1'

export function isValidLocalDevUrl(raw: string): boolean {
  const value = raw.trim()
  if (!value || /\s|\\|\0/.test(value)) return false
  try {
    const parsed = new URL(value)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
      return false
    }
    if (parsed.username || parsed.password) {
      return false
    }
    const host = parsed.hostname.toLowerCase()
    return host === 'localhost' || host === '127.0.0.1' || host === '[::1]'
  } catch {
    return false
  }
}

export function deriveDevAssetBase(entryUrl: string): string {
  const trimmed = entryUrl.trim()
  const lastSlash = trimmed.lastIndexOf('/')
  return lastSlash > 0 ? trimmed.slice(0, lastSlash) : trimmed
}

function readStoredOverrides(): DevExtensionOverride[] {
  if (typeof window === 'undefined' || typeof window.localStorage?.getItem !== 'function') {
    return []
  }
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY)
    if (!raw) return []
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed
      .filter((item): item is DevExtensionOverride => {
        if (!item || typeof item !== 'object') return false
        const record = item as Partial<DevExtensionOverride>
        return (
          typeof record.extId === 'string' &&
          EXTENSION_ID_REGEX.test(record.extId) &&
          typeof record.entryUrl === 'string' &&
          isValidLocalDevUrl(record.entryUrl)
        )
      })
      .map((item) => ({
        extId: item.extId.trim(),
        entryUrl: item.entryUrl.trim(),
        styleUrl: typeof item.styleUrl === 'string' ? item.styleUrl.trim() : '',
        isolation: item.isolation === 'light' ? 'light' : 'shadow',
        enabled: item.enabled !== false,
        updatedAt: typeof item.updatedAt === 'string' ? item.updatedAt : new Date().toISOString(),
      }))
  } catch {
    return []
  }
}

function writeStoredOverrides(list: DevExtensionOverride[]) {
  if (typeof window === 'undefined' || typeof window.localStorage?.setItem !== 'function') {
    return
  }
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(list))
  } catch {
    // Ignore storage quota / privacy mode errors in dev helper
  }
}

const overridesState = ref<DevExtensionOverride[]>(readStoredOverrides())
const devReloadNonceState = ref(0)

export function useExtensionDevOverrides() {
  const activeOverrides = computed(() =>
    overridesState.value.filter(
      (item) =>
        item.enabled && EXTENSION_ID_REGEX.test(item.extId) && isValidLocalDevUrl(item.entryUrl),
    ),
  )

  function upsertOverride(input: {
    extId: string
    entryUrl: string
    styleUrl?: string
    isolation?: ExtensionIsolation
    enabled?: boolean
  }) {
    const extId = input.extId.trim()
    const entryUrl = input.entryUrl.trim()
    const styleUrl = (input.styleUrl ?? '').trim()
    if (!EXTENSION_ID_REGEX.test(extId)) {
      throw new Error('扩展 ID 须为 namespace/name 格式（小写字母、数字、连字符）')
    }
    if (!isValidLocalDevUrl(entryUrl)) {
      throw new Error('入口 URL 仅支持 http(s)://localhost 或 127.0.0.1 地址')
    }
    if (styleUrl && !isValidLocalDevUrl(styleUrl)) {
      throw new Error('样式 URL 仅支持 http(s)://localhost 或 127.0.0.1 地址')
    }

    const nextItem: DevExtensionOverride = {
      extId,
      entryUrl,
      styleUrl,
      isolation: input.isolation === 'light' ? 'light' : 'shadow',
      enabled: input.enabled ?? true,
      updatedAt: new Date().toISOString(),
    }

    const existingIdx = overridesState.value.findIndex((item) => item.extId === extId)
    const nextList = [...overridesState.value]
    if (existingIdx >= 0) {
      nextList[existingIdx] = nextItem
    } else {
      nextList.unshift(nextItem)
    }
    overridesState.value = nextList
    writeStoredOverrides(nextList)
    devReloadNonceState.value += 1
    return nextItem
  }

  function toggleOverride(extId: string, enabled: boolean) {
    const nextList = overridesState.value.map((item) =>
      item.extId === extId ? { ...item, enabled, updatedAt: new Date().toISOString() } : item,
    )
    overridesState.value = nextList
    writeStoredOverrides(nextList)
    devReloadNonceState.value += 1
  }

  function removeOverride(extId: string) {
    const nextList = overridesState.value.filter((item) => item.extId !== extId)
    overridesState.value = nextList
    writeStoredOverrides(nextList)
    devReloadNonceState.value += 1
  }

  function bumpDevReloadNonce() {
    devReloadNonceState.value += 1
    return devReloadNonceState.value
  }

  function getActiveDevOverrideRefs(): ExtensionResolvedRef[] {
    return activeOverrides.value.map((item) => ({
      id: item.extId,
      version: '0.0.0-dev',
      kind: 'block',
      isolation: item.isolation,
      entry: item.entryUrl,
      style: item.styleUrl || undefined,
      assetBase: deriveDevAssetBase(item.entryUrl),
      digest: 'dev',
    }))
  }

  return {
    overrides: overridesState,
    activeOverrides,
    devReloadNonce: devReloadNonceState,
    upsertOverride,
    toggleOverride,
    removeOverride,
    bumpDevReloadNonce,
    getActiveDevOverrideRefs,
  }
}

export function resetExtensionDevOverridesForTest() {
  overridesState.value = []
  devReloadNonceState.value = 0
  if (typeof window !== 'undefined' && typeof window.localStorage?.removeItem === 'function') {
    window.localStorage.removeItem(STORAGE_KEY)
  }
}
