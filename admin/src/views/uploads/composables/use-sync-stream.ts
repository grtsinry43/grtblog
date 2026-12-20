import { computed, onUnmounted, ref, shallowRef } from 'vue'

import { cancelUploadJob, getUploadJob, isActiveMediaJob, startSyncJob } from '../api'

import type { MediaJobSnapshot, UploadBackfillThumbnailsResponse } from '../api'
import type { SyncLogItem } from '../model/compress'
import type { UploadSyncResponse } from '@/services/uploads'

export interface UseSyncStreamOptions {
  message: {
    error: (m: string) => void
    success: (m: string) => void
    warning?: (m: string) => void
  }
  onFinished: () => Promise<void> | void
}

const POLL_INTERVAL_MS = 2000

export function useSyncStream(options: UseSyncStreamOptions) {
  const { message, onFinished } = options

  const jobId = shallowRef('')
  const syncing = shallowRef(false)
  const cancelling = shallowRef(false)
  const panelVisible = shallowRef(false)
  const collapsed = shallowRef(false)
  const phase = shallowRef<'idle' | 'index' | 'thumbnail' | 'done' | 'error'>('idle')
  const phaseTitleText = shallowRef('准备中')
  const current = shallowRef(0)
  const total = shallowRef(0)
  const currentFileLabel = shallowRef('')
  const errorMessage = shallowRef('')
  const logs = ref<SyncLogItem[]>([])
  const processingFileIds = ref<number[]>([])
  const indexSummary = ref<UploadSyncResponse | null>(null)
  const thumbnailSummary = ref<UploadBackfillThumbnailsResponse | null>(null)

  let pollTimer: ReturnType<typeof setTimeout> | null = null
  let unmounted = false

  const progressPercent = computed(() => {
    if (phase.value === 'done') return 100
    if (total.value <= 0) return syncing.value ? 8 : 0
    const ratio = Math.min(1, current.value / total.value)
    if (phase.value === 'index') {
      return Math.max(5, Math.round(ratio * 45))
    }
    if (phase.value === 'thumbnail') {
      return Math.min(99, 45 + Math.round(ratio * 54))
    }
    return 0
  })

  const phaseTitle = computed(() => phaseTitleText.value)

  function clearPollTimer() {
    if (pollTimer !== null) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
  }

  function mapPhase(job: MediaJobSnapshot): 'idle' | 'index' | 'thumbnail' | 'done' | 'error' {
    if (job.status === 'completed') return 'done'
    if (job.status === 'failed' || job.status === 'cancelled') return 'error'
    if (job.phase === 'thumbnail') return 'thumbnail'
    return 'index'
  }

  function applySnapshot(job: MediaJobSnapshot, notifyOnTerminal: boolean) {
    jobId.value = job.id
    panelVisible.value = true
    const active = isActiveMediaJob(job.status)
    syncing.value = active
    phase.value = mapPhase(job)
    phaseTitleText.value = job.phaseTitle || (active ? '后台同步进行中' : '同步完成')
    current.value = job.current
    total.value = job.total
    currentFileLabel.value = job.currentItem || job.message || ''
    errorMessage.value = job.error || ''
    processingFileIds.value = active ? [...(job.processingIds ?? [])] : []
    indexSummary.value = job.indexSummary ?? null
    thumbnailSummary.value = job.thumbnailSummary ?? null
    logs.value = (job.logs ?? []).map((item, idx) => ({
      id: idx + 1,
      time: item.time,
      phase:
        item.action === 'error' || item.action === 'failed' || item.action === 'cancelled'
          ? 'error'
          : item.action === 'done'
            ? 'done'
            : item.action === 'generated' || item.action === 'processing'
              ? 'thumbnail'
              : 'index',
      action: item.action,
      label: item.message,
    }))

    if (!active) {
      cancelling.value = false
      clearPollTimer()
      if (notifyOnTerminal) {
        if (job.status === 'completed') {
          const idx = job.indexSummary
          const th = job.thumbnailSummary
          message.success(
            `同步完成${idx ? `：新增 ${idx.created}、更新 ${idx.updated}、清理 ${idx.deleted}` : ''}${th ? `，新生成缩略图 ${th.generated} 张` : ''}`,
          )
        } else if (job.status === 'cancelled') {
          ;(message.warning ?? message.error)(job.message || '同步任务已取消')
        } else {
          message.error(job.error || job.message || '同步索引失败')
        }
        void onFinished()
      }
    }
  }

  function schedulePoll(id: string) {
    clearPollTimer()
    if (unmounted) return
    pollTimer = setTimeout(async () => {
      if (unmounted || jobId.value !== id) return
      try {
        const latest = await getUploadJob(id)
        applySnapshot(latest, true)
        if (isActiveMediaJob(latest.status)) {
          schedulePoll(id)
        }
      } catch {
        if (!unmounted && syncing.value && jobId.value === id) {
          schedulePoll(id)
        }
      }
    }, POLL_INTERVAL_MS)
  }

  function resumeJob(job: MediaJobSnapshot) {
    applySnapshot(job, false)
    if (isActiveMediaJob(job.status)) {
      schedulePoll(job.id)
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
    errorMessage.value = ''

    try {
      const job = await startSyncJob()
      applySnapshot(job, true)
      if (isActiveMediaJob(job.status)) {
        schedulePoll(job.id)
      }
    } catch (error) {
      syncing.value = false
      phase.value = 'error'
      errorMessage.value = error instanceof Error ? error.message : '提交同步任务失败'
      message.error(errorMessage.value)
    }
  }

  async function cancelSync() {
    const id = jobId.value
    if (!id || !syncing.value || cancelling.value) return
    cancelling.value = true
    try {
      const updated = await cancelUploadJob(id)
      applySnapshot(updated, true)
      if (isActiveMediaJob(updated.status)) {
        schedulePoll(id)
      }
    } catch (error) {
      cancelling.value = false
      message.error(error instanceof Error ? error.message : '取消同步任务失败')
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
    unmounted = true
    clearPollTimer()
  })

  return {
    syncing,
    cancelling,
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
    cancelSync,
    resumeJob,
    closePanel,
    toggleCollapsed,
  }
}
