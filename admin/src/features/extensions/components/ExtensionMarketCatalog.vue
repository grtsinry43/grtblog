<script setup lang="ts">
import { NButton, NCard, NEmpty, NPopconfirm, NSpace, NSpin, NTag } from 'naive-ui'

import type { ExtensionCatalogItem, ExtensionSourceRecord } from '../model/types'
import type { ExtensionKind } from '@shared/extensions'

defineProps<{
  items: ExtensionCatalogItem[]
  sources: ExtensionSourceRecord[]
  loading: boolean
  checking: boolean
  hasSearch: boolean
  actionExtId: string | null
}>()

const emit = defineEmits<{
  detail: [item: ExtensionCatalogItem]
  install: [item: ExtensionCatalogItem]
  upgrade: [item: ExtensionCatalogItem]
  addSource: []
  checkUpdates: []
}>()

function kindIconClass(kind?: ExtensionKind): string {
  switch (kind) {
    case 'page-effect':
      return 'ph--sparkle'
    case 'site-effect':
      return 'ph--globe-hemisphere-west'
    default:
      return 'ph--cube'
  }
}

function kindLabel(kind?: ExtensionKind): string {
  switch (kind) {
    case 'page-effect':
      return '页面效果'
    case 'site-effect':
      return '站点效果'
    case 'block':
      return '内容块'
    default:
      return '扩展'
  }
}

function needsConsent(item: ExtensionCatalogItem): boolean {
  const isolation = item.manifest?.isolation ?? 'shadow'
  const permissions = item.manifest?.permissions ?? []
  return isolation === 'light' || permissions.length > 0
}
</script>

<template>
  <NSpin :show="loading || checking">
    <NCard
      v-if="!loading && sources.length === 0"
      :bordered="false"
    >
      <NEmpty
        description="尚未添加任何扩展源，添加一个即可浏览和安装扩展"
        class="py-12"
      >
        <template #extra>
          <NButton
            type="primary"
            @click="emit('addSource')"
          >
            添加扩展源
          </NButton>
        </template>
      </NEmpty>
    </NCard>

    <NCard
      v-else-if="!loading && items.length === 0"
      :bordered="false"
    >
      <NEmpty
        :description="hasSearch ? '没有找到匹配的扩展' : '当前扩展源尚未拉取到扩展目录'"
        class="py-12"
      >
        <template
          v-if="!hasSearch"
          #extra
        >
          <NButton
            type="primary"
            :loading="checking"
            @click="emit('checkUpdates')"
          >
            拉取扩展目录
          </NButton>
        </template>
      </NEmpty>
    </NCard>

    <div
      v-else
      class="grid grid-cols-1 gap-4 xl:grid-cols-2"
    >
      <NCard
        v-for="item in items"
        :key="`${item.sourceId}:${item.extId || item.name}`"
        :bordered="false"
        hoverable
      >
        <div class="flex h-full flex-col justify-between gap-3">
          <div class="space-y-2.5">
            <div class="flex items-start justify-between gap-3">
              <div class="flex min-w-0 items-center gap-3">
                <div
                  class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-[var(--primary-color-suppl)]/15 text-[var(--primary-color)]"
                >
                  <span
                    class="iconify text-xl"
                    :class="kindIconClass(item.manifest?.kind)"
                  />
                </div>
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="truncate text-base font-medium">
                      {{ item.manifest?.displayName || item.name }}
                    </span>
                    <NTag
                      v-if="item.manifest?.version"
                      size="small"
                      :bordered="false"
                    >
                      {{
                        item.installed && item.installedVersion && item.hasUpdate
                          ? `v${item.installedVersion} → v${item.manifest.version}`
                          : `v${item.manifest.version}`
                      }}
                    </NTag>
                  </div>
                  <div class="mt-0.5 flex flex-wrap items-center gap-1.5">
                    <NTag
                      size="tiny"
                      :type="item.sourceTrust === 'official' ? 'info' : 'warning'"
                      :bordered="false"
                    >
                      {{ item.sourceTrust === 'official' ? '官方' : '第三方' }}
                    </NTag>
                    <NTag
                      size="tiny"
                      :bordered="false"
                    >
                      {{ kindLabel(item.manifest?.kind) }}
                    </NTag>
                    <NTag
                      v-if="item.valid && needsConsent(item)"
                      size="tiny"
                      type="warning"
                      :bordered="false"
                    >
                      需授权
                    </NTag>
                  </div>
                </div>
              </div>

              <NTag
                v-if="item.installed && !item.hasUpdate"
                size="small"
                type="success"
                :bordered="false"
              >
                已安装
              </NTag>
              <NTag
                v-else-if="item.installed && item.hasUpdate"
                size="small"
                type="warning"
                :bordered="false"
              >
                有更新
              </NTag>
            </div>

            <p
              v-if="!item.valid"
              class="text-sm text-[var(--error-color)]"
            >
              该扩展包未通过校验，暂不可安装（可点击详情查看原因）
            </p>
            <p
              v-else-if="item.conflictWithOtherSource"
              class="text-sm text-[var(--warning-color)]"
            >
              已通过其他扩展源安装同名扩展，为避免冲突已禁用操作
            </p>
            <p
              v-else
              class="line-clamp-2 min-h-[2.5em] text-sm text-[var(--text-color-2)]"
            >
              {{ item.manifest?.description || '暂无扩展简介' }}
            </p>
          </div>

          <div
            class="flex flex-wrap items-center justify-between gap-2 border-t border-[var(--divider-color)] pt-3"
          >
            <span class="text-xs text-[var(--text-color-3)]">
              {{
                item.manifest?.author
                  ? `${item.manifest.author} · ${item.sourceName}`
                  : item.sourceName
              }}
            </span>

            <NSpace :size="8">
              <NButton
                size="small"
                secondary
                @click="emit('detail', item)"
              >
                详情
              </NButton>

              <template v-if="item.valid && !item.conflictWithOtherSource">
                <template v-if="item.installed && !item.hasUpdate" />
                <NPopconfirm
                  v-else-if="needsConsent(item)"
                  positive-text="确认授权并继续"
                  negative-text="取消"
                  @positive-click="item.installed ? emit('upgrade', item) : emit('install', item)"
                >
                  <template #trigger>
                    <NButton
                      size="small"
                      type="primary"
                      :loading="actionExtId === item.extId"
                    >
                      {{ item.installed ? '更新' : '安装' }}
                    </NButton>
                  </template>
                  该扩展需要页面运行权限，请确认来自你信任的作者后再继续。
                </NPopconfirm>
                <NButton
                  v-else
                  size="small"
                  type="primary"
                  :loading="actionExtId === item.extId"
                  @click="item.installed ? emit('upgrade', item) : emit('install', item)"
                >
                  {{ item.installed ? '更新' : '安装' }}
                </NButton>
              </template>
            </NSpace>
          </div>
        </div>
      </NCard>
    </div>
  </NSpin>
</template>

<style scoped></style>
