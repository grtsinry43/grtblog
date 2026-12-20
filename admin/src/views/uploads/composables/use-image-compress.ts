import { computed, onUnmounted, ref, shallowRef } from 'vue'

import {
  compressUpload,
  fetchCompressPreviewBlobUrl,
  previewCompressUpload,
} from '../api'
import { canCompressImageFile } from '../model/compress'

import type { UploadCompressPreviewResponse, UploadCompressResponse } from '../api'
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

export function useImageCompress(options: UseImageCompressOptions) {
  const { message, onCompleted } = options

  const modalVisible = shallowRef(false)
  const targetSizeKb = shallowRef(500)
  const convertToWebp = shallowRef(true)
  const running = shallowRef(false)
  const activeCompressId = shallowRef<number | null>(null)
  const tasks = ref<CompressTaskItem[]>([])

  // 单张试压预览状态
  const previewLoading = shallowRef(false)
  const previewData = ref<UploadCompressPreviewResponse | null>(null)
  const previewBlobUrl = shallowRef('')
  const previewError = shallowRef('')
  const singleAppliedResult = ref<UploadCompressResponse | null>(null)

  const isSingleMode = computed(() => tasks.value.length === 1)
  const singleTarget = computed(() => (tasks.value.length === 1 ? tasks.value[0] : null))

  const completedCount = computed(
    () =>
      tasks.value.filter(
        (t) => t.status === 'done' || t.status === 'skipped' || t.status === 'error',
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
    () => tasks.value.length > 0 && completedCount.value === tasks.value.length,
  )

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

  function closeModal() {
    if (running.value || previewLoading.value) return
    modalVisible.value = false
    resetPreviewState()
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

    let doneCount = 0
    let skippedCount = 0
    let errorCount = 0

    try {
      for (const task of tasks.value) {
        activeCompressId.value = task.id
        task.status = 'running'
        task.message = undefined
        try {
          const res = await compressUpload(task.id, {
            targetSizeKb: normalizedTarget,
            convertToWebp: convertToWebp.value,
          })
          task.originalSize = res.originalSize
          task.compressedSize = res.compressedSize
          task.savedBytes = res.savedBytes
          task.originalWidth = res.originalWidth
          task.originalHeight = res.originalHeight
          task.compressedWidth = res.compressedWidth
          task.compressedHeight = res.compressedHeight
          task.quality = res.quality
          task.lossless = res.lossless
          task.reachedTarget = res.reachedTarget
          task.psnr = res.psnr
          task.ssim = res.ssim
          task.pathChanged = res.pathChanged
          task.replacedReferences = res.replacedReferences
          task.resultPublicUrl = `${res.file.publicUrl}?t=${Date.now()}`
          if (res.skipped) {
            task.status = 'skipped'
            task.message = res.skipReason || '压缩后体积未减小，已跳过'
            skippedCount += 1
          } else {
            task.status = 'done'
            doneCount += 1
          }
        } catch (error) {
          task.status = 'error'
          task.message = error instanceof Error ? error.message : '压缩失败'
          errorCount += 1
        }
      }

      if (doneCount > 0) {
        message.success(
          `批量压缩完成：成功 ${doneCount} 张${skippedCount > 0 ? `，跳过 ${skippedCount} 张` : ''}${errorCount > 0 ? `，失败 ${errorCount} 张` : ''}`,
        )
      } else if (errorCount > 0) {
        message.error(`压缩失败 ${errorCount} 张，请查看详情`)
      } else {
        message.warning(`已跳过 ${skippedCount} 张（均已是最优体积）`)
      }
      await onCompleted()
    } finally {
      running.value = false
      activeCompressId.value = null
    }
  }

  onUnmounted(() => {
    revokePreviewBlob()
  })

  return {
    modalVisible,
    targetSizeKb,
    convertToWebp,
    running,
    activeCompressId,
    tasks,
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
    closeModal,
    handleUpdateTargetSizeKb,
    handleUpdateConvertToWebp,
    runSinglePreview,
    confirmSingleReplace,
    startBatchCompress,
  }
}
