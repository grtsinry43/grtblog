<script setup lang="ts">
import { NButton, NCard, NProgress, NTag } from 'naive-ui'
import { nextTick, useTemplateRef, watch } from 'vue'

import type { UploadBackfillThumbnailsResponse } from '../api'
import type { SyncLogItem } from '../model/compress'
import type { UploadSyncResponse } from '@/services/uploads'

const props = defineProps<{
  visible: boolean
  syncing: boolean
  collapsed: boolean
  phase: 'idle' | 'index' | 'thumbnail' | 'done' | 'error'
  phaseTitle: string
  current: number
  total: number
  progressPercent: number
  currentFileLabel: string
  logs: SyncLogItem[]
  canCancel?: boolean
  cancelling?: boolean
  hint?: string
  indexSummary?: UploadSyncResponse | null
  thumbnailSummary?: UploadBackfillThumbnailsResponse | null
  summaryTags?: Array<{ label: string; type: 'info' | 'success' | 'warning' | 'error' }>
}>()

const emit = defineEmits<{
  toggleCollapse: []
  cancel: []
  close: []
}>()

const logViewportRef = useTemplateRef<HTMLDivElement>('logViewport')

watch(
  () => props.logs.length,
  () => {
    nextTick(() => {
      const el = logViewportRef.value
      if (el) {
        el.scrollTop = el.scrollHeight
      }
    })
  },
)

function phaseTagType(phase: SyncLogItem['phase'], action: string) {
  if (phase === 'error' || action === 'failed') return 'error'
  if (phase === 'done' || action === 'generated' || action === 'created') return 'success'
  if (action === 'processing' || action === 'updated') return 'info'
  if (action === 'deleted') return 'warning'
  return 'default'
}
</script>

<template>
  <NCard
    v-if="visible"
    :bordered="false"
    size="small"
    class="sync-panel-card"
  >
    <div class="panel-header">
      <div class="panel-title-group">
        <span
          class="status-dot"
          :class="{
            'is-running': syncing,
            'is-done': phase === 'done',
            'is-error': phase === 'error',
          }"
        />
        <span class="panel-title">{{ phaseTitle }}</span>
        <NTag
          v-if="total > 0"
          size="tiny"
          :bordered="false"
          type="info"
        >
          {{ current }} / {{ total }}
        </NTag>
      </div>
      <div class="panel-actions">
        <NButton
          v-if="syncing && canCancel"
          size="tiny"
          quaternary
          type="warning"
          :loading="cancelling"
          @click="emit('cancel')"
        >
          取消任务
        </NButton>
        <NButton
          size="tiny"
          quaternary
          @click="emit('toggleCollapse')"
        >
          {{ collapsed ? '展开日志' : '收起日志' }}
        </NButton>
        <NButton
          v-if="!syncing"
          size="tiny"
          quaternary
          @click="emit('close')"
        >
          关闭
        </NButton>
      </div>
    </div>

    <div class="progress-area">
      <NProgress
        type="line"
        :percentage="progressPercent"
        :processing="syncing"
        :status="phase === 'error' ? 'error' : phase === 'done' ? 'success' : 'info'"
        :height="6"
      />
      <div
        v-if="currentFileLabel"
        class="current-file-line"
        :title="currentFileLabel"
      >
        <span class="current-prefix">{{ syncing ? '正在处理：' : '状态：' }}</span>
        <span class="current-path">{{ currentFileLabel }}</span>
      </div>
      <div
        v-if="syncing"
        class="panel-hint"
      >
        {{ hint || '后台低负载串行执行中，切页或刷新页面不会中断任务' }}
      </div>
    </div>

    <div
      v-if="phase === 'done' && (indexSummary || thumbnailSummary || (summaryTags && summaryTags.length > 0))"
      class="summary-chips"
    >
      <NTag
        v-for="(tag, idx) in summaryTags ?? []"
        :key="idx"
        size="small"
        :bordered="false"
        :type="tag.type"
      >
        {{ tag.label }}
      </NTag>
      <NTag
        v-if="indexSummary"
        size="small"
        :bordered="false"
        type="info"
      >
        索引扫描 {{ indexSummary.scanned }} · 新增 {{ indexSummary.created }} · 更新
        {{ indexSummary.updated }} · 清理 {{ indexSummary.deleted }}
      </NTag>
      <NTag
        v-if="thumbnailSummary"
        size="small"
        :bordered="false"
        type="success"
      >
        缩略图共 {{ thumbnailSummary.total }} 张 · 新生成 {{ thumbnailSummary.generated }} · 已有跳过
        {{ thumbnailSummary.skipped }}
        <template v-if="thumbnailSummary.failed > 0">
          · 失败 {{ thumbnailSummary.failed }}
        </template>
      </NTag>
    </div>

    <div
      v-show="!collapsed && logs.length > 0"
      ref="logViewport"
      class="log-viewport"
    >
      <div
        v-for="item in logs"
        :key="item.id"
        class="log-line"
      >
        <span class="log-time">{{ item.time }}</span>
        <NTag
          size="tiny"
          :bordered="false"
          :type="phaseTagType(item.phase, item.action)"
          class="log-badge"
        >
          {{ item.phase === 'index' ? '索引' : item.phase === 'thumbnail' ? '缩略图' : item.phase === 'done' ? '完成' : '异常' }}
        </NTag>
        <span
          class="log-label"
          :title="item.label"
        >
          {{ item.label }}
        </span>
        <span
          v-if="item.detail"
          class="log-detail"
        >
          {{ item.detail }}
        </span>
      </div>
    </div>
  </NCard>
</template>

<style scoped>
.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}

.panel-title-group {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  flex-shrink: 0;
  background-color: var(--n-text-color-3);
}

.status-dot.is-running {
  background-color: var(--n-info-color);
  box-shadow: 0 0 0 3px rgba(32, 128, 240, 0.22);
  animation: sync-pulse 1.2s ease-in-out infinite;
}

.status-dot.is-done {
  background-color: var(--n-success-color);
}

.status-dot.is-error {
  background-color: var(--n-error-color);
}

@keyframes sync-pulse {
  0%,
  100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.45;
    transform: scale(1.25);
  }
}

.panel-title {
  font-size: 13px;
  font-weight: 600;
}

.panel-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.progress-area {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.current-file-line {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--n-text-color-2);
  overflow: hidden;
}

.current-prefix {
  flex-shrink: 0;
  color: var(--n-text-color-3);
}

.current-path {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.panel-hint {
  font-size: 11px;
  color: var(--n-text-color-3);
}

.summary-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
}

.log-viewport {
  margin-top: 10px;
  max-height: 152px;
  overflow-y: auto;
  border-radius: 6px;
  padding: 8px 10px;
  background-color: var(--n-action-color);
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.log-line {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  line-height: 1.5;
  min-width: 0;
}

.log-time {
  flex-shrink: 0;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  color: var(--n-text-color-3);
}

.log-badge {
  flex-shrink: 0;
}

.log-label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.log-detail {
  flex-shrink: 0;
  color: var(--n-text-color-3);
}
</style>
