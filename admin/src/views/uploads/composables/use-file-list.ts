import { computed, onMounted, ref, shallowRef } from 'vue'

import {
  deleteFile,
  downloadFile,
  listUploads,
  renameFile,
  uploadFile,
} from '@/services/uploads'
import { listWebsiteInfo } from '@/services/website-info'

import type {
  FileType,
  UploadFileResponse,
  UploadSortBy,
  UploadSortOrder,
} from '@/services/uploads'
import type { UploadCustomRequestOptions } from 'naive-ui'

export type UploadFilterType = 'all' | FileType
export type UploadTaskStatus = 'uploading' | 'success' | 'error'

export interface UploadTaskItem {
  id: string
  name: string
  type: FileType
  percentage: number
  status: UploadTaskStatus
  size: number
  error?: string
}

export function useFileList(message: {
  error: (m: string) => void
  success: (m: string) => void
  warning: (m: string) => void
}) {
  const files = ref<UploadFileResponse[]>([])
  const uploadTasks = ref<UploadTaskItem[]>([])
  const selectedRowKeys = ref<number[]>([])
  const loading = shallowRef(false)
  const uploading = shallowRef(false)
  const uploadPendingCount = shallowRef(0)
  const page = shallowRef(1)
  const pageSize = shallowRef(10)
  const total = shallowRef(0)
  const uploadType = shallowRef<FileType>('picture')
  const activeFilter = shallowRef<UploadFilterType>('all')
  const statusFilter = shallowRef('all')
  const minSizeFilter = shallowRef(0)
  const sortValue = shallowRef('created_at:desc')
  const publicUrl = shallowRef('')

  // Rename
  const renameModalVisible = shallowRef(false)
  const renamingFile = ref<UploadFileResponse | null>(null)
  const newFileName = shallowRef('')

  // Delete
  const deleteModalVisible = shallowRef(false)
  const deletingFile = ref<UploadFileResponse | null>(null)

  // Preview
  const previewVisible = shallowRef(false)
  const previewImageUrl = shallowRef('')

  const filteredFiles = computed(() => files.value)

  const selectedFiles = computed(() => {
    const selectedSet = new Set(selectedRowKeys.value)
    return files.value.filter((item) => selectedSet.has(item.id))
  })

  const isEmpty = computed(() => filteredFiles.value.length === 0 && !loading.value)
  const activeUploadTasks = computed(() =>
    uploadTasks.value.filter((task) => task.status === 'uploading'),
  )

  function upsertUploadTask(task: UploadTaskItem) {
    const idx = uploadTasks.value.findIndex((item) => item.id === task.id)
    if (idx >= 0) {
      uploadTasks.value[idx] = task
      return
    }
    uploadTasks.value.unshift(task)
  }

  function normalizePublicUrl(value: string) {
    return value.trim().replace(/\/+$/, '')
  }

  async function fetchPublicUrl() {
    try {
      const list = await listWebsiteInfo()
      const item = list?.find((info) => info.key === 'public_url')
      publicUrl.value = item?.value?.trim() ?? ''
    } catch (error) {
      console.error(error)
    }
  }

  function parseSortOption(value: string): { sortBy: UploadSortBy; sortOrder: UploadSortOrder } {
    const [rawBy, rawOrder] = value.split(':')
    const sortBy: UploadSortBy = rawBy === 'size' ? 'size' : 'created_at'
    const sortOrder: UploadSortOrder = rawOrder === 'asc' ? 'asc' : 'desc'
    return { sortBy, sortOrder }
  }

  async function fetchFiles(showError = true) {
    loading.value = true
    try {
      const { sortBy, sortOrder } = parseSortOption(sortValue.value)
      const response = await listUploads({
        page: page.value,
        pageSize: pageSize.value,
        type: activeFilter.value === 'all' ? undefined : activeFilter.value,
        status: statusFilter.value === 'all' ? undefined : statusFilter.value,
        minSize: minSizeFilter.value > 0 ? minSizeFilter.value : undefined,
        sortBy,
        sortOrder,
      })
      files.value = response.items
      total.value = response.total
      const visibleIds = new Set(response.items.map((item) => item.id))
      selectedRowKeys.value = selectedRowKeys.value.filter((id) => visibleIds.has(id))
    } catch (error) {
      if (showError) {
        message.error('加载文件列表失败')
      }
      console.error(error)
    } finally {
      loading.value = false
    }
  }

  function handleFilterChange(nextFilter: UploadFilterType) {
    activeFilter.value = nextFilter
    page.value = 1
    selectedRowKeys.value = []
    fetchFiles()
  }

  function handleStatusFilterChange(nextStatus: string) {
    statusFilter.value = nextStatus
    page.value = 1
    selectedRowKeys.value = []
    fetchFiles()
  }

  function handleMinSizeChange(nextMinSize: number) {
    minSizeFilter.value = nextMinSize
    page.value = 1
    selectedRowKeys.value = []
    fetchFiles()
  }

  function handleSortChange(nextSort: string) {
    sortValue.value = nextSort
    page.value = 1
    selectedRowKeys.value = []
    fetchFiles()
  }

  function clearSelection() {
    selectedRowKeys.value = []
  }

  async function handleUpload(options: UploadCustomRequestOptions) {
    const rawFile = options.file.file
    if (!rawFile) return

    const taskId = `${options.file.id}`
    const baseTask: UploadTaskItem = {
      id: taskId,
      name: options.file.name,
      type: uploadType.value,
      percentage: 0,
      status: 'uploading',
      size: rawFile.size,
    }

    upsertUploadTask(baseTask)
    uploadPendingCount.value += 1
    uploading.value = uploadPendingCount.value > 0
    try {
      const response = await uploadFile(rawFile, uploadType.value, (event) => {
        upsertUploadTask({
          ...baseTask,
          percentage: event.percent,
          status: 'uploading',
        })
        options.onProgress?.({ percent: event.percent })
      })
      upsertUploadTask({
        ...baseTask,
        percentage: 100,
        status: 'success',
      })
      options.onFinish?.()
      message.success(
        response.duplicated ? `${response.name} 已存在，已复用` : `${response.name} 上传成功`,
      )
      await fetchFiles(false)
    } catch (error) {
      upsertUploadTask({
        ...baseTask,
        percentage: 0,
        status: 'error',
        error: error instanceof Error ? error.message : '上传失败',
      })
      options.onError?.()
      message.error(error instanceof Error ? error.message : '上传失败')
      console.error(error)
    } finally {
      uploadPendingCount.value = Math.max(0, uploadPendingCount.value - 1)
      uploading.value = uploadPendingCount.value > 0
    }
  }

  async function handleCopyUrl(file: UploadFileResponse) {
    try {
      const base = publicUrl.value ? normalizePublicUrl(publicUrl.value) : window.location.origin
      await navigator.clipboard.writeText(`${base}${file.publicUrl}`)
      message.success('链接已复制到剪贴板')
    } catch (error) {
      message.error('复制失败')
      console.error(error)
    }
  }

  function openRenameModal(file: UploadFileResponse) {
    renamingFile.value = file
    newFileName.value = file.name
    renameModalVisible.value = true
  }

  async function handleRename() {
    if (!renamingFile.value || !newFileName.value.trim()) {
      message.warning('请输入文件名')
      return
    }
    try {
      await renameFile(renamingFile.value.id, { name: newFileName.value.trim() })
      message.success('重命名成功')
      renameModalVisible.value = false
      await fetchFiles()
    } catch (error) {
      message.error('重命名失败')
      console.error(error)
    }
  }

  function openDeleteModal(file: UploadFileResponse) {
    deletingFile.value = file
    deleteModalVisible.value = true
  }

  async function handleDelete() {
    if (!deletingFile.value) return
    try {
      await deleteFile(deletingFile.value.id)
      message.success('删除成功')
      deleteModalVisible.value = false
      if (files.value.length === 1 && page.value > 1) page.value--
      await fetchFiles()
    } catch (error) {
      message.error('删除失败')
      console.error(error)
    }
  }

  async function handleDownload(file: UploadFileResponse) {
    try {
      await downloadFile(file.id, file.name)
      message.success('下载开始')
    } catch (error) {
      message.error('下载失败')
      console.error(error)
    }
  }

  function handlePageChange(newPage: number) {
    page.value = newPage
    fetchFiles()
  }

  function handlePageSizeChange(newPageSize: number) {
    pageSize.value = newPageSize
    page.value = 1
    fetchFiles()
  }

  function openPreview(url: string) {
    previewImageUrl.value = url
    previewVisible.value = true
  }
  onMounted(() => {
    fetchFiles()
    fetchPublicUrl()
  })

  return {
    files,
    uploadTasks,
    activeUploadTasks,
    selectedRowKeys,
    selectedFiles,
    loading,
    uploading,
    page,
    pageSize,
    total,
    uploadType,
    activeFilter,
    statusFilter,
    minSizeFilter,
    sortValue,
    renameModalVisible,
    renamingFile,
    newFileName,
    deleteModalVisible,
    deletingFile,
    previewVisible,
    previewImageUrl,
    filteredFiles,
    isEmpty,
    fetchFiles,
    handleFilterChange,
    handleStatusFilterChange,
    handleMinSizeChange,
    handleSortChange,
    clearSelection,
    handleUpload,
    handleCopyUrl,
    openRenameModal,
    handleRename,
    openDeleteModal,
    handleDelete,
    handleDownload,
    handlePageChange,
    handlePageSizeChange,
    openPreview,
  }
}
