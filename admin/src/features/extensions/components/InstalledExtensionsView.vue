<script setup lang="ts">
import {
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
import { useRouter } from 'vue-router'

import { ScrollContainer } from '@/components'

import { useExtensionsCenter } from '../composables/use-extensions-center'

import ExtensionDetailDrawer from './ExtensionDetailDrawer.vue'
import ExtensionModeModals from './ExtensionModeModals.vue'
import InstalledExtensionsGrid from './InstalledExtensionsGrid.vue'
import SiteEffectsConfigDrawer from './SiteEffectsConfigDrawer.vue'

import type { SelectOption } from 'naive-ui'

const message = useMessage()
const router = useRouter()

const {
  disclaimerAccepted,
  isDeveloperMode,
  modeSwitching,
  switchExtensionMode,
  extensions,
  extensionsLoading,
  updatableCount,
  updatableByExtId,
  checkingUpdates,
  detailDrawerVisible,
  detailTarget,
  catalogActionExtId,
  togglingId,
  rollingBackId,
  uninstallingId,
  openInstalledDetail,
  handleCheckUpdates,
  installFromCatalog,
  upgradeFromCatalog,
  handleToggleEnabled,
  handleRollback,
  handleUninstall,
  refreshInstalled,
} = useExtensionsCenter(message)

const keyword = ref('')
const kindFilter = ref<string | null>(null)
const modeModalsRef = ref<InstanceType<typeof ExtensionModeModals> | null>(null)
const siteEffectsDrawerVisible = ref(false)
const siteEffectsFocusExtId = ref<string | null>(null)

const kindOptions: SelectOption[] = [
  { label: '全部类型', value: 'all' },
  { label: '内容块', value: 'block' },
  { label: '页面效果', value: 'page-effect' },
  { label: '站点效果', value: 'site-effect' },
]

const filteredExtensions = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return extensions.value.filter((item) => {
    if (kindFilter.value && kindFilter.value !== 'all' && item.kind !== kindFilter.value) {
      return false
    }
    if (!kw) return true
    return (
      (item.manifest?.displayName ?? '').toLowerCase().includes(kw) ||
      (item.manifest?.description ?? '').toLowerCase().includes(kw) ||
      (item.manifest?.author ?? '').toLowerCase().includes(kw) ||
      item.name.toLowerCase().includes(kw)
    )
  })
})

const hasSearch = computed(() =>
  Boolean(keyword.value.trim() || (kindFilter.value && kindFilter.value !== 'all')),
)

const enabledCommunityCount = computed(
  () => extensions.value.filter((item) => item.enabled && item.sourceTrust !== 'official').length,
)

const hasSiteEffects = computed(() => extensions.value.some((item) => item.kind === 'site-effect'))

function openSiteEffectsDrawer(extId: string | null = null) {
  siteEffectsFocusExtId.value = extId
  siteEffectsDrawerVisible.value = true
}

function goMarket() {
  void router.push({ name: 'pluginMarket' })
}

function handleToggleDeveloperMode(next: boolean) {
  if (next) {
    if (!disclaimerAccepted.value) {
      modeModalsRef.value?.openDisclaimer('developer')
      return
    }
    void switchExtensionMode('developer', false)
    return
  }
  // 关闭开发者模式：如果仍有第三方扩展启用则退回第三方源模式，否则回到官方模式
  const fallbackMode = enabledCommunityCount.value > 0 ? 'community' : 'official'
  void switchExtensionMode(fallbackMode, false)
}
</script>

<template>
  <ScrollContainer wrapper-class="flex flex-col gap-y-4">
    <NCard :bordered="false">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2.5">
          <div class="text-lg font-medium">已安装扩展</div>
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
            placeholder="搜索扩展名称或描述"
            style="width: 210px"
          />
          <NSelect
            v-model:value="kindFilter"
            clearable
            placeholder="全部类型"
            :options="kindOptions"
            style="width: 130px"
          />
          <NButton
            v-if="hasSiteEffects"
            secondary
            type="info"
            @click="openSiteEffectsDrawer(null)"
          >
            全站效果规则
          </NButton>
          <NButton
            secondary
            :loading="checkingUpdates || extensionsLoading"
            @click="
              () => {
                void refreshInstalled()
                void handleCheckUpdates()
              }
            "
          >
            检查更新
          </NButton>
          <NButton
            type="primary"
            @click="goMarket"
          >
            前往扩展市场
          </NButton>
          <NDivider vertical />
          <div class="flex items-center gap-2">
            <span class="text-xs text-[var(--text-color-2)]">开发者模式</span>
            <NSwitch
              size="small"
              :value="isDeveloperMode"
              :loading="modeSwitching"
              @update:value="handleToggleDeveloperMode"
            />
          </div>
        </NSpace>
      </div>
    </NCard>

    <InstalledExtensionsGrid
      :extensions="filteredExtensions"
      :loading="extensionsLoading"
      :has-search="hasSearch"
      :updatable-by-ext-id="updatableByExtId"
      :action-ext-id="catalogActionExtId"
      :toggling-id="togglingId"
      :rolling-back-id="rollingBackId"
      :uninstalling-id="uninstallingId"
      @detail="openInstalledDetail"
      @configure-site-effect="(ext) => openSiteEffectsDrawer(ext.extId)"
      @toggle-enabled="handleToggleEnabled"
      @upgrade="upgradeFromCatalog"
      @rollback="handleRollback"
      @uninstall="handleUninstall"
      @go-market="goMarket"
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

    <SiteEffectsConfigDrawer
      v-model:visible="siteEffectsDrawerVisible"
      :extensions="extensions"
      :focus-ext-id="siteEffectsFocusExtId"
    />
  </ScrollContainer>
</template>

<style scoped></style>
