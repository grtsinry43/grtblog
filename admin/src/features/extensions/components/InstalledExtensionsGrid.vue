<script setup lang="ts">
import { NButton, NCard, NEmpty, NPopconfirm, NSpace, NSpin, NSwitch, NTag } from 'naive-ui'

import type { ExtensionCatalogItem, ExtensionRecord } from '../model/types'
import type { ExtensionKind } from '@shared/extensions'

const props = defineProps<{
  extensions: ExtensionRecord[]
  loading: boolean
  hasSearch: boolean
  updatableByExtId: Map<string, ExtensionCatalogItem>
  actionExtId: string | null
  togglingId: number | null
  rollingBackId: number | null
  uninstallingId: number | null
}>()

const emit = defineEmits<{
  detail: [extension: ExtensionRecord]
  configureSiteEffect: [extension: ExtensionRecord]
  toggleEnabled: [extension: ExtensionRecord, enabled: boolean]
  upgrade: [item: ExtensionCatalogItem]
  rollback: [extension: ExtensionRecord]
  uninstall: [extension: ExtensionRecord]
  goMarket: []
}>()

function kindIconClass(kind: ExtensionKind): string {
  switch (kind) {
    case 'page-effect':
      return 'ph--sparkle'
    case 'site-effect':
      return 'ph--globe-hemisphere-west'
    default:
      return 'ph--cube'
  }
}

function kindLabel(kind: ExtensionKind): string {
  switch (kind) {
    case 'page-effect':
      return '页面效果'
    case 'site-effect':
      return '站点效果'
    default:
      return '内容块'
  }
}

function needsAuthTag(ext: ExtensionRecord): boolean {
  return ext.isolation === 'light' || (ext.manifest?.permissions?.length ?? 0) > 0
}

function getUpdateItem(ext: ExtensionRecord): ExtensionCatalogItem | null {
  return props.updatableByExtId.get(ext.extId) ?? null
}
</script>

<template>
  <NSpin :show="loading">
    <NCard
      v-if="!loading && extensions.length === 0"
      :bordered="false"
    >
      <NEmpty
        :description="hasSearch ? '没有找到匹配的扩展' : '还没有安装任何扩展，去扩展市场逛逛吧'"
        class="py-12"
      >
        <template
          v-if="!hasSearch"
          #extra
        >
          <NButton
            type="primary"
            @click="emit('goMarket')"
          >
            前往扩展市场
          </NButton>
        </template>
      </NEmpty>
    </NCard>

    <div
      v-else
      class="grid grid-cols-1 gap-4 xl:grid-cols-2"
    >
      <NCard
        v-for="item in extensions"
        :key="item.id"
        :bordered="false"
        hoverable
      >
        <div class="flex h-full flex-col justify-between gap-3">
          <div class="space-y-2.5">
            <div class="flex items-start justify-between gap-3">
              <div class="flex min-w-0 items-center gap-3">
                <div
                  class="flex h-10 w-10 shrink-0 items-center justify-center rounded-naive bg-[var(--primary-color-suppl)]/15 text-[var(--primary-color)]"
                >
                  <span
                    class="iconify text-xl"
                    :class="kindIconClass(item.kind)"
                  />
                </div>
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="truncate text-base font-medium">
                      {{ item.manifest?.displayName || item.name }}
                    </span>
                    <NTag
                      size="small"
                      :bordered="false"
                    >
                      v{{ item.version }}
                    </NTag>
                    <NTag
                      v-if="getUpdateItem(item)"
                      size="small"
                      type="warning"
                      :bordered="false"
                    >
                      可更新 v{{ getUpdateItem(item)?.manifest?.version }}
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
                      {{ kindLabel(item.kind) }}
                    </NTag>
                    <NTag
                      v-if="needsAuthTag(item)"
                      size="tiny"
                      type="warning"
                      :bordered="false"
                    >
                      需授权
                    </NTag>
                  </div>
                </div>
              </div>

              <NSwitch
                :value="item.enabled"
                :loading="togglingId === item.id"
                @update:value="(val: boolean) => emit('toggleEnabled', item, val)"
              />
            </div>

            <p class="line-clamp-2 min-h-[2.5em] text-sm text-[var(--text-color-2)]">
              {{ item.manifest?.description || '暂无扩展简介' }}
            </p>
          </div>

          <div
            class="flex flex-wrap items-center justify-between gap-2 border-t border-naive-border pt-3"
          >
            <span class="text-xs text-[var(--text-color-3)]">
              {{ item.manifest?.author ? `作者：${item.manifest.author}` : '' }}
            </span>

            <NSpace :size="8">
              <NButton
                v-if="getUpdateItem(item)"
                size="small"
                type="primary"
                :loading="actionExtId === item.extId"
                @click="emit('upgrade', getUpdateItem(item)!)"
              >
                更新
              </NButton>
              <NButton
                v-if="item.kind === 'site-effect'"
                size="small"
                secondary
                type="info"
                @click="emit('configureSiteEffect', item)"
              >
                配置规则
              </NButton>
              <NButton
                size="small"
                secondary
                @click="emit('detail', item)"
              >
                详情
              </NButton>
              <NPopconfirm
                v-if="item.hasPreviousVersion"
                positive-text="回滚"
                negative-text="取消"
                @positive-click="emit('rollback', item)"
              >
                <template #trigger>
                  <NButton
                    size="small"
                    secondary
                    type="warning"
                    :loading="rollingBackId === item.id"
                  >
                    回滚
                  </NButton>
                </template>
                确认回滚至上一版本 v{{ item.previousVersion }}？
              </NPopconfirm>
              <NPopconfirm
                positive-text="卸载"
                negative-text="取消"
                @positive-click="emit('uninstall', item)"
              >
                <template #trigger>
                  <NButton
                    size="small"
                    secondary
                    type="error"
                    :loading="uninstallingId === item.id"
                  >
                    卸载
                  </NButton>
                </template>
                确认卸载该扩展？已插入文章中的区块将降级为提示卡片。
              </NPopconfirm>
            </NSpace>
          </div>
        </div>
      </NCard>
    </div>
  </NSpin>
</template>

<style scoped></style>
