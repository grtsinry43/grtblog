import { computed, ref, shallowRef } from 'vue'

import { deleteFile } from '@/services/uploads'

import { scanOrphanUploads } from '../api'

import type { UploadOrphanScanResponse } from '../api'

export interface UseOrphanScanOptions {
  message: {
    error: (m: string) => void
    success: (m: string) => void
    warning: (m: string) => void
  }
  onDeleted: () => Promise<void> | void
}

export function useOrphanScan(options: UseOrphanScanOptions) {
  const { message, onDeleted } = options

  const modalVisible = shallowRef(false)
  const scanning = shallowRef(false)
  const deleting = shallowRef(false)
  const result = ref<UploadOrphanScanResponse | null>(null)
  const selectedIds = ref<number[]>([])

  const selectedBytes = computed(() => {
    if (!result.value) return 0
    const set = new Set(selectedIds.value)
    return result.value.items.reduce((sum, item) => (set.has(item.id) ? sum + item.size : sum), 0)
  })

  async function openAndScan() {
    modalVisible.value = true
    await runScan()
  }

  async function runScan() {
    if (scanning.value || deleting.value) return
    scanning.value = true
    selectedIds.value = []
    try {
      result.value = await scanOrphanUploads()
    } catch (error) {
      message.error(error instanceof Error ? error.message : '扫描孤儿文件失败')
    } finally {
      scanning.value = false
    }
  }

  async function deleteIds(ids: number[]) {
    if (deleting.value || ids.length === 0) return
    deleting.value = true
    let okCount = 0
    let failCount = 0
    const removedSet = new Set<number>()

    try {
      for (const id of ids) {
        try {
          await deleteFile(id)
          okCount += 1
          removedSet.add(id)
        } catch {
          failCount += 1
        }
      }

      if (result.value && removedSet.size > 0) {
        const nextItems = result.value.items.filter((item) => !removedSet.has(item.id))
        result.value = {
          ...result.value,
          items: nextItems,
          orphanCount: nextItems.length,
          totalBytes: nextItems.reduce((sum, item) => sum + item.size, 0),
        }
        selectedIds.value = selectedIds.value.filter((id) => !removedSet.has(id))
      }

      if (okCount > 0) {
        message.success(
          `已清理 ${okCount} 个孤儿文件${failCount > 0 ? `，失败 ${failCount} 个` : ''}`,
        )
        await onDeleted()
      } else if (failCount > 0) {
        message.error(`清理失败（${failCount} 个）`)
      }
    } finally {
      deleting.value = false
    }
  }

  function closeModal() {
    if (deleting.value) return
    modalVisible.value = false
  }

  return {
    modalVisible,
    scanning,
    deleting,
    result,
    selectedIds,
    selectedBytes,
    openAndScan,
    runScan,
    deleteIds,
    closeModal,
  }
}
