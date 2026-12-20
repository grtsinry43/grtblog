import { computed, onUnmounted, ref, shallowRef } from 'vue'

import { streamSyncUploads } from '../api'

import type { SyncStreamEvent, UploadBackfillThumbnailsResponse } from '../api'
import type { SyncLogItem } from '../model/compress'
import type { UploadSyncResponse } from '@/services/uploads'

export interface UseSyncStreamOptions {
  message: {
    error: (m: string) => void
    success: (m: string) => void
  }
  onFinished: () => Promise<void> | void
}

const MAX_LOG_ITEMS = 60

function nowTimeString(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export function useSyncStream(options: UseSyncStreamOptions) {
  const { message, onFinished } = options

  const syncing = shallowRef(false)
  const panelVisible = shallowRef(false)
  const collapsed = shallowRef(false)
  const phase = shallowRef<'idle' | 'index' | 'thumbnail' | 'done' | 'error'>('idle')
  const current = shallowRef(0)
  const total = shallowRef(0)
  const currentFileLabel = shallowRef('')
  const errorMessage = shallowRef('')
  const logs = ref<SyncLogItem[]>([])
  const processingFileIds = ref<number[]>([])
  const indexSummary = ref<UploadSyncResponse | null>(null)
  const thumbnailSummary = ref<UploadBackfillThumbnailsResponse | null>(null)

  let nextLogId = 1
  let abortController: AbortController | null = null

  const progressPercent = computed(() => {
    if (phase.value === 'done') return 100
    if (total.value <= 0) return phase.value === 'index' ? 5 : 0
    const ratio = Math.min(1, current.value / total.value)
    // 阶段 1（索引同步）占 0~45%，阶段 2（缩略图补全）占 45~99%
    if (phase.value === 'index') {
      return Math.max(5, Math.round(ratio * 45))
    }
    if (phase.value === 'thumbnail') {
      return Math.min(99, 45 + Math.round(ratio * 54))
    }
    return 0
  })

  const phaseTitle = computed(() => {
    switch (phase.value) {
      case 'index':
        return '阶段 1/2 · 同步磁盘索引'
      case 'thumbnail':
        return '阶段 2/2 · 补全缺失缩略图'
      case 'done':
        return '索引同步与缩略图补全已完成'
      case 'error':
        return '同步过程发生错误'
      default:
        return '准备中'
    }
  })

  function appendLog(item: Omit<SyncLogItem, 'id' | 'time'>) {
    logs.value.push({
      id: nextLogId++,
      time: nowTimeString(),
      ...item,
    })
    if (logs.value.length > MAX_LOG_ITEMS) {
      logs.value.splice(0, logs.value.length - MAX_LOG_ITEMS)
    }
  }

  function addProcessingId(id?: number) {
    if (!id) return
    if (!processingFileIds.value.includes(id)) {
      processingFileIds.value = [...processingFileIds.value, id]
    }
  }

  function removeProcessingId(id?: number) {
    if (!id) return
    if (processingFileIds.value.includes(id)) {
      processingFileIds.value = processingFileIds.value.filter((item) => item !== id)
    }
  }

  function handleStreamEvent(ev: SyncStreamEvent) {
    phase.value = ev.phase
    current.value = ev.current
    total.value = ev.total

    const targetLabel = ev.path || ev.name || ''
    if (targetLabel) {
      currentFileLabel.value = targetLabel
    } else if (ev.message) {
      currentFileLabel.value = ev.message
    }

    if (ev.phase === 'index') {
      const actionMap: Record<string, string> = {
        scanning: '扫描目录',
        created: '新增索引',
        updated: '更新索引',
        deleted: '清理失效索引',
        unchanged: '索引已一致',
      }
      const actionLabel = actionMap[ev.action ?? ''] ?? '同步索引'
      appendLog({
        phase: 'index',
        action: ev.action ?? 'index',
        label: targetLabel || ev.message || '正在扫描上传目录...',
        detail: ev.total > 0 ? `${actionLabel} (${ev.current}/${ev.total})` : actionLabel,
      })
      return
    }

    if (ev.phase === 'thumbnail') {
      if (ev.action === 'processing') {
        addProcessingId(ev.fileId)
        appendLog({
          phase: 'thumbnail',
          action: 'processing',
          label: targetLabel,
          detail: `生成缩略图 (${ev.current}/${ev.total})`,
        })
      } else {
        removeProcessingId(ev.fileId)
        const actionLabel =
          ev.action === 'generated'
            ? '缩略图已生成'
            : ev.action === 'failed'
              ? ev.message || '生成失败'
              : '已有缩略图，跳过'
        appendLog({
          phase: 'thumbnail',
          action: ev.action ?? 'skipped',
          label: targetLabel,
          detail: `${actionLabel} (${ev.current}/${ev.total})`,
        })
      }
      return
    }

    if (ev.phase === 'done') {
      processingFileIds.value = []
      indexSummary.value = ev.index ?? null
      thumbnailSummary.value = ev.thumbnails ?? null
      currentFileLabel.value = ev.message || '全部处理完成'
      appendLog({
        phase: 'done',
        action: 'done',
        label: '同步完成',
        detail: ev.index
          ? `扫描 ${ev.index.scanned} · 新增 ${ev.index.created} · 更新 ${ev.index.updated} · 清理 ${ev.index.deleted}${ev.thumbnails ? ` · 新生成缩略图 ${ev.thumbnails.generated}` : ''}`
          : undefined,
      })
      return
    }

    if (ev.phase === 'error') {
      processingFileIds.value = []
      errorMessage.value = ev.message || '同步失败'
      appendLog({
        phase: 'error',
        action: 'error',
        label: '发生错误',
        detail: errorMessage.value,
      })
    }
  }

  async function startSync() {
    if (syncing.value) {
      panelVisible.value = true
      collapsed.value = false
      return
    }

    syncing.value = true
    panelVisible.value = true
    collapsed.value = false
    phase.value = 'index'
    current.value = 0
    total.value = 0
    currentFileLabel.value = '正在连接流式同步服务...'
    errorMessage.value = ''
    logs.value = []
    processingFileIds.value = []
    indexSummary.value = null
    thumbnailSummary.value = null

    abortController = new AbortController()

    try {
      let doneEvent: SyncStreamEvent | null = null
      let streamErrorMsg = ''
      await streamSyncUploads((ev) => {
        handleStreamEvent(ev)
        if (ev.phase === 'done') {
          doneEvent = ev
        } else if (ev.phase === 'error') {
          streamErrorMsg = ev.message || '同步索引失败'
        }
      }, abortController.signal)

      if (doneEvent) {
        const finalDone = doneEvent as SyncStreamEvent
        const idx = finalDone.index
        const th = finalDone.thumbnails
        message.success(
          `同步完成${idx ? `：新增 ${idx.created}、更新 ${idx.updated}、清理 ${idx.deleted}` : ''}${th ? `，新生成缩略图 ${th.generated} 张` : ''}`,
        )
      } else if (streamErrorMsg) {
        message.error(streamErrorMsg)
      }
      await onFinished()
    } catch (error) {
      if ((error as { name?: string })?.name !== 'AbortError') {
        phase.value = 'error'
        errorMessage.value = error instanceof Error ? error.message : '同步索引失败'
        appendLog({
          phase: 'error',
          action: 'error',
          label: '连接中断',
          detail: errorMessage.value,
        })
        message.error(errorMessage.value)
      }
    } finally {
      syncing.value = false
      processingFileIds.value = []
      abortController = null
    }
  }

  function closePanel() {
    if (syncing.value) return
    panelVisible.value = false
  }

  function toggleCollapsed() {
    collapsed.value = !collapsed.value
  }

  onUnmounted(() => {
    abortController?.abort()
  })

  return {
    syncing,
    panelVisible,
    collapsed,
    phase,
    phaseTitle,
    current,
    total,
    progressPercent,
    currentFileLabel,
    errorMessage,
    logs,
    processingFileIds,
    indexSummary,
    thumbnailSummary,
    startSync,
    closePanel,
    toggleCollapsed,
  }
}
