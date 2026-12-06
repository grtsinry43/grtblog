<script setup lang="ts">
import {
  NButton,
  NCard,
  NDrawer,
  NDrawerContent,
  NEmpty,
  NPopconfirm,
  NSpace,
  NSpin,
  NTag,
  NTooltip,
} from 'naive-ui'

import { ScrollContainer } from '@/components'
import { formatDate } from '@/utils/format'

import type { ExtensionSourceRecord } from '../model/types'

const visible = defineModel<boolean>('visible', { required: true })

defineProps<{
  sources: ExtensionSourceRecord[]
  loading: boolean
  syncingSourceId: number | null
  deletingSourceId: number | null
}>()

const emit = defineEmits<{
  create: []
  edit: [source: ExtensionSourceRecord]
  sync: [source: ExtensionSourceRecord]
  delete: [source: ExtensionSourceRecord]
}>()
</script>

<template>
  <NDrawer
    :show="visible"
    placement="right"
    width="min(560px, 100%)"
    @update:show="visible = $event"
  >
    <NDrawerContent
      title="管理扩展源"
      closable
      header-style="padding: 20px 24px"
      body-style="padding: 0"
    >
      <ScrollContainer wrapper-class="flex flex-col gap-3">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs text-[var(--text-color-3)]">
            添加公开或私有（Access Token）HTTPS Git 扩展仓库。
          </span>
          <NButton
            size="small"
            type="primary"
            @click="emit('create')"
          >
            添加扩展源
          </NButton>
        </div>

        <NSpin :show="loading">
          <NEmpty
            v-if="!loading && sources.length === 0"
            description="暂无扩展源，点击右上角添加一个"
            class="py-12"
          />

          <div
            v-else
            class="flex flex-col gap-2.5"
          >
            <NCard
              v-for="source in sources"
              :key="source.id"
              size="small"
            >
              <div class="flex flex-col gap-2">
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0 space-y-0.5">
                    <div class="flex flex-wrap items-center gap-1.5">
                      <span class="font-medium">{{ source.name }}</span>
                      <NTag
                        v-if="source.trust === 'official'"
                        size="small"
                        type="info"
                        :bordered="false"
                      >
                        官方内置
                      </NTag>
                      <NTag
                        v-else
                        size="small"
                        type="warning"
                        :bordered="false"
                      >
                        第三方
                      </NTag>
                      <NTag
                        size="small"
                        :bordered="false"
                      >
                        {{ source.ref || 'main' }}
                      </NTag>
                      <NTag
                        v-if="source.hasAuthToken"
                        size="small"
                        type="success"
                        :bordered="false"
                      >
                        私有凭证
                      </NTag>
                    </div>
                    <div
                      class="truncate font-mono text-xs text-[var(--text-color-3)]"
                      :title="source.gitUrl"
                    >
                      {{ source.gitUrl }}
                    </div>
                  </div>

                  <NSpace
                    :size="6"
                    class="shrink-0"
                  >
                    <NButton
                      size="small"
                      secondary
                      :loading="syncingSourceId === source.id"
                      @click="emit('sync', source)"
                    >
                      刷新
                    </NButton>
                    <NButton
                      size="small"
                      quaternary
                      @click="emit('edit', source)"
                    >
                      编辑
                    </NButton>
                    <NPopconfirm
                      v-if="source.trust !== 'official'"
                      positive-text="删除"
                      negative-text="取消"
                      @positive-click="emit('delete', source)"
                    >
                      <template #trigger>
                        <NButton
                          size="small"
                          quaternary
                          type="error"
                          :loading="deletingSourceId === source.id"
                        >
                          删除
                        </NButton>
                      </template>
                      确认删除该扩展源？（已安装扩展不会自动卸载）
                    </NPopconfirm>
                  </NSpace>
                </div>

                <div class="flex flex-wrap items-center gap-2 text-xs text-[var(--text-color-3)]">
                  <span>共 {{ source.cachedCount ?? 0 }} 个扩展</span>
                  <template v-if="(source.updatableCount ?? 0) > 0">
                    <span>·</span>
                    <NTag
                      size="small"
                      type="warning"
                      :bordered="false"
                    >
                      {{ source.updatableCount }} 个可更新
                    </NTag>
                  </template>
                  <span>·</span>
                  <NTooltip v-if="source.lastError">
                    <template #trigger>
                      <NTag
                        size="small"
                        type="error"
                        :bordered="false"
                      >
                        最近拉取失败
                      </NTag>
                    </template>
                    {{ source.lastError }}
                  </NTooltip>
                  <span v-else-if="source.lastSyncedAt">
                    更新于 {{ formatDate(source.lastSyncedAt) }}
                  </span>
                  <span v-else>尚未拉取目录</span>
                </div>
              </div>
            </NCard>
          </div>
        </NSpin>
      </ScrollContainer>

      <template #footer>
        <NSpace justify="end">
          <NButton @click="visible = false">关闭</NButton>
        </NSpace>
      </template>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped></style>
