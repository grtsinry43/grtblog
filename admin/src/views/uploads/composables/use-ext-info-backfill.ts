import { computed, onUnmounted, ref, shallowRef } from 'vue'

import { streamBackfillContentExtInfo } from '../api'

import type { ExtInfoBackfillEvent, ExtInfoBackfillSummary } from '../api'
import type { SyncLogItem } from '../model/compress'

export interface UseExtInfoBackfillOptions {
  message: {
    error: (m: string) => void
    success: (m: string) => void
  }
  onFinished?: () => Promise<void> | void
}

const MAX_LOG_ITEMS = 60

function nowTimeString(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

function kindLabel(kind?: string): string {
  switch (kind) {
    case 'article':
      return '文章'
    case 'moment':
      return '手记'
    case 'page':
      return '页面'
    default:
      return '内容'
  }
}

export function useExtInfoBackfill(options: UseExtInfoBackfillOptions) {
  const { message, onFinished } = options

  const running = shallowRef(false)
  const panelVisible = shallowRef(false)
  const collapsed = shallowRef(false)
  const phase = shallowRef<'idle' | 'index' | 'thumbnail' | 'done' | 'error'>('idle')
  const current = shallowRef(0)
  const total = shallowRef(0)
  const currentFileLabel = shallowRef('')
  const logs = ref<SyncLogItem[]>([])
  const summary = ref<ExtInfoBackfillSummary | null>(null)

  let nextLogId = 1
  let abortController: AbortController | null = null

  const progressPercent = computed(() => {
    if (phase.value === 'done') return 100
    if (total.value <= 0) return running.value ? 8 : 0
    return Math.min(99, Math.round((current.value / total.value) * 100))
  })

  const phaseTitle = computed(() => {
    switch (phase.value) {
      case 'done':
        return '历史内容图片优化信息补全完成'
      case 'error':
        return '图片优化信息补全发生错误'
      default:
        return '补全文章 / 手记 / 页面图片优化信息'
    }
  })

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

  function handleEvent(ev: ExtInfoBackfillEvent) {
    current.value = ev.current
    total.value = ev.total

    if (ev.phase === 'scanning') {
      phase.value = 'index'
      currentFileLabel.value = ev.message || '正在加载历史内容...'
      appendLog({
        phase: 'index',
        action: 'scanning',
        label: currentFileLabel.value,
      })
      return
    }

    if (ev.phase === 'processing') {
      phase.value = 'thumbnail'
      const label = `[${kindLabel(ev.kind)}] ${ev.title || `#${ev.id ?? ''}`}`
      currentFileLabel.value = label
      appendLog({
        phase: 'thumbnail',
        action: ev.action ?? 'updated',
        label,
        detail: ev.message ? `${ev.message} (${ev.current}/${ev.total})` : `${ev.current}/${ev.total}`,
      })
      return
    }

    if (ev.phase === 'done') {
      phase.value = 'done'
      summary.value = ev.summary ?? null
      currentFileLabel.value = ev.message || '全部补全完成'
      appendLog({
        phase: 'done',
        action: 'done',
        label: '补全完成',
        detail: ev.summary
          ? `扫描 ${ev.summary.totalContents} 篇 · 更新 ${ev.summary.updatedContents} 篇 · 补全 ${ev.summary.enrichedImages} 张图片`
          : undefined,
      })
      return
    }

    if (ev.phase === 'error') {
      phase.value = 'error'
      currentFileLabel.value = ev.message || '补全失败'
      appendLog({
        phase: 'error',
        action: 'error',
        label: '发生错误',
        detail: ev.message,
      })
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
    phase.value = 'index'
    current.value = 0
    total.value = 0
    currentFileLabel.value = '正在连接补全服务...'
    logs.value = []
    summary.value = null

    abortController = new AbortController()

    try {
      let doneEvent: ExtInfoBackfillEvent | null = null
      let errMsg = ''
      await streamBackfillContentExtInfo((ev) => {
        handleEvent(ev)
        if (ev.phase === 'done') doneEvent = ev
        if (ev.phase === 'error') errMsg = ev.message || '补全失败'
      }, abortController.signal)

      if (doneEvent) {
        const finalDone = doneEvent as ExtInfoBackfillEvent
        const s = finalDone.summary
        message.success(
          s
            ? `图片元信息补全完成：更新 ${s.updatedContents} 篇内容，补全 ${s.enrichedImages} 张图片`
            : '图片元信息补全完成',
        )
      } else if (errMsg) {
        message.error(errMsg)
      }
      await onFinished?.()
    } catch (error) {
      if ((error as { name?: string })?.name !== 'AbortError') {
        phase.value = 'error'
        const msg = error instanceof Error ? error.message : '补全图片元信息失败'
        currentFileLabel.value = msg
        appendLog({ phase: 'error', action: 'error', label: '连接中断', detail: msg })
        message.error(msg)
      }
    } finally {
      running.value = false
      abortController = null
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
    abortController?.abort()
  })

  return {
    running,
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
    closePanel,
    toggleCollapsed,
  }
}
