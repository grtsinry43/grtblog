<script setup lang="ts">
import {
  NAlert,
  NButton,
  NImage,
  NInputNumber,
  NModal,
  NProgress,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
} from 'naive-ui'
import { computed, shallowRef } from 'vue'

import { formatFileSize } from '@/utils/format'

import {
  describeQualityGrade,
  formatDimensions,
  formatSsimPercent,
  TARGET_SIZE_PRESETS,
} from '../model/compress'

import ImageCompareSlider from './ImageCompareSlider.vue'

import type { UploadCompressPreviewResponse, UploadCompressResponse } from '../api'
import type { CompressTaskItem } from '../model/compress'

const props = defineProps<{
  visible: boolean
  isSingleMode: boolean
  singleTarget: CompressTaskItem | null
  targetSizeKb: number
  convertToWebp: boolean
  running: boolean
  previewLoading: boolean
  previewData: UploadCompressPreviewResponse | null
  previewBlobUrl: string
  previewError: string
  singleAppliedResult: UploadCompressResponse | null
  hasFinished: boolean
  completedCount: number
  progressPercent: number
  totalSavedBytes: number
  totalReplacedReferences: number
  tasks: CompressTaskItem[]
  batchPhaseTitle?: string
  batchCancelling?: boolean
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
  'update:targetSizeKb': [value: number]
  'update:convertToWebp': [value: boolean]
  preview: []
  confirmSingle: []
  startBatch: []
  cancelBatch: []
  close: []
}>()

const expandedTaskId = shallowRef<number | null>(null)

const modalTitle = computed(() => {
  if (props.isSingleMode && props.singleTarget) {
    return `图片压缩对比 · ${props.singleTarget.name}`
  }
  return `批量压缩图片（${props.tasks.length} 张）`
})

const modalStyle = computed(() =>
  props.isSingleMode ? 'width: 780px; max-width: 95vw' : 'width: 680px; max-width: 94vw',
)

const busy = computed(() => props.running || props.previewLoading)
const showBatchProgress = computed(() => !props.isSingleMode && (props.running || props.completedCount > 0))

const singleQualityGrade = computed(() => {
  const data = props.singleAppliedResult ?? props.previewData
  if (!data || data.skipped) return null
  return describeQualityGrade(data.lossless, data.ssim, data.psnr)
})

const singleSavedPercent = computed(() => {
  const data = props.singleAppliedResult ?? props.previewData
  if (!data || !data.originalSize || data.savedBytes <= 0) return 0
  return Math.round((data.savedBytes / data.originalSize) * 100)
})

const singleResized = computed(() => {
  const data = props.singleAppliedResult ?? props.previewData
  if (!data || !data.originalWidth || !data.compressedWidth) return false
  return data.originalWidth !== data.compressedWidth || data.originalHeight !== data.compressedHeight
})

function statusTagType(status: CompressTaskItem['status']) {
  switch (status) {
    case 'done':
      return 'success'
    case 'skipped':
      return 'warning'
    case 'error':
      return 'error'
    case 'running':
      return 'info'
    case 'cancelled':
      return 'default'
    default:
      return 'default'
  }
}

function statusLabel(status: CompressTaskItem['status']) {
  switch (status) {
    case 'done':
      return '已替换'
    case 'skipped':
      return '已跳过'
    case 'error':
      return '失败'
    case 'running':
      return '压缩中'
    case 'cancelled':
      return '已取消'
    default:
      return '待处理'
  }
}

function formatSavedRatio(task: CompressTaskItem): string {
  if (!task.originalSize || !task.savedBytes || task.savedBytes <= 0) return ''
  const pct = Math.round((task.savedBytes / task.originalSize) * 100)
  return `-${pct}%`
}

function toggleTaskPreview(taskId: number) {
  expandedTaskId.value = expandedTaskId.value === taskId ? null : taskId
}
</script>

<template>
  <NModal
    :show="visible"
    preset="card"
    :title="modalTitle"
    :mask-closable="isSingleMode ? !busy : true"
    :closable="isSingleMode ? !busy : true"
    :style="modalStyle"
    @update:show="emit('update:visible', $event)"
  >
    <div class="compress-modal-body">
      <div class="config-block">
        <div class="config-row">
          <span class="config-label">目标体积上限</span>
          <div class="config-control">
            <NSpace size="small">
              <NButton
                v-for="preset in TARGET_SIZE_PRESETS"
                :key="preset.value"
                size="small"
                :type="targetSizeKb === preset.value ? 'primary' : 'default'"
                :secondary="targetSizeKb !== preset.value"
                :disabled="busy || Boolean(singleAppliedResult)"
                @click="emit('update:targetSizeKb', preset.value)"
              >
                {{ preset.label }}
              </NButton>
            </NSpace>
            <div class="custom-size-input">
              <NInputNumber
                :value="targetSizeKb"
                :min="10"
                :max="20480"
                :step="50"
                size="small"
                :disabled="busy || Boolean(singleAppliedResult)"
                @update:value="(v) => v && emit('update:targetSizeKb', v)"
              >
                <template #suffix>KB</template>
              </NInputNumber>
            </div>
          </div>
        </div>

        <div class="config-row">
          <span class="config-label">转为 WebP</span>
          <div class="config-switch-row">
            <NSwitch
              :value="convertToWebp"
              :disabled="busy || Boolean(singleAppliedResult)"
              @update:value="emit('update:convertToWebp', $event)"
            />
            <span class="config-hint">
              推荐开启：无损优先，超限时平滑降质为 .webp 并自动替换文章/手记/相册/站点配置引用及重渲染快照
            </span>
          </div>
        </div>
      </div>

      <!-- 单张模式：试压预览 + 左右分屏对比 + 客观清晰度指标 -->
      <template v-if="isSingleMode && singleTarget">
        <NAlert
          v-if="singleAppliedResult"
          type="success"
          :bordered="false"
        >
          已替换原图并重建缩略图（节省 {{ formatFileSize(singleAppliedResult.savedBytes) }}
          <template v-if="singleAppliedResult.replacedReferences > 0">
            ，同步更新 {{ singleAppliedResult.replacedReferences }} 处引用
          </template>
          ）。
        </NAlert>

        <NAlert
          v-else-if="previewError"
          type="error"
          :bordered="false"
        >
          {{ previewError }}
        </NAlert>

        <NAlert
          v-else-if="previewData?.skipped"
          type="warning"
          :bordered="false"
        >
          {{ previewData.skipReason || '压缩后体积未小于原图，建议保留原图或调小目标体积后重试。' }}
        </NAlert>

        <div
          v-if="previewLoading"
          class="preview-loading-box"
        >
          <NSpin size="medium" />
          <span class="preview-loading-text">正在试压编码并计算 SSIM / PSNR 清晰度指标...</span>
        </div>

        <template v-else-if="previewData && !previewData.skipped">
          <div class="metrics-grid">
            <div class="metric-card">
              <div class="metric-label">体积变化</div>
              <div class="metric-value">
                {{ formatFileSize(previewData.originalSize) }} →
                {{ formatFileSize(previewData.compressedSize) }}
              </div>
              <div class="metric-sub is-good">节省 {{ singleSavedPercent }}%</div>
            </div>

            <div class="metric-card">
              <div class="metric-label">分辨率</div>
              <div class="metric-value">
                {{ formatDimensions(previewData.compressedWidth, previewData.compressedHeight) }}
              </div>
              <div
                class="metric-sub"
                :class="{ 'is-warn': singleResized, 'is-good': !singleResized }"
              >
                {{
                  singleResized
                    ? `原图 ${formatDimensions(previewData.originalWidth, previewData.originalHeight)}`
                    : '尺寸无缩放'
                }}
              </div>
            </div>

            <div class="metric-card">
              <div class="metric-label">编码模式</div>
              <div class="metric-value">
                {{
                  previewData.lossless
                    ? '无损压缩'
                    : previewData.quality
                      ? `有损 Q${previewData.quality}`
                      : '标准压缩'
                }}
              </div>
              <div class="metric-sub">
                {{ (previewData.format || 'webp').toUpperCase() }}
                {{ previewData.reachedTarget ? '· 已达标' : '· 已压至最优' }}
              </div>
            </div>

            <div class="metric-card">
              <div class="metric-label">清晰度保持 (SSIM)</div>
              <div class="metric-value-row">
                <span class="metric-value">{{ formatSsimPercent(previewData.ssim) }}</span>
                <NTag
                  v-if="singleQualityGrade"
                  size="tiny"
                  :bordered="false"
                  :type="singleQualityGrade.type"
                >
                  {{ singleQualityGrade.label }}
                </NTag>
              </div>
              <div class="metric-sub">
                PSNR：{{ previewData.lossless ? '∞ (无损)' : `${previewData.psnr ?? '-'} dB` }}
              </div>
            </div>
          </div>

          <ImageCompareSlider
            v-if="previewBlobUrl"
            :original-src="previewData.originalUrl"
            :compressed-src="previewBlobUrl"
            :original-label="formatFileSize(previewData.originalSize)"
            :compressed-label="formatFileSize(previewData.compressedSize)"
          />
        </template>

        <div
          v-else-if="!previewData && !previewError"
          class="preview-empty-hint"
        >
          <span>当前原图大小：<strong>{{ formatFileSize(singleTarget.originalSize) }}</strong></span>
          <span>点击下方「生成试压预览」，先直观对比画质与清晰度损失，满意后再确认替换原图。</span>
        </div>
      </template>

      <!-- 批量模式：后台低负载串行队列 + 轮询进度 + 展开成图预览 -->
      <template v-else>
        <NAlert
          v-if="running"
          type="info"
          :bordered="false"
        >
          后台低负载慢速执行中（图间自动冷却并释放内存，避免占满小内存服务器）。你可以放心关闭弹窗、切换页面或稍后刷新继续查看进度。
        </NAlert>

        <div
          v-if="showBatchProgress"
          class="progress-block"
        >
          <div class="progress-header">
            <span>{{ batchPhaseTitle || '进度' }}：{{ completedCount }} / {{ tasks.length }}</span>
            <span class="progress-summary">
              累计节省 {{ formatFileSize(totalSavedBytes) }}
              <template v-if="totalReplacedReferences > 0">
                · 更新 {{ totalReplacedReferences }} 处引用
              </template>
            </span>
          </div>
          <NProgress
            type="line"
            :percentage="progressPercent"
            :processing="running"
            :status="hasFinished ? 'success' : 'info'"
          />
        </div>

        <div class="task-list">
          <div
            v-for="task in tasks"
            :key="task.id"
            class="task-item"
          >
            <div class="task-main">
              <span
                class="task-name"
                :title="task.name"
              >
                {{ task.name }}
              </span>
              <div class="task-tags">
                <NTag
                  size="tiny"
                  :bordered="false"
                  :type="statusTagType(task.status)"
                >
                  {{ statusLabel(task.status) }}
                </NTag>
                <NTag
                  v-if="task.status === 'done'"
                  size="tiny"
                  :bordered="false"
                  :type="
                    task.lossless || task.ssim !== undefined || task.psnr !== undefined
                      ? describeQualityGrade(task.lossless, task.ssim, task.psnr).type
                      : 'success'
                  "
                >
                  {{
                    task.lossless
                      ? '无损'
                      : task.ssim !== undefined
                        ? `SSIM ${formatSsimPercent(task.ssim)}${task.quality ? ` · Q${task.quality}` : ''}`
                        : task.quality
                          ? `WebP Q${task.quality}`
                          : '已压缩'
                  }}
                </NTag>
                <NTag
                  v-if="task.status === 'done' && task.replacedReferences && task.replacedReferences > 0"
                  size="tiny"
                  :bordered="false"
                  type="info"
                >
                  替换 {{ task.replacedReferences }} 处引用
                </NTag>
                <NButton
                  v-if="task.status === 'done' && task.resultPublicUrl"
                  size="tiny"
                  quaternary
                  type="primary"
                  @click="toggleTaskPreview(task.id)"
                >
                  {{ expandedTaskId === task.id ? '收起成图' : '查看成图' }}
                </NButton>
              </div>
            </div>
            <div class="task-meta">
              <span v-if="task.status === 'done' && task.compressedSize !== undefined">
                {{ formatFileSize(task.originalSize) }} → {{ formatFileSize(task.compressedSize) }}
                <span class="saved-ratio">{{ formatSavedRatio(task) }}</span>
                <template v-if="task.originalWidth && task.compressedWidth">
                  · {{ formatDimensions(task.originalWidth, task.originalHeight) }}
                  <template
                    v-if="
                      task.originalWidth !== task.compressedWidth ||
                      task.originalHeight !== task.compressedHeight
                    "
                  >
                    → {{ formatDimensions(task.compressedWidth, task.compressedHeight) }}
                  </template>
                </template>
              </span>
              <span v-else>{{ formatFileSize(task.originalSize) }}</span>
            </div>
            <div
              v-if="task.message"
              class="task-message"
            >
              {{ task.message }}
            </div>
            <div
              v-if="expandedTaskId === task.id && task.resultPublicUrl"
              class="batch-preview-box"
            >
              <NImage
                :src="task.resultPublicUrl"
                width="100%"
                object-fit="contain"
                class="batch-preview-img"
              />
            </div>
          </div>
        </div>
      </template>
    </div>

    <template #footer>
      <div class="modal-footer">
        <NButton
          :disabled="isSingleMode ? busy : false"
          @click="emit('close')"
        >
          {{
            singleAppliedResult || hasFinished
              ? '关闭'
              : !isSingleMode && running
                ? '后台继续'
                : '取消'
          }}
        </NButton>

        <template v-if="isSingleMode">
          <NButton
            v-if="!singleAppliedResult"
            :type="previewData ? 'default' : 'primary'"
            :secondary="Boolean(previewData)"
            :loading="previewLoading"
            :disabled="running"
            @click="emit('preview')"
          >
            {{ previewData ? '按当前参数重压预览' : '生成试压预览' }}
          </NButton>
          <NButton
            v-if="previewData && !previewData.skipped && !singleAppliedResult"
            type="primary"
            :loading="running"
            :disabled="previewLoading"
            @click="emit('confirmSingle')"
          >
            确认替换原图
          </NButton>
        </template>

        <template v-else>
          <NButton
            v-if="running"
            type="warning"
            secondary
            :loading="batchCancelling"
            @click="emit('cancelBatch')"
          >
            取消任务
          </NButton>
          <NButton
            v-else-if="!hasFinished"
            type="primary"
            @click="emit('startBatch')"
          >
            提交后台批量压缩
          </NButton>
        </template>
      </div>
    </template>
  </NModal>
</template>

<style scoped>
.compress-modal-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.config-block {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.config-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.config-label {
  width: 96px;
  flex-shrink: 0;
  padding-top: 4px;
  font-size: 13px;
  color: var(--n-text-color-2);
}

.config-control {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  flex: 1;
}

.custom-size-input {
  width: 140px;
}

.config-switch-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: 1;
}

.config-hint {
  font-size: 12px;
  color: var(--n-text-color-3);
  line-height: 1.5;
}

.preview-loading-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 200px;
  border-radius: 8px;
  background-color: var(--n-action-color);
}

.preview-loading-text {
  font-size: 13px;
  color: var(--n-text-color-2);
}

.preview-empty-hint {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 20px 16px;
  border-radius: 8px;
  border: 1px dashed var(--n-border-color);
  font-size: 13px;
  color: var(--n-text-color-2);
}

.metrics-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.metric-card {
  padding: 10px 12px;
  border-radius: 8px;
  background-color: var(--n-action-color);
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.metric-label {
  font-size: 11px;
  color: var(--n-text-color-3);
}

.metric-value-row {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.metric-value {
  font-size: 14px;
  font-weight: 600;
}

.metric-sub {
  font-size: 12px;
  color: var(--n-text-color-3);
}

.metric-sub.is-good {
  color: var(--n-success-color);
  font-weight: 500;
}

.metric-sub.is-warn {
  color: var(--n-warning-color);
  font-weight: 500;
}

.progress-block {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.progress-header {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--n-text-color-2);
}

.progress-summary {
  color: var(--n-success-color);
  font-weight: 500;
}

.task-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 320px;
  overflow-y: auto;
  padding-right: 4px;
}

.task-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 8px 10px;
  border-radius: 6px;
  background-color: var(--n-action-color);
}

.task-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.task-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  font-weight: 500;
}

.task-tags {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.task-meta {
  font-size: 12px;
  color: var(--n-text-color-3);
}

.saved-ratio {
  margin-left: 6px;
  color: var(--n-success-color);
  font-weight: 500;
}

.task-message {
  font-size: 12px;
  color: var(--n-text-color-3);
}

.batch-preview-box {
  margin-top: 6px;
  padding: 8px;
  border-radius: 6px;
  background-color: rgba(0, 0, 0, 0.14);
  max-height: 220px;
  overflow: hidden;
  display: flex;
  justify-content: center;
}

.batch-preview-img {
  max-height: 200px;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

@media (max-width: 720px) {
  .metrics-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
