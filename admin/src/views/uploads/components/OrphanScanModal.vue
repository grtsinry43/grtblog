<script setup lang="ts">
import { Document24Regular } from '@vicons/fluent'
import {
  NAlert,
  NButton,
  NDataTable,
  NEmpty,
  NIcon,
  NImage,
  NModal,
  NPopconfirm,
  NSpin,
  NTag,
} from 'naive-ui'
import { computed, h } from 'vue'

import { formatDateZhCN as formatDate, formatFileSize } from '@/utils/format'

import type { UploadOrphanScanResponse } from '../api'
import type { UploadFileResponse } from '@/services/uploads'
import type { DataTableColumns, DataTableRowKey } from 'naive-ui'

const props = defineProps<{
  visible: boolean
  scanning: boolean
  deleting: boolean
  result: UploadOrphanScanResponse | null
  selectedIds: number[]
  selectedBytes: number
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
  'update:selectedIds': [ids: number[]]
  rescan: []
  deleteIds: [ids: number[]]
  close: []
}>()

const items = computed(() => props.result?.items ?? [])

function handleCheckedChange(keys: DataTableRowKey[]) {
  emit(
    'update:selectedIds',
    keys.map((k) => Number(k)).filter((k) => Number.isFinite(k)),
  )
}

const columns = computed<DataTableColumns<UploadFileResponse>>(() => [
  { type: 'selection' },
  {
    title: '预览',
    key: 'preview',
    width: 60,
    render: (row) => {
      if (row.type === 'picture') {
        return h(NImage, {
          src: row.thumbnailUrl || row.publicUrl,
          width: 36,
          height: 36,
          objectFit: 'cover',
          style: 'border-radius: 4px',
        })
      }
      return h(NIcon, { size: 22, color: '#18a058' }, { default: () => h(Document24Regular) })
    },
  },
  {
    title: '文件名 / 路径',
    key: 'path',
    minWidth: 240,
    ellipsis: { tooltip: true },
    render: (row) =>
      h('div', { class: 'orphan-path-cell' }, [
        h('div', { class: 'orphan-name' }, row.name),
        h('div', { class: 'orphan-path' }, row.publicUrl),
      ]),
  },
  {
    title: '体积',
    key: 'size',
    width: 96,
    render: (row) => formatFileSize(row.size),
  },
  {
    title: '上传时间',
    key: 'createdAt',
    width: 156,
    render: (row) => formatDate(row.createdAt),
  },
  {
    title: '操作',
    key: 'actions',
    width: 84,
    render: (row) =>
      h(
        NPopconfirm,
        {
          onPositiveClick: () => emit('deleteIds', [row.id]),
        },
        {
          trigger: () =>
            h(
              NButton,
              { size: 'tiny', type: 'error', quaternary: true, disabled: props.deleting },
              { default: () => '删除' },
            ),
          default: () => `确认永久删除孤儿文件「${row.name}」？`,
        },
      ),
  },
])
</script>

<template>
  <NModal
    :show="visible"
    preset="card"
    title="全站孤儿文件扫描"
    :mask-closable="!deleting"
    :closable="!deleting"
    style="width: 860px; max-width: 95vw"
    @update:show="emit('update:visible', $event)"
  >
    <div class="orphan-modal-body">
      <NAlert
        type="info"
        :bordered="false"
      >
        扫描范围涵盖文章、手记、页面、思考、相册、照片、头像、友链、导航、站点配置、公告与评论中的
        <code>/uploads/</code> 引用。未出现在以上任意位置的上传文件会列在此处（清理前请确认无外站直链依赖）。
      </NAlert>

      <div
        v-if="scanning"
        class="orphan-loading"
      >
        <NSpin size="medium" />
        <span>正在全库扫描引用路径...</span>
      </div>

      <template v-else-if="result">
        <div class="orphan-summary-bar">
          <div class="orphan-tags">
            <NTag
              size="small"
              :bordered="false"
              type="info"
            >
              上传总数：{{ result.totalUploads }}
            </NTag>
            <NTag
              size="small"
              :bordered="false"
              :type="result.orphanCount > 0 ? 'warning' : 'success'"
            >
              孤儿文件：{{ result.orphanCount }} 个
            </NTag>
            <NTag
              v-if="result.orphanCount > 0"
              size="small"
              :bordered="false"
              type="error"
            >
              可释放空间：{{ formatFileSize(result.totalBytes) }}
            </NTag>
          </div>
          <NButton
            size="small"
            secondary
            :loading="scanning"
            :disabled="deleting"
            @click="emit('rescan')"
          >
            重新扫描
          </NButton>
        </div>

        <NEmpty
          v-if="items.length === 0"
          description="太棒了，全站没有发现孤儿文件"
          class="orphan-empty"
        />

        <NDataTable
          v-else
          :columns="columns"
          :data="items"
          :row-key="(row: UploadFileResponse) => row.id"
          :checked-row-keys="selectedIds"
          :max-height="380"
          size="small"
          :bordered="false"
          @update:checked-row-keys="handleCheckedChange"
        />
      </template>
    </div>

    <template #footer>
      <div class="orphan-footer">
        <span
          v-if="selectedIds.length > 0"
          class="selected-hint"
        >
          已选中 {{ selectedIds.length }} 个文件（{{ formatFileSize(selectedBytes) }}）
        </span>
        <div class="orphan-footer-actions">
          <NButton
            :disabled="deleting"
            @click="emit('close')"
          >
            关闭
          </NButton>
          <NPopconfirm
            v-if="selectedIds.length > 0"
            @positive-click="emit('deleteIds', [...selectedIds])"
          >
            <template #trigger>
              <NButton
                type="error"
                :loading="deleting"
              >
                批量删除选中 ({{ selectedIds.length }})
              </NButton>
            </template>
            确认永久删除选中的 {{ selectedIds.length }} 个孤儿文件及其缩略图？此操作不可恢复。
          </NPopconfirm>
        </div>
      </div>
    </template>
  </NModal>
</template>

<style scoped>
.orphan-modal-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.orphan-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 180px;
  color: var(--n-text-color-2);
  font-size: 13px;
}

.orphan-summary-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}

.orphan-tags {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.orphan-empty {
  padding: 36px 0;
}

.orphan-path-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.orphan-name {
  font-size: 13px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.orphan-path {
  font-size: 11px;
  color: var(--n-text-color-3);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.orphan-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.selected-hint {
  font-size: 12px;
  color: var(--n-text-color-2);
}

.orphan-footer-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}
</style>
