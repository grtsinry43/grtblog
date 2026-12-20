import { computed, onUnmounted, ref, shallowRef } from 'vue'

import {
  cancelUploadJob,
  compressUpload,
  fetchCompressPreviewBlobUrl,
  getUploadJob,
  isActiveMediaJob,
  previewCompressUpload,
  startCompressBatchJob,
} from '../api'
import { canCompressImageFile } from '../model/compress'

import type {
  MediaJobSnapshot,
  MediaJobStatus,
  UploadCompressPreviewResponse,
  UploadCompressResponse,
} from '../api'
import type { CompressTaskItem } from '../model/compress'
import type { UploadFileResponse } from '@/services/uploads'

export interface UseImageCompressOptions {
  message: {
    error: (m: string) => void
    success: (m: string) => void
    warning: (m: string) => void
  }
  onCompleted: () => Promise<void> | void
}

const POLL_INTERVAL_MS = 2000

export function useImageCompress(options: UseImageCompressOptions) {
  const { message, onCompleted } = options

  const modalVisible = shallowRef(false)
  const targetSizeKb = shallowRef(500)
  const convertToWebp = shallowRef(true)
  const running = shallowRef(false)
  const activeCompressId = shallowRef<number | null>(null)
  const tasks = ref<CompressTaskItem[]>([])

  // 后台批量任务状态
  const batchJobId = shallowRef('')
  const batchJobStatus = shallowRef<MediaJobStatus | null>(null)
  const batchPhaseTitle = shallowRef('')
  const batchCancelling = shallowRef(false)

  // 单张试压预览状态
  const previewLoading = shallowRef(false)
  const previewData = ref<UploadCompressPreviewResponse | null>(null)
  const previewBlobUrl = shallowRef('')
  const previewError = shallowRef('')
  const singleAppliedResult = ref<UploadCompressResponse | null>(null)

  let pollTimer: ReturnType<typeof setTimeout> | null = null
  let unmounted = false

  const isSingleMode = computed(() => tasks.value.length === 1 && !batchJobId.value)
  const singleTarget = computed(() => (isSingleMode.value ? tasks.value[0] : null))

  const completedCount = computed(
    () =>
      tasks.value.filter(
        (t) =>
          t.status === 'done' ||
          t.status === 'skipped' ||
          t.status === 'error' ||
          t.status === 'cancelled',
      ).length,
  )

  const progressPercent = computed(() => {
    if (tasks.value.length === 0) return 0
    return Math.round((completedCount.value / tasks.value.length) * 100)
  })

  const totalSavedBytes = computed(() =>
    tasks.value.reduce(
      (sum, item) => sum + (item.savedBytes && item.savedBytes > 0 ? item.savedBytes : 0),
      0,
    ),
  )

  const totalReplacedReferences = computed(() =>
    tasks.value.reduce((sum, item) => sum + (item.replacedReferences ?? 0), 0),
  )

  const hasFinished = computed(
    () =>
      tasks.value.length > 0 &&
      !running.value &&
      completedCount.value === tasks.value.length,
  )

  function clearPollTimer() {
    if (pollTimer !== null) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
  }

  function revokePreviewBlob() {
    if (previewBlobUrl.value) {
      URL.revokeObjectURL(previewBlobUrl.value)
      previewBlobUrl.value = ''
    }
  }

  function resetPreviewState() {
    revokePreviewBlob()
    previewData.value = null
    previewError.value = ''
    singleAppliedResult.value = null
  }

  function applyJobSnapshot(job: MediaJobSnapshot, notifyOnTerminal: boolean) {
    batchJobId.value = job.id
    batchJobStatus.value = job.status
    batchPhaseTitle.value = job.phaseTitle || job.message || ''
    if (job.targetSizeKb) {
      targetSizeKb.value = job.targetSizeKb
    }
    if (job.convertToWebp !== undefined) {
      convertToWebp.value = job.convertToWebp
    }
    if (job.items && job.items.length > 0) {
      const cacheBust = job.finishedAt ? Date.parse(job.finishedAt) || Date.now() : Date.now()
      tasks.value = job.items.map((item) => ({
        id: item.id,
        name: item.name,
        publicUrl: item.publicUrl,
        originalSize: item.originalSize,
        compressedSize: item.compressedSize,
        savedBytes: item.savedBytes,
        originalWidth: item.originalWidth,
        originalHeight: item.originalHeight,
        compressedWidth: item.compressedWidth,
        compressedHeight: item.compressedHeight,
        quality: item.quality,
        lossless: item.lossless,
        reachedTarget: item.reachedTarget,
        pathChanged: item.pathChanged,
        replacedReferences: item.replacedReferences,
        resultPublicUrl: item.resultPublicUrl ? `${item.resultPublicUrl}?t=${cacheBust}` : undefined,
        status: item.status,
        message: item.message,
      }))
    }

    const active = isActiveMediaJob(job.status)
    running.value = active
    activeCompressId.value =
      active && job.processingIds && job.processingIds.length > 0 ? job.processingIds[0] : null

    if (!active) {
      batchCancelling.value = false
      clearPollTimer()
      if (notifyOnTerminal) {
        const s = job.compressSummary
        if (job.status === 'cancelled') {
          message.warning(job.message || '批量压缩任务已取消')
        } else if (job.status === 'failed') {
          message.error(job.error || job.message || '批量压缩任务执行失败')
        } else if (s && s.done > 0) {
          message.success(
            `批量压缩完成：成功 ${s.done} 张${s.skipped > 0 ? `，跳过 ${s.skipped} 张` : ''}${s.failed > 0 ? `，失败 ${s.failed} 张` : ''}`,
          )
        } else if (s && s.failed > 0) {
          message.error(`压缩失败 ${s.failed} 张，请查看详情`)
        } else {
          message.warning(job.message || '均已是最优体积，已跳过')
        }
        void onCompleted()
      }
    }
  }

  function schedulePoll(jobId: string) {
    clearPollTimer()
    if (unmounted) return
    pollTimer = setTimeout(async () => {
      if (unmounted || batchJobId.value !== jobId) return
      try {
        const latest = await getUploadJob(jobId)
        applyJobSnapshot(latest, true)
        if (isActiveMediaJob(latest.status)) {
          schedulePoll(jobId)
        }
      } catch {
        // 短暂网络波动时继续低频重试，避免误判失败
        if (!unmounted && running.value && batchJobId.value === jobId) {
          schedulePoll(jobId)
        }
      }
    }, POLL_INTERVAL_MS)
  }

  function resumeBatchJob(job: MediaJobSnapshot) {
    applyJobSnapshot(job, false)
    if (isActiveMediaJob(job.status)) {
      schedulePoll(job.id)
    }
  }

  function openCompressModal(files: UploadFileResponse[]) {
    if (running.value) {
      modalVisible.value = true
      return
    }
    const candidates = files.filter(canCompressImageFile)
    if (candidates.length === 0) {
      message.warning('当前选中项中没有支持压缩的图片（暂不支持动图 GIF/SVG 或磁盘缺失文件）')
      return
    }
    clearPollTimer()
    batchJobId.value = ''
    batchJobStatus.value = null
    batchPhaseTitle.value = ''
    resetPreviewState()
    tasks.value = candidates.map((file) => ({
      id: file.id,
      name: file.name,
      publicUrl: file.publicUrl,
      originalSize: file.size,
      status: 'pending',
    }))
    modalVisible.value = true
  }

  function openBatchProgress() {
    if (tasks.value.length > 0) {
      modalVisible.value = true
    }
  }

  function closeModal() {
    // 单张试压/替换中阻止关闭；批量后台任务允许关闭弹窗继续在后台慢跑
    if (isSingleMode.value && (running.value || previewLoading.value)) return
    modalVisible.value = false
    if (!running.value) {
      resetPreviewState()
    }
  }

  function handleUpdateTargetSizeKb(val: number) {
    targetSizeKb.value = val
    if (isSingleMode.value && !singleAppliedResult.value) {
      resetPreviewState()
    }
  }

  function handleUpdateConvertToWebp(val: boolean) {
    convertToWebp.value = val
    if (isSingleMode.value && !singleAppliedResult.value) {
      resetPreviewState()
    }
  }

  async function runSinglePreview() {
    const target = singleTarget.value
    if (!target || previewLoading.value || running.value) return

    const normalizedTarget = Math.max(10, Math.round(targetSizeKb.value || 500))
    targetSizeKb.value = normalizedTarget
    previewLoading.value = true
    previewError.value = ''
    revokePreviewBlob()
    previewData.value = null
    singleAppliedResult.value = null

    try {
      const res = await previewCompressUpload(target.id, {
        targetSizeKb: normalizedTarget,
        convertToWebp: convertToWebp.value,
      })
      previewData.value = res
      if (!res.skipped && res.previewToken) {
        previewBlobUrl.value = await fetchCompressPreviewBlobUrl(res.previewToken)
      }
    } catch (error) {
      previewError.value = error instanceof Error ? error.message : '生成压缩预览失败'
      message.error(previewError.value)
    } finally {
      previewLoading.value = false
    }
  }

  async function confirmSingleReplace() {
    const target = singleTarget.value
    const preview = previewData.value
    if (!target || !preview || preview.skipped || running.value) return

    running.value = true
    activeCompressId.value = target.id
    target.status = 'running'

    try {
      const res = await compressUpload(target.id, {
        targetSizeKb: targetSizeKb.value,
        convertToWebp: convertToWebp.value,
        previewToken: preview.previewToken,
      })
      singleAppliedResult.value = res
      target.originalSize = res.originalSize
      target.compressedSize = res.compressedSize
      target.savedBytes = res.savedBytes
      target.originalWidth = res.originalWidth
      target.originalHeight = res.originalHeight
      target.compressedWidth = res.compressedWidth
      target.compressedHeight = res.compressedHeight
      target.quality = res.quality
      target.lossless = res.lossless
      target.reachedTarget = res.reachedTarget
      target.psnr = res.psnr
      target.ssim = res.ssim
      target.pathChanged = res.pathChanged
      target.replacedReferences = res.replacedReferences
      target.resultPublicUrl = `${res.file.publicUrl}?t=${Date.now()}`
      target.status = res.skipped ? 'skipped' : 'done'

      message.success(
        res.replacedReferences > 0
          ? `压缩替换完成，并已更新 ${res.replacedReferences} 处引用`
          : '图片压缩替换完成',
      )
      await onCompleted()
    } catch (error) {
      target.status = 'error'
      target.message = error instanceof Error ? error.message : '替换原图失败'
      message.error(target.message)
    } finally {
      running.value = false
      activeCompressId.value = null
    }
  }

  async function startBatchCompress() {
    if (running.value || tasks.value.length === 0) return
    const normalizedTarget = Math.max(10, Math.round(targetSizeKb.value || 500))
    targetSizeKb.value = normalizedTarget
    running.value = true

    try {
      const job = await startCompressBatchJob({
        ids: tasks.value.map((t) => t.id),
        targetSizeKb: normalizedTarget,
        convertToWebp: convertToWebp.value,
      })
      applyJobSnapshot(job, true)
      if (isActiveMediaJob(job.status)) {
        message.success('已提交后台低负载压缩队列，可放心关闭弹窗或切页')
        schedulePoll(job.id)
      }
    } catch (error) {
      running.value = false
      message.error(error instanceof Error ? error.message : '提交批量压缩任务失败')
    }
  }

  async function cancelBatchJob() {
    const id = batchJobId.value
    if (!id || !running.value || batchCancelling.value) return
    batchCancelling.value = true
    try {
      const updated = await cancelUploadJob(id)
      applyJobSnapshot(updated, true)
      if (isActiveMediaJob(updated.status)) {
        schedulePoll(id)
      }
    } catch (error) {
      batchCancelling.value = false
      message.error(error instanceof Error ? error.message : '取消任务失败')
    }
  }

  onUnmounted(() => {
    unmounted = true
    clearPollTimer()
    revokePreviewBlob()
  })

  return {
    modalVisible,
    targetSizeKb,
    convertToWebp,
    running,
    activeCompressId,
    tasks,
    batchJobId,
    batchJobStatus,
    batchPhaseTitle,
    batchCancelling,
    isSingleMode,
    singleTarget,
    previewLoading,
    previewData,
    previewBlobUrl,
    previewError,
    singleAppliedResult,
    completedCount,
    progressPercent,
    totalSavedBytes,
    totalReplacedReferences,
    hasFinished,
    openCompressModal,
    openBatchProgress,
    closeModal,
    handleUpdateTargetSizeKb,
    handleUpdateConvertToWebp,
    runSinglePreview,
    confirmSingleReplace,
    startBatchCompress,
    cancelBatchJob,
    resumeBatchJob,
  }
}
