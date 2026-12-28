import { onUnmounted, reactive, shallowRef, watch } from 'vue'

import { uploadFile } from '@/services/uploads'

import { canvasToFaviconBlob, canvasToFaviconFile, renderFaviconToCanvas } from '../lib/processors'
import { createDefaultFaviconOptions, type FaviconStudioOptions } from '../model/types'

export interface UseFaviconStudioOptions {
  message: {
    error: (content: string) => void
    success: (content: string) => void
  }
}

export function useFaviconStudio(studioOptions: UseFaviconStudioOptions) {
  const { message } = studioOptions

  const sourceImageUrl = shallowRef('')
  const sourceLoading = shallowRef(false)
  const sourceError = shallowRef('')
  const croppedCanvas = shallowRef<HTMLCanvasElement | null>(null)
  const previewDataUrl = shallowRef('')
  const estimatedBytes = shallowRef(0)
  const exporting = shallowRef(false)

  const options = reactive<FaviconStudioOptions>(createDefaultFaviconOptions())

  let ownedObjectUrl = ''
  let previewTimer: ReturnType<typeof setTimeout> | null = null
  let previewRenderSeq = 0
  let unmounted = false

  function revokeOwnedObjectUrl() {
    if (ownedObjectUrl) {
      URL.revokeObjectURL(ownedObjectUrl)
      ownedObjectUrl = ''
    }
  }

  function clearPreviewTimer() {
    if (previewTimer !== null) {
      clearTimeout(previewTimer)
      previewTimer = null
    }
  }

  function setSourceObjectUrl(blob: Blob) {
    revokeOwnedObjectUrl()
    ownedObjectUrl = URL.createObjectURL(blob)
    sourceImageUrl.value = ownedObjectUrl
    sourceError.value = ''
  }

  function loadFromFile(file: File) {
    if (!file.type.startsWith('image/')) {
      sourceError.value = '请选择有效的图片文件'
      message.error(sourceError.value)
      return
    }
    croppedCanvas.value = null
    setSourceObjectUrl(file)
  }

  async function loadFromUrl(url: string) {
    const trimmed = url.trim()
    if (!trimmed) return

    sourceLoading.value = true
    sourceError.value = ''

    try {
      const targetUrl = new URL(trimmed, window.location.origin)
      const isSameOrigin = targetUrl.origin === window.location.origin
      const response = await fetch(targetUrl.href, {
        mode: isSameOrigin ? 'same-origin' : 'cors',
      })
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`)
      }
      const blob = await response.blob()
      if (unmounted) return
      croppedCanvas.value = null
      setSourceObjectUrl(blob)
    } catch {
      if (unmounted) return
      sourceError.value =
        '无法直接读取该图片（可能是外链未开启 CORS）。请点「本地上传」导入原图，或从本站媒体库选择。'
      message.error(sourceError.value)
    } finally {
      if (!unmounted) {
        sourceLoading.value = false
      }
    }
  }

  async function renderPreviewNow() {
    const canvas = croppedCanvas.value
    if (!canvas) {
      previewDataUrl.value = ''
      estimatedBytes.value = 0
      return
    }

    const seq = ++previewRenderSeq
    try {
      const rendered = renderFaviconToCanvas(canvas, options)
      const blob = await canvasToFaviconBlob(rendered, options.outputFormat, options.outputQuality)
      if (unmounted || seq !== previewRenderSeq) return
      estimatedBytes.value = blob.size
      previewDataUrl.value = rendered.toDataURL('image/png')
    } catch {
      if (unmounted || seq !== previewRenderSeq) return
      previewDataUrl.value = ''
      estimatedBytes.value = 0
    }
  }

  function schedulePreview() {
    clearPreviewTimer()
    previewTimer = setTimeout(() => {
      previewTimer = null
      void renderPreviewNow()
    }, 36)
  }

  function setCroppedCanvas(canvas: HTMLCanvasElement | null) {
    croppedCanvas.value = canvas
    schedulePreview()
  }

  function patchOptions(partial: Partial<FaviconStudioOptions>) {
    Object.assign(options, partial)
  }

  function resetOptions() {
    Object.assign(options, createDefaultFaviconOptions())
  }

  async function exportAndUpload(): Promise<string | null> {
    const canvas = croppedCanvas.value
    if (!canvas || exporting.value) return null

    exporting.value = true
    try {
      const rendered = renderFaviconToCanvas(canvas, options)
      const file = await canvasToFaviconFile(rendered, options)
      const uploaded = await uploadFile(file, 'picture')
      message.success(
        `Favicon 已生成并上传（${(file.size / 1024).toFixed(1)} KB），记得点击页面右上角「保存」生效`,
      )
      return uploaded.publicUrl
    } catch (error) {
      message.error(error instanceof Error ? error.message : '导出并上传 Favicon 失败')
      return null
    } finally {
      if (!unmounted) {
        exporting.value = false
      }
    }
  }

  function resetSession() {
    clearPreviewTimer()
    revokeOwnedObjectUrl()
    sourceImageUrl.value = ''
    sourceError.value = ''
    croppedCanvas.value = null
    previewDataUrl.value = ''
    estimatedBytes.value = 0
  }

  watch(options, () => {
    schedulePreview()
  })

  onUnmounted(() => {
    unmounted = true
    clearPreviewTimer()
    revokeOwnedObjectUrl()
  })

  return {
    sourceImageUrl,
    sourceLoading,
    sourceError,
    croppedCanvas,
    previewDataUrl,
    estimatedBytes,
    exporting,
    options,
    loadFromFile,
    loadFromUrl,
    setCroppedCanvas,
    patchOptions,
    resetOptions,
    exportAndUpload,
    resetSession,
  }
}
