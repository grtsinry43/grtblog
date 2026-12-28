<script setup lang="ts">
import { NTag } from 'naive-ui'
import { computed } from 'vue'

import type { FaviconOutputFormat, FaviconOutputSize } from '../model/types'

const props = defineProps<{
  previewUrl: string
  estimatedBytes: number
  outputSize: FaviconOutputSize
  outputFormat: FaviconOutputFormat
  siteLabel?: string
}>()

const formattedSize = computed(() => {
  if (!props.estimatedBytes) return '—'
  if (props.estimatedBytes < 1024) return `${props.estimatedBytes} B`
  return `${(props.estimatedBytes / 1024).toFixed(1)} KB`
})

const formatLabel = computed(() => (props.outputFormat === 'image/webp' ? 'WebP' : 'PNG'))
const tabTitle = computed(() => props.siteLabel?.trim() || '我的博客 - GrtBlog')
</script>

<template>
  <div class="preview-card flex flex-col gap-3">
    <div class="flex items-center justify-between gap-2">
      <span class="text-xs font-semibold">实时效果预览</span>
      <div class="flex items-center gap-1.5">
        <NTag
          size="tiny"
          :bordered="false"
        >
          {{ outputSize }}×{{ outputSize }} {{ formatLabel }}
        </NTag>
        <NTag
          size="tiny"
          :bordered="false"
          :type="estimatedBytes > 0 && estimatedBytes <= 25 * 1024 ? 'success' : 'warning'"
        >
          {{ formattedSize }}
        </NTag>
      </div>
    </div>

    <div class="flex items-center gap-4">
      <div
        class="checkerboard flex h-20 w-20 shrink-0 items-center justify-center rounded-lg border border-neutral-200 dark:border-neutral-700"
      >
        <img
          v-if="previewUrl"
          :src="previewUrl"
          alt="Favicon preview"
          class="h-16 w-16 object-contain"
        />
        <span
          v-else
          class="text-xs text-neutral-400"
          >暂无</span
        >
      </div>

      <div class="flex min-w-0 flex-1 flex-col gap-2">
        <!-- Light browser tab mock -->
        <div
          class="flex items-center gap-2 rounded-t-md border border-neutral-200 bg-white px-2.5 py-1.5 text-neutral-800 shadow-xs"
        >
          <img
            v-if="previewUrl"
            :src="previewUrl"
            alt=""
            class="h-4 w-4 shrink-0 object-contain"
          />
          <span
            v-else
            class="h-4 w-4 shrink-0 rounded-full bg-neutral-200"
          />
          <span class="truncate text-xs">{{ tabTitle }}</span>
          <span class="ml-auto text-[10px] text-neutral-400">浅色标签</span>
        </div>

        <!-- Dark browser tab mock -->
        <div
          class="flex items-center gap-2 rounded-t-md border border-neutral-700 bg-neutral-900 px-2.5 py-1.5 text-neutral-100"
        >
          <img
            v-if="previewUrl"
            :src="previewUrl"
            alt=""
            class="h-4 w-4 shrink-0 object-contain"
          />
          <span
            v-else
            class="h-4 w-4 shrink-0 rounded-full bg-neutral-700"
          />
          <span class="truncate text-xs">{{ tabTitle }}</span>
          <span class="ml-auto text-[10px] text-neutral-500">深色标签</span>
        </div>
      </div>
    </div>

    <div
      class="flex items-center justify-between border-t border-neutral-200/70 pt-2.5 dark:border-neutral-700/70"
    >
      <div class="flex items-center gap-3">
        <div class="flex items-center gap-1.5 text-[11px] text-neutral-500">
          <span
            class="checkerboard inline-flex h-6 w-6 items-center justify-center rounded border border-neutral-200 dark:border-neutral-700"
          >
            <img
              v-if="previewUrl"
              :src="previewUrl"
              alt=""
              class="h-4 w-4 object-contain"
            />
          </span>
          <span>16px</span>
        </div>
        <div class="flex items-center gap-1.5 text-[11px] text-neutral-500">
          <span
            class="checkerboard inline-flex h-9 w-9 items-center justify-center rounded border border-neutral-200 dark:border-neutral-700"
          >
            <img
              v-if="previewUrl"
              :src="previewUrl"
              alt=""
              class="h-8 w-8 object-contain"
            />
          </span>
          <span>32px</span>
        </div>
      </div>
      <span class="text-[11px] text-neutral-400">导出后生成独立 /uploads/ 链接</span>
    </div>
  </div>
</template>

<style scoped>
.preview-card {
  border: 1px solid rgba(128, 128, 128, 0.16);
  border-radius: 10px;
  padding: 12px 14px;
}

.checkerboard {
  background-color: #f5f5f4;
  background-image:
    linear-gradient(45deg, rgba(0, 0, 0, 0.06) 25%, transparent 25%),
    linear-gradient(-45deg, rgba(0, 0, 0, 0.06) 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, rgba(0, 0, 0, 0.06) 75%),
    linear-gradient(-45deg, transparent 75%, rgba(0, 0, 0, 0.06) 75%);
  background-size: 12px 12px;
  background-position:
    0 0,
    0 6px,
    6px -6px,
    -6px 0;
}
</style>
