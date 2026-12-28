<script setup lang="ts">
import {
  NAlert,
  NButton,
  NCard,
  NEmpty,
  NModal,
  NSpin,
  NUpload,
  type UploadFileInfo,
  useMessage,
} from 'naive-ui'
import { shallowRef, watch } from 'vue'

import ImagePickerModal from '@/components/image-picker/ImagePickerModal.vue'

import { useFaviconStudio } from '../composables/useFaviconStudio'

import FaviconCropperPane from './FaviconCropperPane.vue'
import FaviconPreviewPane from './FaviconPreviewPane.vue'
import FaviconStyleControls from './FaviconStyleControls.vue'

const props = defineProps<{
  show: boolean
  initialUrl?: string | null
}>()

const emit = defineEmits<{
  'update:show': [value: boolean]
  applied: [url: string]
}>()

const message = useMessage()
const pickerVisible = shallowRef(false)

const {
  sourceImageUrl,
  sourceLoading,
  sourceError,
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
} = useFaviconStudio({ message })

function handleLocalUpload({ file }: { file: UploadFileInfo }) {
  if (!file.file) return
  loadFromFile(file.file)
}

function handlePickerSelect(url: string) {
  void loadFromUrl(url)
}

function handleLoadCurrent() {
  if (props.initialUrl) {
    void loadFromUrl(props.initialUrl)
  }
}

async function handleApply() {
  const uploadedUrl = await exportAndUpload()
  if (!uploadedUrl) return
  emit('applied', uploadedUrl)
  emit('update:show', false)
}

function handleClose() {
  if (exporting.value) return
  emit('update:show', false)
}

watch(
  () => props.show,
  (visible) => {
    if (visible) {
      if (!sourceImageUrl.value && props.initialUrl) {
        void loadFromUrl(props.initialUrl)
      }
    } else {
      resetSession()
    }
  },
)
</script>

<template>
  <NModal
    :show="show"
    :mask-closable="false"
    style="width: 980px; max-width: 95vw"
    @update:show="emit('update:show', $event)"
  >
    <NCard
      title="Favicon 裁剪与风格化工坊"
      :closable="!exporting"
      @close="handleClose"
    >
      <template #header-extra>
        <div class="flex flex-wrap items-center gap-2">
          <NUpload
            :show-file-list="false"
            accept="image/*"
            :custom-request="({ file }) => handleLocalUpload({ file })"
          >
            <NButton
              size="small"
              secondary
            >
              <template #icon><div class="iconify ph--upload-simple" /></template>
              本地上传
            </NButton>
          </NUpload>

          <NButton
            size="small"
            secondary
            @click="pickerVisible = true"
          >
            <template #icon><div class="iconify ph--images" /></template>
            媒体库选图
          </NButton>

          <NButton
            v-if="initialUrl"
            size="small"
            quaternary
            :loading="sourceLoading"
            @click="handleLoadCurrent"
          >
            载入当前图标
          </NButton>

          <NButton
            size="small"
            quaternary
            @click="resetOptions"
          >
            重置参数
          </NButton>
        </div>
      </template>

      <NSpin :show="sourceLoading">
        <NAlert
          v-if="sourceError"
          type="warning"
          class="mb-4"
        >
          {{ sourceError }}
        </NAlert>

        <div
          v-if="sourceImageUrl"
          class="grid grid-cols-1 gap-5 lg:grid-cols-12"
        >
          <div class="flex flex-col gap-4 lg:col-span-5">
            <FaviconCropperPane
              :image-url="sourceImageUrl"
              @crop-change="setCroppedCanvas"
            />
            <FaviconPreviewPane
              :preview-url="previewDataUrl"
              :estimated-bytes="estimatedBytes"
              :output-size="options.outputSize"
              :output-format="options.outputFormat"
            />
          </div>

          <div class="lg:col-span-7">
            <FaviconStyleControls
              :options="options"
              @patch="patchOptions"
            />
          </div>
        </div>

        <div
          v-else
          class="flex flex-col items-center justify-center rounded-lg border border-dashed border-neutral-300 py-14 dark:border-neutral-700"
        >
          <NEmpty description="先选择一张图片作为 Favicon 底图，支持裁剪、压缩与多种风格化后处理">
            <template #extra>
              <div class="flex items-center gap-2">
                <NUpload
                  :show-file-list="false"
                  accept="image/*"
                  :custom-request="({ file }) => handleLocalUpload({ file })"
                >
                  <NButton type="primary">
                    <template #icon><div class="iconify ph--upload-simple" /></template>
                    本地上传图片
                  </NButton>
                </NUpload>
                <NButton @click="pickerVisible = true">
                  <template #icon><div class="iconify ph--images" /></template>
                  从媒体库选择
                </NButton>
              </div>
            </template>
          </NEmpty>
        </div>
      </NSpin>

      <template #footer>
        <div class="flex items-center justify-between gap-3">
          <span class="text-xs text-neutral-500">
            会上传生成一份独立的 Favicon 静态文件，不会覆盖原头像或原图
          </span>
          <div class="flex items-center gap-2">
            <NButton
              :disabled="exporting"
              @click="handleClose"
            >
              取消
            </NButton>
            <NButton
              type="primary"
              :disabled="!previewDataUrl"
              :loading="exporting"
              @click="handleApply"
            >
              导出并应用为独立 Favicon
            </NButton>
          </div>
        </div>
      </template>
    </NCard>
  </NModal>

  <ImagePickerModal
    v-model:show="pickerVisible"
    @select="handlePickerSelect"
  />
</template>
