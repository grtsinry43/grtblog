import { computed, onUnmounted, ref, shallowRef } from 'vue'

import {
  cancelUploadJob,
  getUploadJob,
  isActiveMediaJob,
  startExtInfoBackfillJob,
} from '../api'

import type { ExtInfoBackfillSummary, MediaJobSnapshot } from '../api'
import type { SyncLogItem } from '../model/compress'

export interface UseExtInfoBackfillOptions {
  message: {
    error: (m: string) => void
    success: (m: string) => void
    warning?: (m: string) => void
  }
  onFinished?: () => Promise<void> | void
}

const POLL_INTERVAL_MS = 2000

export function useExtInfoBackfill(options: UseExtInfoBackfillOptions) {
  const { message, onFinished } = options

  const jobId = shallowRef('')
  const running = shallowRef(false)
  const cancelling = shallowRef(false)
  const panelVisible = shallowRef(false)
  const collapsed = shallowRef(false)
  const phase = shallowRef<'idle' | 'index' | 'thumbnail' | 'done' | 'error'>('idle')
  const phaseTitleText = shallowRef('补全文章 / 手记 / 页面图片优化信息')
  const current = shallowRef(0)
  const total = shallowRef(0)
  const currentFileLabel = shallowRef('')
  const logs = ref<SyncLogItem[]>([])
  const summary = ref<ExtInfoBackfillSummary | null>(null)

  let pollTimer: ReturnType<typeof setTimeout> | null = null
  let unmounted = false

  const progressPercent = computed(() => {
    if (phase.value === 'done') return 100
    if (total.value <= 0) return running.value ? 8 : 0
    return Math.min(99, Math.round((current.value / total.value) * 100))
  })

  const phaseTitle = computed(() => phaseTitleText.value)

  const summaryTags = computed(() => {
    if (!summary.value) return []
    const s = summary.value
    const tags: Array<{ label: string; type: 'info' | 'success' | 'warning' | 'error' }> = [
      {
        label: `共扫描 ${s.totalContents} 篇 · 更新 ${s.updatedContents} 篇 · 跳过 ${s.skippedContents} 篇`,
        type: 'info',
      },
      {
        label: `补全 ${s.enrichedImages} 张图片（尺寸 / 主色调 / 缩略图）`,
        type: 'success',
      },
    ]
    if (s.failedContents > 0) {
      tags.push({ label: `失败 ${s.failedContents} 篇`, type: 'error' })
    }
    return tags
  })

  function clearPollTimer() {
    if (pollTimer !== null) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
  }

  function applySnapshot(job: MediaJobSnapshot, notifyOnTerminal: boolean) {
    jobId.value = job.id
    panelVisible.value = true
    const active = isActiveMediaJob(job.status)
    running.value = active
    phase.value =
      job.status === 'completed'
        ? 'done'
        : job.status === 'failed' || job.status === 'cancelled'
          ? 'error'
          : job.phase === 'processing'
            ? 'thumbnail'
            : 'index'
    phaseTitleText.value = job.phaseTitle || '补全历史图片优化信息'
    current.value = job.current
    total.value = job.total
    currentFileLabel.value = job.currentItem || job.message || ''
    summary.value = job.extInfoSummary ?? null
    logs.value = (job.logs ?? []).map((item, idx) => ({
      id: idx + 1,
      time: item.time,
      phase:
        item.action === 'error' || item.action === 'failed' || item.action === 'cancelled'
          ? 'error'
          : item.action === 'done'
            ? 'done'
            : item.action === 'updated'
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
          const s = job.extInfoSummary
          message.success(
            s
              ? `图片元信息补全完成：更新 ${s.updatedContents} 篇内容，补全 ${s.enrichedImages} 张图片`
              : '图片元信息补全完成',
          )
        } else if (job.status === 'cancelled') {
          ;(message.warning ?? message.error)(job.message || '补全任务已取消')
        } else {
          message.error(job.error || job.message || '补全图片元信息失败')
        }
        void onFinished?.()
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
        if (!unmounted && running.value && jobId.value === id) {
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

  async function startBackfill() {
    if (running.value) {
      panelVisible.value = true
      collapsed.value = false
      return
    }

    running.value = true
    panelVisible.value = true
    collapsed.value = false

    try {
      const job = await startExtInfoBackfillJob()
      applySnapshot(job, true)
      if (isActiveMediaJob(job.status)) {
        schedulePoll(job.id)
      }
    } catch (error) {
      running.value = false
      phase.value = 'error'
      const msg = error instanceof Error ? error.message : '提交补全任务失败'
      currentFileLabel.value = msg
      message.error(msg)
    }
  }

  async function cancelBackfill() {
    const id = jobId.value
    if (!id || !running.value || cancelling.value) return
    cancelling.value = true
    try {
      const updated = await cancelUploadJob(id)
      applySnapshot(updated, true)
      if (isActiveMediaJob(updated.status)) {
        schedulePoll(id)
      }
    } catch (error) {
      cancelling.value = false
      message.error(error instanceof Error ? error.message : '取消补全任务失败')
    }
  }

  function closePanel() {
    if (running.value) return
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
    running,
    cancelling,
    panelVisible,
    collapsed,
    phase,
    phaseTitle,
    current,
    total,
    progressPercent,
    currentFileLabel,
    logs,
    summaryTags,
    startBackfill,
    cancelBackfill,
    resumeJob,
    closePanel,
    toggleCollapsed,
  }
}
