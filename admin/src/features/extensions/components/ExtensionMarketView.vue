<script setup lang="ts">
import {
  NBadge,
  NButton,
  NCard,
  NDivider,
  NInput,
  NSelect,
  NSpace,
  NSwitch,
  NTag,
  useMessage,
} from 'naive-ui'
import { computed, ref } from 'vue'

import { ScrollContainer } from '@/components'

import { useExtensionsCenter } from '../composables/use-extensions-center'

import ExtensionDetailDrawer from './ExtensionDetailDrawer.vue'
import ExtensionMarketCatalog from './ExtensionMarketCatalog.vue'
import ExtensionModeModals from './ExtensionModeModals.vue'
import ExtensionSourceFormDrawer from './ExtensionSourceFormDrawer.vue'
import ExtensionSourcesDrawer from './ExtensionSourcesDrawer.vue'

import type { SelectOption } from 'naive-ui'

const message = useMessage()

const {
  disclaimerAccepted,
  isCommunityAllowed,
  isDeveloperMode,
  modeSwitching,
  switchExtensionMode,
  extensions,
  sources,
  catalogItems,
  updatableCount,
  sourcesLoading,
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
} = useExtensionsCenter(message)

const keyword = ref('')
const selectedSourceId = ref<number | null>(null)
const modeModalsRef = ref<InstanceType<typeof ExtensionModeModals> | null>(null)

const sourceOptions = computed<SelectOption[]>(() => [
  { label: '全部扩展源', value: 0 },
  ...sources.value.map((src) => ({
    label: src.name,
    value: src.id,
  })),
])

const filteredItems = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return catalogItems.value.filter((item) => {
    if (selectedSourceId.value && selectedSourceId.value !== 0) {
      if (item.sourceId !== selectedSourceId.value) return false
    }
    if (!kw) return true
    return (
      (item.manifest?.displayName ?? '').toLowerCase().includes(kw) ||
      (item.manifest?.description ?? '').toLowerCase().includes(kw) ||
      (item.manifest?.author ?? '').toLowerCase().includes(kw) ||
      item.sourceName.toLowerCase().includes(kw) ||
      item.name.toLowerCase().includes(kw)
    )
  })
})

const hasSourceError = computed(() => sources.value.some((src) => Boolean(src.lastError)))
const hasSearch = computed(() =>
  Boolean(keyword.value.trim() || (selectedSourceId.value && selectedSourceId.value !== 0)),
)
const enabledCommunityCount = computed(
  () => extensions.value.filter((item) => item.enabled && item.sourceTrust !== 'official').length,
)

function handleToggleCommunity(next: boolean) {
  if (next) {
    if (!disclaimerAccepted.value) {
      modeModalsRef.value?.openDisclaimer('community')
      return
    }
    void switchExtensionMode('community', false)
    return
  }
  if (enabledCommunityCount.value > 0) {
    modeModalsRef.value?.openDowngrade()
    return
  }
  void switchExtensionMode('official', false)
}
</script>

<template>
  <ScrollContainer wrapper-class="flex flex-col gap-y-4">
    <NCard :bordered="false">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2.5">
          <div class="text-lg font-medium">扩展市场</div>
          <NTag
            v-if="!isCommunityAllowed"
            size="small"
            type="info"
            :bordered="false"
          >
            官方源
          </NTag>
          <NTag
            v-if="updatableCount > 0"
            size="small"
            type="warning"
            :bordered="false"
          >
            {{ updatableCount }} 个可更新
          </NTag>
        </div>

        <NSpace
          align="center"
          :size="8"
        >
          <NInput
            v-model:value="keyword"
            clearable
            placeholder="搜索扩展名称、作者或描述"
            style="width: 220px"
          />
          <NSelect
            v-if="isCommunityAllowed && sources.length > 1"
            v-model:value="selectedSourceId"
            clearable
            placeholder="全部扩展源"
            :options="sourceOptions"
            style="width: 140px"
          />
          <NButton
            secondary
            :loading="checkingUpdates"
            @click="handleCheckUpdates"
          >
            检查更新
          </NButton>
          <NBadge
            v-if="isCommunityAllowed"
            :dot="hasSourceError"
          >
            <NButton
              secondary
              @click="openSourcesDrawer"
            >
              管理扩展源
            </NButton>
          </NBadge>
          <NDivider vertical />
          <div class="flex items-center gap-2">
            <span class="text-xs text-[var(--text-color-2)]">第三方源</span>
            <NSwitch
              size="small"
              :value="isCommunityAllowed"
              :loading="modeSwitching"
              @update:value="handleToggleCommunity"
            />
          </div>
        </NSpace>
      </div>
    </NCard>

    <ExtensionMarketCatalog
      :items="filteredItems"
      :sources="sources"
      :loading="catalogLoading"
      :checking="checkingUpdates"
      :has-search="hasSearch"
      :action-ext-id="catalogActionExtId"
      @detail="openCatalogDetail"
      @install="installFromCatalog"
      @upgrade="upgradeFromCatalog"
      @add-source="openCreateSource"
      @check-updates="handleCheckUpdates"
    />

    <ExtensionSourcesDrawer
      v-model:visible="sourcesDrawerVisible"
      :sources="sources"
      :loading="sourcesLoading"
      :syncing-source-id="syncingSourceId"
      :deleting-source-id="deletingSourceId"
      @create="openCreateSource"
      @edit="openEditSource"
      @sync="syncSingleSource"
      @delete="removeSource"
    />

    <ExtensionSourceFormDrawer
      v-model:visible="sourceFormVisible"
      :editing-source="editingSource"
      :saving="sourceSaving"
      @submit="submitSource"
    />

    <ExtensionDetailDrawer
      v-model:visible="detailDrawerVisible"
      :target="detailTarget"
      :developer-mode="isDeveloperMode"
      :action-loading="catalogActionExtId !== null"
      :toggling="togglingId !== null"
      :rolling-back="rollingBackId !== null"
      :uninstalling="uninstallingId !== null"
      @install="installFromCatalog"
      @upgrade="upgradeFromCatalog"
      @toggle-enabled="handleToggleEnabled"
      @rollback="handleRollback"
      @uninstall="handleUninstall"
    />

    <ExtensionModeModals
      ref="modeModalsRef"
      :switching="modeSwitching"
      :enabled-community-count="enabledCommunityCount"
      @confirm="switchExtensionMode"
    />
  </ScrollContainer>
</template>

<style scoped></style>
