<script setup lang="ts">
import { NButton, NInput, NInputGroup } from 'naive-ui'
import { shallowRef } from 'vue'

import ImagePickerModal from '@/components/image-picker/ImagePickerModal.vue'

import FaviconStudioModal from './FaviconStudioModal.vue'

defineProps<{
  value: string | null
}>()

const emit = defineEmits<{
  'update:value': [value: string | null]
}>()

const pickerVisible = shallowRef(false)
const studioVisible = shallowRef(false)

function handleInput(val: string | null) {
  emit('update:value', val || null)
}

function handleSelect(url: string) {
  emit('update:value', url)
}
</script>

<template>
  <div class="w-full">
    <NInputGroup>
      <NInput
        :value="value"
        placeholder="Favicon 图片 URL（推荐使用工坊生成独立小体积图标）"
        @update:value="handleInput"
      >
        <template #prefix><div class="iconify ph--image" /></template>
      </NInput>
      <NButton
        style="padding: 0 10px"
        title="从媒体库选择"
        @click="pickerVisible = true"
      >
        <template #icon><div class="iconify ph--folder-open" /></template>
      </NButton>
      <NButton
        type="primary"
        secondary
        @click="studioVisible = true"
      >
        <template #icon><div class="iconify ph--magic-wand" /></template>
        制作 / 风格化
      </NButton>
    </NInputGroup>

    <div
      v-if="value"
      class="mt-2.5 flex items-center gap-3 rounded-lg border border-current/10 px-3 py-2"
    >
      <div
        class="favicon-checker flex h-12 w-12 shrink-0 items-center justify-center rounded-md border border-current/10"
      >
        <img
          :src="value"
          alt="Favicon preview"
          class="h-10 w-10 object-contain"
        />
      </div>
      <div class="flex min-w-0 flex-1 flex-col gap-1">
        <div class="flex items-center gap-2 text-xs">
          <img
            :src="value"
            alt=""
            class="h-4 w-4 shrink-0 object-contain"
          />
          <span class="truncate text-neutral-600 dark:text-neutral-300">标签页 16px 预览</span>
        </div>
        <div class="truncate font-mono text-[11px] text-neutral-400">
          {{ value }}
        </div>
      </div>
    </div>

    <ImagePickerModal
      v-model:show="pickerVisible"
      @select="handleSelect"
    />

    <FaviconStudioModal
      v-model:show="studioVisible"
      :initial-url="value"
      @applied="handleSelect"
    />
  </div>
</template>

<style scoped>
.favicon-checker {
  background-color: #f5f5f4;
  background-image:
    linear-gradient(45deg, rgba(0, 0, 0, 0.06) 25%, transparent 25%),
    linear-gradient(-45deg, rgba(0, 0, 0, 0.06) 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, rgba(0, 0, 0, 0.06) 75%),
    linear-gradient(-45deg, transparent 75%, rgba(0, 0, 0, 0.06) 75%);
  background-size: 10px 10px;
  background-position:
    0 0,
    0 5px,
    5px -5px,
    -5px 0;
}
</style>
