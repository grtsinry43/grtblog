<script setup lang="ts">
import { NBadge, NButton, NInput, NSelect, NSwitch, useMessage } from 'naive-ui'
import { computed, ref } from 'vue'

import { ScrollContainer } from '@/components'

import { useExtensionsCenter } from '../composables/use-extensions-center'

import ExtensionDetailDrawer from './ExtensionDetailDrawer.vue'
import ExtensionMarketCatalog from './ExtensionMarketCatalog.vue'
import ExtensionModeModals from './ExtensionModeModals.vue'
import ExtensionSourceFormDrawer from './ExtensionSourceFormDrawer.vue'
import ExtensionSourcesDrawer from './ExtensionSourcesDrawer.vue'

import type { SelectOption } from 'naive-ui'

type MarketCategory = 'all' | 'official' | 'block' | 'page-effect' | 'site-effect' | 'updatable'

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
const activeCategory = ref<MarketCategory>('all')
const selectedSourceId = ref<number | null>(null)
const modeModalsRef = ref<InstanceType<typeof ExtensionModeModals> | null>(null)

const heroIcons = [
  { icon: 'ph--music-notes', tone: 'text-emerald-600 dark:text-emerald-400 bg-emerald-500/10' },
  { icon: 'ph--chart-line-up', tone: 'text-sky-600 dark:text-sky-400 bg-sky-500/10' },
  { icon: 'ph--paint-brush', tone: 'text-amber-600 dark:text-amber-400 bg-amber-500/10' },
  { icon: 'ph--github-logo', tone: 'text-slate-700 dark:text-slate-300 bg-slate-500/10' },
  { icon: 'ph--snowflake', tone: 'text-cyan-600 dark:text-cyan-400 bg-cyan-500/10' },
  { icon: 'ph--envelope-open', tone: 'text-rose-600 dark:text-rose-400 bg-rose-500/10' },
]

const sourceOptions = computed<SelectOption[]>(() => [
  { label: '全部扩展源', value: 0 },
  ...sources.value.map((src) => ({
    label: src.name,
    value: src.id,
  })),
])

const baseSourceItems = computed(() => {
  if (!selectedSourceId.value || selectedSourceId.value === 0) {
    return catalogItems.value
  }
  return catalogItems.value.filter((item) => item.sourceId === selectedSourceId.value)
})

const categoryTabs = computed(() => {
  const list = baseSourceItems.value
  const officialCount = list.filter((i) => i.sourceTrust === 'official').length
  const blockCount = list.filter((i) => i.manifest?.kind === 'block').length
  const pageEffectCount = list.filter((i) => i.manifest?.kind === 'page-effect').length
  const siteEffectCount = list.filter((i) => i.manifest?.kind === 'site-effect').length
  const updateCount = list.filter((i) => i.installed && i.hasUpdate).length

  const tabs: Array<{ key: MarketCategory; label: string; icon: string; count: number }> = [
    { key: 'all', label: '全部发现', icon: 'ph--squares-four', count: list.length },
  ]
  if (isCommunityAllowed.value) {
    tabs.push({
      key: 'official',
      label: '官方精选',
      icon: 'ph--seal-check',
      count: officialCount,
    })
  }
  tabs.push(
    { key: 'block', label: '内容块', icon: 'ph--cube', count: blockCount },
    { key: 'page-effect', label: '页面效果', icon: 'ph--paint-brush', count: pageEffectCount },
    {
      key: 'site-effect',
      label: '全站效果',
      icon: 'ph--globe-hemisphere-west',
      count: siteEffectCount,
    },
  )
  if (updateCount > 0) {
    tabs.push({
      key: 'updatable',
      label: '可更新',
      icon: 'ph--arrow-circle-up',
      count: updateCount,
    })
  }
  return tabs
})

const filteredItems = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return baseSourceItems.value.filter((item) => {
    if (activeCategory.value === 'official' && item.sourceTrust !== 'official') return false
    if (activeCategory.value === 'block' && item.manifest?.kind !== 'block') return false
    if (activeCategory.value === 'page-effect' && item.manifest?.kind !== 'page-effect')
      return false
    if (activeCategory.value === 'site-effect' && item.manifest?.kind !== 'site-effect')
      return false
    if (activeCategory.value === 'updatable' && !(item.installed && item.hasUpdate)) return false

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
  Boolean(
    keyword.value.trim() ||
    activeCategory.value !== 'all' ||
    (selectedSourceId.value && selectedSourceId.value !== 0),
  ),
)
const shouldGroupByKind = computed(() => activeCategory.value === 'all' && !keyword.value.trim())
const installedCount = computed(() => catalogItems.value.filter((i) => i.installed).length)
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
  if (activeCategory.value === 'official') {
    activeCategory.value = 'all'
  }
  void switchExtensionMode('official', false)
}
</script>

<template>
  <ScrollContainer wrapper-class="flex flex-col gap-y-6 pb-8">
    <!-- Hero Banner -->
    <section
      class="market-hero relative overflow-hidden rounded-naive border border-naive-border bg-naive-card px-6 py-6 sm:px-8 sm:py-7"
    >
      <!-- Subtle decorative backdrop -->
      <div
        class="pointer-events-none absolute -top-24 -right-24 h-72 w-72 rounded-full bg-primary/10 blur-3xl"
      />
      <div
        class="pointer-events-none absolute -bottom-24 left-1/3 h-56 w-56 rounded-full bg-primary/6 blur-3xl"
      />

      <div class="relative flex flex-col gap-6 lg:flex-row lg:items-center lg:justify-between">
        <!-- Left Copy + Search -->
        <div class="flex max-w-xl flex-col gap-3">
          <div class="flex flex-wrap items-center gap-2 text-xs text-naive-text3">
            <span
              class="inline-flex items-center gap-1.5 rounded-full border border-naive-border bg-naive-card/80 px-2.5 py-0.5 font-medium text-primary"
            >
              <span class="iconify text-xs ph--seal-check-fill" />
              {{ isCommunityAllowed ? '官方 + 第三方源' : '官方精选源' }}
            </span>
            <span>{{ catalogItems.length }} 款可用</span>
            <span v-if="installedCount > 0">· 已装 {{ installedCount }} 款</span>
            <span
              v-if="updatableCount > 0"
              class="font-medium text-amber-600 dark:text-amber-400"
            >
              · {{ updatableCount }} 款可更新
            </span>
          </div>

          <div>
            <h1 class="text-2xl font-semibold tracking-tight sm:text-[26px]">扩展市场</h1>
            <p class="mt-1 text-sm leading-relaxed text-naive-text3">
              一键为博客装上精选内容块、阅读排版效果与全站氛围特效，按需加载、安全隔离。
            </p>
          </div>

          <div class="mt-1 flex flex-wrap items-center gap-2.5">
            <NInput
              v-model:value="keyword"
              clearable
              size="medium"
              placeholder="搜索音乐、图表、首字下沉、节日飘雪…"
              class="max-w-sm flex-1"
            >
              <template #prefix>
                <span class="iconify text-base text-naive-text3 ph--magnifying-glass" />
              </template>
            </NInput>

            <NBadge
              :value="updatableCount"
              :show="updatableCount > 0"
            >
              <NButton
                secondary
                size="medium"
                :loading="checkingUpdates"
                @click="handleCheckUpdates"
              >
                <template #icon><span class="iconify ph--arrow-clockwise" /></template>
                同步目录
              </NButton>
            </NBadge>
          </div>
        </div>

        <!-- Right Visual Icon Mosaic + Quiet Source Controls -->
        <div class="flex flex-col items-start gap-4 lg:items-end">
          <!-- Decorative Icon Tiles (hidden on small screens to keep mobile clean) -->
          <div
            class="hidden grid-cols-3 gap-2.5 lg:grid"
            aria-hidden="true"
          >
            <div
              v-for="(tile, idx) in heroIcons"
              :key="tile.icon"
              class="flex h-12 w-12 items-center justify-center rounded-naive border border-naive-border/80 bg-naive-card/90 shadow-xs transition-transform duration-300 hover:-translate-y-0.5"
              :class="idx % 2 === 1 ? 'translate-y-1.5' : ''"
            >
              <div
                class="flex h-8 w-8 items-center justify-center rounded-naive-sm"
                :class="tile.tone"
              >
                <span
                  class="iconify text-lg"
                  :class="tile.icon"
                />
              </div>
            </div>
          </div>

          <!-- Quiet source utility bar -->
          <div class="flex flex-wrap items-center gap-3 text-xs">
            <NBadge
              v-if="isCommunityAllowed"
              :dot="hasSourceError"
            >
              <NButton
                size="small"
                quaternary
                @click="openSourcesDrawer"
              >
                <template #icon><span class="iconify ph--git-branch" /></template>
                管理扩展源 ({{ sources.length }})
              </NButton>
            </NBadge>

            <label
              class="inline-flex cursor-pointer items-center gap-2 rounded-naive-sm border border-naive-border bg-naive-card/70 px-2.5 py-1 text-xs text-naive-text3"
            >
              <span>第三方源</span>
              <NSwitch
                size="small"
                :value="isCommunityAllowed"
                :loading="modeSwitching"
                @update:value="handleToggleCommunity"
              />
            </label>
          </div>
        </div>
      </div>
    </section>

    <!-- Category Filter Bar -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-1.5">
        <button
          v-for="tab in categoryTabs"
          :key="tab.key"
          type="button"
          class="inline-flex cursor-pointer items-center gap-1.5 rounded-naive border px-3 py-1.5 text-xs font-medium transition-colors"
          :class="
            activeCategory === tab.key
              ? 'border-primary bg-primary/10 text-primary'
              : 'border-naive-border bg-naive-card text-naive-text3 hover:border-primary/40 hover:text-[var(--text-color-1)]'
          "
          @click="activeCategory = tab.key"
        >
          <span
            class="iconify text-sm"
            :class="tab.icon"
          />
          <span>{{ tab.label }}</span>
          <span
            class="ml-0.5 text-[11px] opacity-70"
            :class="activeCategory === tab.key ? 'text-primary' : ''"
          >
            {{ tab.count }}
          </span>
        </button>
      </div>

      <NSelect
        v-if="isCommunityAllowed && sources.length > 1"
        v-model:value="selectedSourceId"
        size="small"
        clearable
        placeholder="全部扩展源"
        :options="sourceOptions"
        style="width: 160px"
      />
    </div>

    <!-- Catalog Shelves / Grid -->
    <ExtensionMarketCatalog
      :items="filteredItems"
      :sources="sources"
      :loading="catalogLoading"
      :checking="checkingUpdates"
      :has-search="hasSearch"
      :grouped="shouldGroupByKind"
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
