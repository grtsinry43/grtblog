<script setup lang="ts">
import { Copy24Regular, Delete24Regular, Document24Regular, Edit24Regular } from '@vicons/fluent'
import { NButton, NDataTable, NIcon, NImage, NSpin, NTag } from 'naive-ui'
import { computed, h } from 'vue'

import { formatDateZhCN as formatDate, formatFileSize } from '@/utils/format'

import { canCompressImageFile } from '../model/compress'

import type { UploadFileResponse } from '@/services/uploads'
import type { DataTableColumns, DataTableRowKey } from 'naive-ui'
import type { VNodeChild } from 'vue'

const props = defineProps<{
  files: UploadFileResponse[]
  loading: boolean
  checkedRowKeys: number[]
  processingIds: number[]
}>()

const emit = defineEmits<{
  copyUrl: [file: UploadFileResponse]
  compress: [file: UploadFileResponse]
  rename: [file: UploadFileResponse]
  download: [file: UploadFileResponse]
  delete: [file: UploadFileResponse]
  preview: [url: string]
  'update:checkedRowKeys': [keys: number[]]
}>()

const processingIdSet = computed(() => new Set(props.processingIds))

function handleCheckedRowKeysChange(keys: DataTableRowKey[]) {
  emit(
    'update:checkedRowKeys',
    keys.map((k) => Number(k)).filter((k) => Number.isFinite(k)),
  )
}

const statusCellStyle = {
  display: 'flex',
  alignItems: 'center',
  flexWrap: 'wrap',
  gap: '4px',
} as const

function renderOptimizationStatus(row: UploadFileResponse) {
  if (row.processing || processingIdSet.value.has(row.id)) {
    return h(
      'div',
      { style: statusCellStyle },
      h(
        NTag,
        { size: 'small', type: 'info', bordered: false },
        {
          icon: () => h(NSpin, { size: 12 }),
          default: () => '处理中',
        },
      ),
    )
  }

  if (row.diskExists === false || row.optimizationStatus === 'missing_file') {
    return h(
      'div',
      { style: statusCellStyle },
      h(NTag, { size: 'small', type: 'error', bordered: false }, { default: () => '磁盘缺失' }),
    )
  }

  const tags: VNodeChild[] = [
    h(NTag, { size: 'small', bordered: false }, { default: () => '已索引' }),
  ]

  if (row.type === 'picture') {
    if (row.hasThumbnail) {
      tags.push(
        h(NTag, { size: 'small', type: 'success', bordered: false }, { default: () => '有缩略图' }),
      )
    } else if (row.optimizationStatus === 'missing_thumbnail') {
      tags.push(
        h(NTag, { size: 'small', type: 'warning', bordered: false }, { default: () => '缺缩略图' }),
      )
    }
  }

  return h('div', { style: statusCellStyle }, { default: () => tags })
}

const actionCellStyle = {
  display: 'flex',
  alignItems: 'center',
  gap: '4px',
  flexWrap: 'nowrap',
  whiteSpace: 'nowrap',
} as const

const previewCellStyle = {
  width: '100%',
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'center',
} as const

const columns = computed<DataTableColumns<UploadFileResponse>>(() => [
  {
    type: 'selection',
    disabled: (row) => !canCompressImageFile(row),
  },
  {
    title: '预览',
    key: 'preview',
    width: 68,
    render: (row) => {
      if (row.type === 'picture') {
        return h(
          'div',
          {
            style: { ...previewCellStyle, cursor: 'pointer', height: '40px' },
            onClick: () => emit('preview', row.thumbnailUrl || row.publicUrl),
          },
          h(NImage, {
            src: row.thumbnailUrl || row.publicUrl,
            width: 40,
            height: 40,
            objectFit: 'cover',
            style: 'border-radius: 4px',
            previewDisabled: true,
          }),
        )
      }
      return h(
        'div',
        { style: previewCellStyle },
        h(NIcon, { size: 24, color: '#18a058' }, { default: () => h(Document24Regular) }),
      )
    },
  },
  {
    title: '文件名',
    key: 'name',
    minWidth: 180,
    ellipsis: { tooltip: true },
  },
  {
    title: '类型',
    key: 'type',
    width: 100,
    render: (row) =>
      h(
        NTag,
        { type: row.type === 'picture' ? 'success' : 'info', size: 'small' },
        { default: () => (row.type === 'picture' ? '图片' : '文件') },
      ),
  },
  {
    title: '大小',
    key: 'size',
    width: 96,
    render: (row) => formatFileSize(row.size),
  },
  {
    title: '状态',
    key: 'optimizationStatus',
    width: 150,
    render: (row) => renderOptimizationStatus(row),
  },
  {
    title: '上传时间',
    key: 'createdAt',
    width: 168,
    render: (row) => formatDate(row.createdAt),
  },
  {
    title: '操作',
    key: 'actions',
    width: 380,
    render: (row) =>
      h(
        'div',
        { style: actionCellStyle },
        {
          default: () => [
            h(
              NButton,
              { size: 'small', quaternary: true, onClick: () => emit('copyUrl', row) },
              {
                icon: () => h(NIcon, null, { default: () => h(Copy24Regular) }),
                default: () => '复制链接',
              },
            ),
            ...(canCompressImageFile(row)
              ? [
                  h(
                    NButton,
                    {
                      size: 'small',
                      quaternary: true,
                      type: 'primary',
                      onClick: () => emit('compress', row),
                    },
                    { default: () => '压缩' },
                  ),
                ]
              : []),
            h(
              NButton,
              { size: 'small', quaternary: true, onClick: () => emit('rename', row) },
              {
                icon: () => h(NIcon, null, { default: () => h(Edit24Regular) }),
                default: () => '重命名',
              },
            ),
            h(
              NButton,
              { size: 'small', quaternary: true, onClick: () => emit('download', row) },
              { default: () => '下载' },
            ),
            h(
              NButton,
              {
                size: 'small',
                quaternary: true,
                type: 'error',
                onClick: () => emit('delete', row),
              },
              {
                icon: () => h(NIcon, null, { default: () => h(Delete24Regular) }),
                default: () => '删除',
              },
            ),
          ],
        },
      ),
  },
])
</script>

<template>
  <NDataTable
    class="file-table"
    :columns="columns"
    :data="files"
    :loading="loading"
    :row-key="(row: UploadFileResponse) => row.id"
    :checked-row-keys="checkedRowKeys"
    :bordered="false"
    :single-line="false"
    size="small"
    :scroll-x="1120"
    @update:checked-row-keys="handleCheckedRowKeysChange"
  />
</template>

<style scoped>
.file-table :deep(.n-data-table-th),
.file-table :deep(.n-data-table-td) {
  padding-top: 8px;
  padding-bottom: 8px;
}

.file-table :deep(.n-button) {
  padding-left: 6px;
  padding-right: 6px;
}
</style>
