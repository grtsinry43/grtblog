<script setup lang="ts">
import {
  NButton,
  NCard,
  NEmpty,
  NImage,
  NModal,
  NPagination,
  NProgress,
  NSelect,
  NTag,
  NTabs,
  NTabPane,
  useMessage,
} from 'naive-ui'
import { computed } from 'vue'

import { ScrollContainer } from '@/components'
import { formatFileSize } from '@/utils/format'

import CompressModal from './components/CompressModal.vue'
import FileTable from './components/FileTable.vue'
import FileUploader from './components/FileUploader.vue'
import OrphanScanModal from './components/OrphanScanModal.vue'
import RenameModal from './components/RenameModal.vue'
import SyncProgressPanel from './components/SyncProgressPanel.vue'
import { useExtInfoBackfill } from './composables/use-ext-info-backfill'
import { useFileList } from './composables/use-file-list'
import { useImageCompress } from './composables/use-image-compress'
import { useOrphanScan } from './composables/use-orphan-scan'
import { useSyncStream } from './composables/use-sync-stream'
import {
  MIN_SIZE_FILTER_OPTIONS,
  OPTIMIZATION_STATUS_OPTIONS,
  SORT_OPTIONS,
} from './model/compress'

import type { UploadFilterType } from './composables/use-file-list'

const message = useMessage()

const {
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
  selectedRowKeys,
  selectedFiles,
  uploadTasks,
  renameModalVisible,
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
} = useFileList(message)

const {
  syncing,
  panelVisible: syncPanelVisible,
  collapsed: syncPanelCollapsed,
  phase: syncPhase,
  phaseTitle: syncPhaseTitle,
  current: syncCurrent,
  total: syncTotal,
  progressPercent: syncProgressPercent,
  currentFileLabel: syncCurrentFileLabel,
  logs: syncLogs,
  processingFileIds: syncProcessingFileIds,
  indexSummary: syncIndexSummary,
  thumbnailSummary: syncThumbnailSummary,
  startSync,
  closePanel: closeSyncPanel,
  toggleCollapsed: toggleSyncPanelCollapsed,
} = useSyncStream({
  message,
  onFinished: async () => {
    await fetchFiles(false)
  },
})

const {
  modalVisible: compressModalVisible,
  targetSizeKb: compressTargetSizeKb,
  convertToWebp: compressConvertToWebp,
  running: compressing,
  activeCompressId,
  tasks: compressTasks,
  isSingleMode: compressIsSingleMode,
  singleTarget: compressSingleTarget,
  previewLoading: compressPreviewLoading,
  previewData: compressPreviewData,
  previewBlobUrl: compressPreviewBlobUrl,
  previewError: compressPreviewError,
  singleAppliedResult: compressSingleAppliedResult,
  completedCount: compressCompletedCount,
  progressPercent: compressProgressPercent,
  totalSavedBytes: compressTotalSavedBytes,
  totalReplacedReferences: compressTotalReplacedReferences,
  hasFinished: compressHasFinished,
  openCompressModal,
  closeModal: closeCompressModal,
  handleUpdateTargetSizeKb,
  handleUpdateConvertToWebp,
  runSinglePreview,
  confirmSingleReplace,
  startBatchCompress,
} = useImageCompress({
  message,
  onCompleted: async () => {
    clearSelection()
    await fetchFiles(false)
  },
})

const {
  modalVisible: orphanModalVisible,
  scanning: orphanScanning,
  deleting: orphanDeleting,
  result: orphanResult,
  selectedIds: orphanSelectedIds,
  selectedBytes: orphanSelectedBytes,
  openAndScan: openOrphanScan,
  runScan: rescanOrphans,
  deleteIds: deleteOrphanIds,
  closeModal: closeOrphanModal,
} = useOrphanScan({
  message,
  onDeleted: async () => {
    await fetchFiles(false)
  },
})

const {
  running: extInfoBackfilling,
  panelVisible: extInfoPanelVisible,
  collapsed: extInfoPanelCollapsed,
  phase: extInfoPhase,
  phaseTitle: extInfoPhaseTitle,
  current: extInfoCurrent,
  total: extInfoTotal,
  progressPercent: extInfoProgressPercent,
  currentFileLabel: extInfoCurrentFileLabel,
  logs: extInfoLogs,
  summaryTags: extInfoSummaryTags,
  startBackfill: startExtInfoBackfill,
  closePanel: closeExtInfoPanel,
  toggleCollapsed: toggleExtInfoPanelCollapsed,
} = useExtInfoBackfill({
  message,
  onFinished: async () => {
    await fetchFiles(false)
  },
})

const processingIds = computed(() => {
  const ids = [...syncProcessingFileIds.value]
  if (activeCompressId.value !== null && !ids.includes(activeCompressId.value)) {
    ids.push(activeCompressId.value)
  }
  return ids
})

function onFilterTabUpdate(value: string) {
  handleFilterChange(value as UploadFilterType)
}
</script>

<template>
  <ScrollContainer wrapper-class="p-4">
    <div class="page-layout">
      <NCard :bordered="false">
        <div class="header-row">
          <div class="header-main">
            <div class="page-title">文件管理</div>
            <div class="filter-bar">
              <NTabs
                :value="activeFilter"
                size="small"
                animated
                class="filter-tabs"
                @update:value="onFilterTabUpdate"
              >
                <NTabPane
                  name="all"
                  tab="全部"
                />
                <NTabPane
                  name="picture"
                  tab="图片"
                />
                <NTabPane
                  name="file"
                  tab="文件"
                />
              </NTabs>
              <NSelect
                :value="statusFilter"
                :options="[...OPTIMIZATION_STATUS_OPTIONS]"
                size="small"
                class="status-select"
                @update:value="handleStatusFilterChange"
              />
              <NSelect
                :value="minSizeFilter"
                :options="[...MIN_SIZE_FILTER_OPTIONS]"
                size="small"
                class="filter-select"
                @update:value="handleMinSizeChange"
              />
              <NSelect
                :value="sortValue"
                :options="[...SORT_OPTIONS]"
                size="small"
                class="sort-select"
                @update:value="handleSortChange"
              />
            </div>
          </div>
          <div class="header-actions">
            <NButton
              v-if="selectedFiles.length > 0"
              type="primary"
              secondary
              :loading="compressing"
              @click="openCompressModal(selectedFiles)"
            >
              批量压缩 ({{ selectedFiles.length }})
            </NButton>
            <NButton
              secondary
              :loading="orphanScanning"
              @click="openOrphanScan"
            >
              扫描孤儿文件
            </NButton>
            <NButton
              secondary
              :loading="extInfoBackfilling"
              @click="startExtInfoBackfill"
            >
              补全图片元信息
            </NButton>
            <NButton
              secondary
              :loading="syncing"
              @click="startSync"
            >
              同步索引
            </NButton>
            <FileUploader
              :upload-type="uploadType"
              :uploading="uploading"
              @update:upload-type="uploadType = $event"
              @upload="handleUpload"
            />
          </div>
        </div>
      </NCard>

      <SyncProgressPanel
        :visible="syncPanelVisible"
        :syncing="syncing"
        :collapsed="syncPanelCollapsed"
        :phase="syncPhase"
        :phase-title="syncPhaseTitle"
        :current="syncCurrent"
        :total="syncTotal"
        :progress-percent="syncProgressPercent"
        :current-file-label="syncCurrentFileLabel"
        :logs="syncLogs"
        :index-summary="syncIndexSummary"
        :thumbnail-summary="syncThumbnailSummary"
        @toggle-collapse="toggleSyncPanelCollapsed"
        @close="closeSyncPanel"
      />

      <SyncProgressPanel
        :visible="extInfoPanelVisible"
        :syncing="extInfoBackfilling"
        :collapsed="extInfoPanelCollapsed"
        :phase="extInfoPhase"
        :phase-title="extInfoPhaseTitle"
        :current="extInfoCurrent"
        :total="extInfoTotal"
        :progress-percent="extInfoProgressPercent"
        :current-file-label="extInfoCurrentFileLabel"
        :logs="extInfoLogs"
        :summary-tags="extInfoSummaryTags"
        @toggle-collapse="toggleExtInfoPanelCollapsed"
        @close="closeExtInfoPanel"
      />

      <NCard
        v-if="uploadTasks.length > 0"
        :bordered="false"
        title="上传进度"
      >
        <div class="upload-task-list">
          <div
            v-for="task in uploadTasks"
            :key="task.id"
            class="upload-task-item"
          >
            <div class="upload-task-meta">
              <div class="upload-task-main">
                <span class="upload-task-name">{{ task.name }}</span>
                <NTag
                  size="small"
                  :type="task.type === 'picture' ? 'success' : 'info'"
                  :bordered="false"
                >
                  {{ task.type === 'picture' ? '图片' : '文件' }}
                </NTag>
                <NTag
                  size="small"
                  :type="
                    task.status === 'success'
                      ? 'success'
                      : task.status === 'error'
                        ? 'error'
                        : 'warning'
                  "
                  :bordered="false"
                >
                  {{
                    task.status === 'success' ? '完成' : task.status === 'error' ? '失败' : '上传中'
                  }}
                </NTag>
              </div>
              <span class="upload-task-size">{{ formatFileSize(task.size) }}</span>
            </div>
            <NProgress
              type="line"
              :percentage="task.percentage"
              :status="
                task.status === 'error' ? 'error' : task.status === 'success' ? 'success' : 'info'
              "
              :show-indicator="true"
              :processing="task.status === 'uploading'"
            />
            <div
              v-if="task.error"
              class="upload-task-error"
            >
              {{ task.error }}
            </div>
          </div>
        </div>
      </NCard>

      <NCard
        v-if="isEmpty"
        :bordered="false"
      >
        <div class="empty-container">
          <NEmpty description="暂无符合条件的文件" />
        </div>
      </NCard>

      <NCard
        v-else
        :bordered="false"
        content-style="padding: 0;"
      >
        <div class="table-card-body">
          <FileTable
            :files="filteredFiles"
            :loading="loading"
            :checked-row-keys="selectedRowKeys"
            :processing-ids="processingIds"
            @update:checked-row-keys="selectedRowKeys = $event"
            @copy-url="handleCopyUrl"
            @compress="openCompressModal([$event])"
            @rename="openRenameModal"
            @download="handleDownload"
            @delete="openDeleteModal"
            @preview="openPreview"
          />

          <div class="pagination-container">
            <NPagination
              v-model:page="page"
              v-model:page-size="pageSize"
              :page-count="Math.ceil(total / pageSize)"
              :page-sizes="[10, 20, 50, 100]"
              show-size-picker
              @update:page="handlePageChange"
              @update:page-size="handlePageSizeChange"
            />
          </div>
        </div>
      </NCard>
    </div>

    <OrphanScanModal
      :visible="orphanModalVisible"
      :scanning="orphanScanning"
      :deleting="orphanDeleting"
      :result="orphanResult"
      :selected-ids="orphanSelectedIds"
      :selected-bytes="orphanSelectedBytes"
      @update:visible="orphanModalVisible = $event"
      @update:selected-ids="orphanSelectedIds = $event"
      @rescan="rescanOrphans"
      @delete-ids="deleteOrphanIds"
      @close="closeOrphanModal"
    />

    <CompressModal
      :visible="compressModalVisible"
      :is-single-mode="compressIsSingleMode"
      :single-target="compressSingleTarget"
      :target-size-kb="compressTargetSizeKb"
      :convert-to-webp="compressConvertToWebp"
      :running="compressing"
      :preview-loading="compressPreviewLoading"
      :preview-data="compressPreviewData"
      :preview-blob-url="compressPreviewBlobUrl"
      :preview-error="compressPreviewError"
      :single-applied-result="compressSingleAppliedResult"
      :has-finished="compressHasFinished"
      :completed-count="compressCompletedCount"
      :progress-percent="compressProgressPercent"
      :total-saved-bytes="compressTotalSavedBytes"
      :total-replaced-references="compressTotalReplacedReferences"
      :tasks="compressTasks"
      @update:visible="compressModalVisible = $event"
      @update:target-size-kb="handleUpdateTargetSizeKb"
      @update:convert-to-webp="handleUpdateConvertToWebp"
      @preview="runSinglePreview"
      @confirm-single="confirmSingleReplace"
      @start-batch="startBatchCompress"
      @close="closeCompressModal"
    />

    <RenameModal
      :visible="renameModalVisible"
      :file-name="newFileName"
      @update:visible="renameModalVisible = $event"
      @update:file-name="newFileName = $event"
      @confirm="handleRename"
    />

    <NModal
      v-model:show="deleteModalVisible"
      preset="dialog"
      title="确认删除"
      type="warning"
      positive-text="删除"
      negative-text="取消"
      @positive-click="handleDelete"
    >
      <p>确定要删除文件 "{{ deletingFile?.name }}" 吗？</p>
      <p style="color: #f5222d; margin-top: 8px">此操作将永久删除文件，无法恢复。</p>
    </NModal>

    <NModal
      v-model:show="previewVisible"
      preset="card"
      style="max-width: 800px"
    >
      <template #header><span>图片预览</span></template>
      <div class="preview-container">
        <NImage :src="previewImageUrl" />
      </div>
    </NModal>
  </ScrollContainer>
</template>

<style scoped>
.page-layout {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.header-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.header-main {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
}

.filter-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.filter-tabs {
  width: auto;
}

.status-select {
  width: 132px;
}

.filter-select {
  width: 112px;
}

.sort-select {
  width: 132px;
}

.header-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.empty-container {
  padding: 60px 0;
}

.upload-task-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.upload-task-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.upload-task-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.upload-task-main {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.upload-task-name {
  max-width: 360px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
}

.upload-task-size {
  flex-shrink: 0;
  color: var(--n-text-color-3);
  font-size: 12px;
}

.upload-task-error {
  color: var(--n-error-color);
  font-size: 12px;
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
  padding: 16px 0;
}

.table-card-body {
  padding: 0 16px;
}

.preview-container {
  display: flex;
  justify-content: center;
  align-items: center;
}

@media (max-width: 900px) {
  .header-row {
    flex-direction: column;
    align-items: stretch;
  }

  .header-actions {
    flex-wrap: wrap;
  }

  .upload-task-meta {
    flex-direction: column;
    align-items: flex-start;
  }

  .upload-task-name {
    max-width: 100%;
  }
}
</style>
