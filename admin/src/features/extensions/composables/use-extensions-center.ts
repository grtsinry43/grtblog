import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { computed, ref, watch } from 'vue'

import { useUserStore } from '@/stores/user'

import {
  checkExtensionUpdates,
  createExtensionSource,
  deleteExtensionSource,
  getExtensionCatalog,
  getExtensionSettings,
  installExtension,
  listExtensions,
  listExtensionSources,
  rollbackExtension,
  syncExtensionSource,
  toggleExtensionEnabled,
  uninstallExtension,
  updateExtensionMode,
  updateExtensionSource,
  upgradeExtension,
} from '../api/extensions-api'

import {
  ADMIN_EXTENSIONS_QUERY_KEY,
  ADMIN_EXTENSION_CATALOG_QUERY_KEY,
  ADMIN_EXTENSION_SETTINGS_QUERY_KEY,
  ADMIN_EXTENSION_SOURCES_QUERY_KEY,
  ADMIN_EXTENSION_UPDATE_CHECK_KEY,
  invalidateExtensionsQueries,
} from './use-extensions-query'

import type {
  CreateExtensionSourcePayload,
  ExtensionCatalogItem,
  ExtensionDetailTarget,
  ExtensionMode,
  ExtensionRecord,
  ExtensionSourceRecord,
  UpdateExtensionSourcePayload,
} from '../model/types'
import type { MessageApi } from 'naive-ui'

const UPDATE_CHECK_STALE_MS = 30 * 60 * 1000

function getErrorMessage(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message) {
    if (error.message.includes('commit mismatch') || error.message.includes('expected ')) {
      return '远端扩展源已有新版本提交，请先点击「检查更新」后再操作'
    }
    return error.message
  }
  return fallback
}

export function useExtensionsCenter(message: MessageApi) {
  const queryClient = useQueryClient()
  const userStore = useUserStore()

  const settingsQuery = useQuery({
    queryKey: ADMIN_EXTENSION_SETTINGS_QUERY_KEY,
    queryFn: getExtensionSettings,
  })

  const sourcesQuery = useQuery({
    queryKey: ADMIN_EXTENSION_SOURCES_QUERY_KEY,
    queryFn: listExtensionSources,
  })

  const extensionsQuery = useQuery({
    queryKey: ADMIN_EXTENSIONS_QUERY_KEY,
    queryFn: listExtensions,
  })

  const catalogQuery = useQuery({
    queryKey: ADMIN_EXTENSION_CATALOG_QUERY_KEY,
    queryFn: getExtensionCatalog,
  })

  // 打开扩展管理/市场时按 30 分钟 TTL 自动静默检查更新，不额外占用常驻后台任务
  useQuery({
    queryKey: ADMIN_EXTENSION_UPDATE_CHECK_KEY,
    queryFn: async () => {
      const res = await checkExtensionUpdates(false)
      if (res.checkedSources > 0) {
        queryClient.setQueryData(ADMIN_EXTENSION_CATALOG_QUERY_KEY, res)
        await queryClient.invalidateQueries({ queryKey: ADMIN_EXTENSION_SOURCES_QUERY_KEY })
      }
      return res
    },
    staleTime: UPDATE_CHECK_STALE_MS,
    refetchOnWindowFocus: false,
  })

  const extensionMode = computed<ExtensionMode>(() => settingsQuery.data.value?.mode ?? 'official')
  const disclaimerAccepted = computed(() => settingsQuery.data.value?.disclaimerAccepted ?? false)
  const isCommunityAllowed = computed(
    () => extensionMode.value === 'community' || extensionMode.value === 'developer',
  )
  const isDeveloperMode = computed(() => extensionMode.value === 'developer')
  const modeSwitching = ref(false)

  watch(
    isDeveloperMode,
    (enabled) => {
      userStore.setExtensionDeveloperMode(enabled)
    },
    { immediate: true },
  )

  const sources = computed(() => catalogQuery.data.value?.sources ?? sourcesQuery.data.value ?? [])
  const extensions = computed(() => extensionsQuery.data.value ?? [])
  const catalogItems = computed(() => catalogQuery.data.value?.items ?? [])
  const updatableCount = computed(() => catalogQuery.data.value?.updatableCount ?? 0)

  const sourcesLoading = computed(
    () => sourcesQuery.isLoading.value || sourcesQuery.isFetching.value,
  )
  const extensionsLoading = computed(
    () => extensionsQuery.isLoading.value || extensionsQuery.isFetching.value,
  )
  const catalogLoading = computed(() => catalogQuery.isLoading.value)

  const sourceNameById = computed(() => {
    const map = new Map<number, string>()
    for (const src of sources.value) {
      map.set(src.id, src.name)
    }
    return map
  })

  const updatableByExtId = computed(() => {
    const map = new Map<string, ExtensionCatalogItem>()
    for (const item of catalogItems.value) {
      if (item.valid && item.hasUpdate && !item.conflictWithOtherSource) {
        map.set(item.extId, item)
      }
    }
    return map
  })

  // 扩展源管理抽屉 & 表单抽屉
  const sourcesDrawerVisible = ref(false)
  const sourceFormVisible = ref(false)
  const editingSource = ref<ExtensionSourceRecord | null>(null)
  const sourceSaving = ref(false)
  const syncingSourceId = ref<number | null>(null)
  const deletingSourceId = ref<number | null>(null)

  function openSourcesDrawer() {
    sourcesDrawerVisible.value = true
  }

  function openCreateSource() {
    editingSource.value = null
    sourceFormVisible.value = true
  }

  function openEditSource(source: ExtensionSourceRecord) {
    editingSource.value = source
    sourceFormVisible.value = true
  }

  async function submitSource(
    payload: CreateExtensionSourcePayload | UpdateExtensionSourcePayload,
  ) {
    sourceSaving.value = true
    try {
      if (editingSource.value) {
        await updateExtensionSource(editingSource.value.id, payload as UpdateExtensionSourcePayload)
        message.success('扩展源已更新')
      } else {
        const created = await createExtensionSource(payload as CreateExtensionSourcePayload)
        message.success('扩展源已添加，正在拉取扩展目录...')
        sourceFormVisible.value = false
        try {
          await syncExtensionSource(created.id)
        } catch (syncErr) {
          message.warning(getErrorMessage(syncErr, '目录拉取失败，可在「管理扩展源」中重试'))
        }
        await invalidateExtensionsQueries(queryClient)
        return
      }
      sourceFormVisible.value = false
      await invalidateExtensionsQueries(queryClient)
    } catch (error) {
      message.error(getErrorMessage(error, '保存扩展源失败'))
    } finally {
      sourceSaving.value = false
    }
  }

  async function syncSingleSource(source: ExtensionSourceRecord) {
    syncingSourceId.value = source.id
    try {
      await syncExtensionSource(source.id)
      await invalidateExtensionsQueries(queryClient)
      message.success(`已刷新「${source.name}」的扩展目录`)
    } catch (error) {
      await queryClient.invalidateQueries({ queryKey: ADMIN_EXTENSION_SOURCES_QUERY_KEY })
      message.error(getErrorMessage(error, '拉取扩展目录失败'))
    } finally {
      syncingSourceId.value = null
    }
  }

  async function removeSource(source: ExtensionSourceRecord) {
    deletingSourceId.value = source.id
    try {
      await deleteExtensionSource(source.id)
      message.success(`已删除扩展源「${source.name}」`)
      await invalidateExtensionsQueries(queryClient)
    } catch (error) {
      message.error(getErrorMessage(error, '删除扩展源失败'))
    } finally {
      deletingSourceId.value = null
    }
  }

  // 检查全部更新
  const checkingUpdates = ref(false)

  async function handleCheckUpdates() {
    if (sources.value.length === 0) {
      openCreateSource()
      return
    }
    checkingUpdates.value = true
    try {
      const res = await checkExtensionUpdates(true)
      queryClient.setQueryData(ADMIN_EXTENSION_CATALOG_QUERY_KEY, res)
      queryClient.setQueryData(ADMIN_EXTENSION_UPDATE_CHECK_KEY, res)
      await queryClient.invalidateQueries({ queryKey: ADMIN_EXTENSION_SOURCES_QUERY_KEY })
      if (res.updatableCount > 0) {
        message.success(`发现 ${res.updatableCount} 个扩展可更新`)
      } else {
        message.success('所有扩展均已是最新版本')
      }
    } catch (error) {
      message.error(getErrorMessage(error, '检查更新失败'))
    } finally {
      checkingUpdates.value = false
    }
  }

  // 详情抽屉（统一支持已安装 & 市场扩展）
  const detailDrawerVisible = ref(false)
  const detailTarget = ref<ExtensionDetailTarget | null>(null)

  function openInstalledDetail(extension: ExtensionRecord) {
    detailTarget.value = {
      mode: 'installed',
      extension,
      sourceName: sourceNameById.value.get(extension.sourceId),
      updateItem: updatableByExtId.value.get(extension.extId) ?? null,
    }
    detailDrawerVisible.value = true
  }

  function openCatalogDetail(item: ExtensionCatalogItem) {
    detailTarget.value = {
      mode: 'catalog',
      item,
    }
    detailDrawerVisible.value = true
  }

  // 安装 / 更新 / 启停 / 回滚 / 卸载
  const catalogActionExtId = ref<string | null>(null)
  const togglingId = ref<number | null>(null)
  const rollingBackId = ref<number | null>(null)
  const uninstallingId = ref<number | null>(null)

  async function installFromCatalog(item: ExtensionCatalogItem) {
    catalogActionExtId.value = item.extId
    try {
      const record = await installExtension({
        sourceId: item.sourceId,
        name: item.name,
        commitSha: item.commitSha,
      })
      if (detailTarget.value?.mode === 'catalog' && detailTarget.value.item.extId === item.extId) {
        detailTarget.value = {
          mode: 'installed',
          extension: record,
          sourceName: item.sourceName,
          updateItem: null,
        }
      }
      message.success(`已安装「${record.manifest?.displayName || record.name}」`)
      await invalidateExtensionsQueries(queryClient)
    } catch (error) {
      message.error(getErrorMessage(error, '安装扩展失败'))
    } finally {
      catalogActionExtId.value = null
    }
  }

  async function upgradeFromCatalog(item: ExtensionCatalogItem) {
    if (!item.installedId) return
    catalogActionExtId.value = item.extId
    try {
      const updated = await upgradeExtension(item.installedId, {
        commitSha: item.commitSha,
      })
      if (detailTarget.value) {
        if (
          (detailTarget.value.mode === 'installed' &&
            detailTarget.value.extension.extId === item.extId) ||
          (detailTarget.value.mode === 'catalog' && detailTarget.value.item.extId === item.extId)
        ) {
          detailTarget.value = {
            mode: 'installed',
            extension: updated,
            sourceName: item.sourceName,
            updateItem: null,
          }
        }
      }
      message.success(
        `已更新「${updated.manifest?.displayName || updated.name}」至 v${updated.version}`,
      )
      await invalidateExtensionsQueries(queryClient)
    } catch (error) {
      message.error(getErrorMessage(error, '更新扩展失败'))
    } finally {
      catalogActionExtId.value = null
    }
  }

  async function handleToggleEnabled(extension: ExtensionRecord, enabled: boolean) {
    togglingId.value = extension.id
    try {
      const updated = await toggleExtensionEnabled(extension.id, enabled)
      if (
        detailTarget.value?.mode === 'installed' &&
        detailTarget.value.extension.id === extension.id
      ) {
        detailTarget.value = {
          ...detailTarget.value,
          extension: updated,
        }
      }
      message.success(enabled ? '扩展已启用' : '扩展已停用')
      await queryClient.invalidateQueries({ queryKey: ADMIN_EXTENSIONS_QUERY_KEY })
    } catch (error) {
      message.error(getErrorMessage(error, '切换状态失败'))
    } finally {
      togglingId.value = null
    }
  }

  async function handleRollback(extension: ExtensionRecord) {
    rollingBackId.value = extension.id
    try {
      const updated = await rollbackExtension(extension.id)
      if (
        detailTarget.value?.mode === 'installed' &&
        detailTarget.value.extension.id === extension.id
      ) {
        detailTarget.value = {
          ...detailTarget.value,
          extension: updated,
          updateItem: updatableByExtId.value.get(updated.extId) ?? null,
        }
      }
      message.success(`已回滚至 v${updated.version}`)
      await invalidateExtensionsQueries(queryClient)
    } catch (error) {
      message.error(getErrorMessage(error, '回滚失败'))
    } finally {
      rollingBackId.value = null
    }
  }

  async function handleUninstall(extension: ExtensionRecord) {
    uninstallingId.value = extension.id
    try {
      await uninstallExtension(extension.id)
      if (
        detailTarget.value?.mode === 'installed' &&
        detailTarget.value.extension.id === extension.id
      ) {
        detailDrawerVisible.value = false
        detailTarget.value = null
      }
      message.success('扩展已卸载')
      await invalidateExtensionsQueries(queryClient)
    } catch (error) {
      message.error(getErrorMessage(error, '卸载失败'))
    } finally {
      uninstallingId.value = null
    }
  }

  async function switchExtensionMode(nextMode: ExtensionMode, acceptDisclaimer = false) {
    modeSwitching.value = true
    try {
      const res = await updateExtensionMode({ mode: nextMode, acceptDisclaimer })
      queryClient.setQueryData(ADMIN_EXTENSION_SETTINGS_QUERY_KEY, {
        mode: res.mode,
        disclaimerAccepted: res.disclaimerAccepted,
        disclaimerAcceptedAt: res.disclaimerAcceptedAt,
      })
      userStore.setExtensionDeveloperMode(res.mode === 'developer')
      const labelMap: Record<ExtensionMode, string> = {
        official: '官方模式',
        community: '第三方源模式',
        developer: '开发者模式',
      }
      if (res.mode === 'official' && res.disabledCount > 0) {
        message.warning(`已切换为官方模式，并自动停用 ${res.disabledCount} 个第三方扩展`)
      } else {
        message.success(`已切换为${labelMap[res.mode]}`)
      }
      await invalidateExtensionsQueries(queryClient)
      return true
    } catch (error) {
      message.error(getErrorMessage(error, '切换扩展模式失败'))
      return false
    } finally {
      modeSwitching.value = false
    }
  }

  async function refreshInstalled() {
    await Promise.all([settingsQuery.refetch(), extensionsQuery.refetch(), catalogQuery.refetch()])
  }

  return {
    extensionMode,
    disclaimerAccepted,
    isCommunityAllowed,
    isDeveloperMode,
    modeSwitching,
    switchExtensionMode,
    sources,
    extensions,
    catalogItems,
    updatableCount,
    updatableByExtId,
    sourceNameById,
    sourcesLoading,
    extensionsLoading,
    catalogLoading,
    checkingUpdates,
    sourcesDrawerVisible,
    sourceFormVisible,
    editingSource,
    sourceSaving,
    syncingSourceId,
    deletingSourceId,
    openSourcesDrawer,
    openCreateSource,
    openEditSource,
    submitSource,
    syncSingleSource,
    removeSource,
    handleCheckUpdates,
    detailDrawerVisible,
    detailTarget,
    openInstalledDetail,
    openCatalogDetail,
    catalogActionExtId,
    togglingId,
    rollingBackId,
    uninstallingId,
    installFromCatalog,
    upgradeFromCatalog,
    handleToggleEnabled,
    handleRollback,
    handleUninstall,
    refreshInstalled,
  }
}
