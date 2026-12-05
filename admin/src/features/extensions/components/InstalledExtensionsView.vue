<script setup lang="ts">
import { NButton, NCard, NInput, NSelect, NSpace, NTag, useMessage } from 'naive-ui'
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'

import { ScrollContainer } from '@/components'

import { useExtensionsCenter } from '../composables/use-extensions-center'

import ExtensionDetailDrawer from './ExtensionDetailDrawer.vue'
import InstalledExtensionsGrid from './InstalledExtensionsGrid.vue'

import type { SelectOption } from 'naive-ui'

const message = useMessage()
const router = useRouter()

const {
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

function goMarket() {
  void router.push({ name: 'pluginMarket' })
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
      @toggle-enabled="handleToggleEnabled"
      @upgrade="upgradeFromCatalog"
      @rollback="handleRollback"
      @uninstall="handleUninstall"
      @go-market="goMarket"
    />

    <ExtensionDetailDrawer
      v-model:visible="detailDrawerVisible"
      :target="detailTarget"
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
  </ScrollContainer>
</template>

<style scoped></style>
