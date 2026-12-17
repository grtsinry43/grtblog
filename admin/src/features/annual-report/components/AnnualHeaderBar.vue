<script setup lang="ts">
import { NButton, NDropdown, NSelect, NSpace } from 'naive-ui'
import { computed } from 'vue'

import type { DropdownOption } from 'naive-ui'

defineOptions({
  name: 'AnnualHeaderBar',
})

const props = defineProps<{
  years: number[]
  selectedYear: number
  loading: boolean
  hasReport: boolean
  hasAIReport: boolean
  aiAvailable: boolean
  aiGenerating: boolean
}>()

const emit = defineEmits<{
  'update:year': [year: number]
  openAiModal: []
  copyMarkdown: []
  downloadMarkdown: []
  refresh: []
}>()

const yearOptions = computed(() =>
  props.years.map((y) => ({
    label: `${y} 年度`,
    value: y,
  })),
)

const exportOptions: DropdownOption[] = [
  { label: '复制 Markdown', key: 'copy' },
  { label: '下载 .md 文件', key: 'download' },
]

function handleExportSelect(key: string) {
  if (key === 'copy') {
    emit('copyMarkdown')
  } else if (key === 'download') {
    emit('downloadMarkdown')
  }
}
</script>

<template>
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div class="flex items-center gap-3">
      <div>
        <h1 class="text-xl font-semibold text-neutral-800 dark:text-neutral-100">
          年度运营总结
        </h1>
        <p class="mt-0.5 text-xs text-neutral-500 dark:text-neutral-400">
          回顾这一年的创作节奏、内容版图与读者互动
        </p>
      </div>
    </div>

    <NSpace
      align="center"
      :size="10"
    >
      <NSelect
        :value="selectedYear"
        :options="yearOptions"
        :disabled="loading || aiGenerating"
        size="small"
        class="w-32"
        @update:value="(val: number) => emit('update:year', val)"
      />

      <NButton
        size="small"
        secondary
        :loading="loading"
        :disabled="aiGenerating"
        @click="emit('refresh')"
      >
        刷新数据
      </NButton>

      <NDropdown
        trigger="click"
        :options="exportOptions"
        @select="handleExportSelect"
      >
        <NButton
          size="small"
          secondary
          :disabled="!hasReport"
        >
          导出 Markdown
        </NButton>
      </NDropdown>

      <NButton
        v-if="aiAvailable"
        size="small"
        type="primary"
        :loading="aiGenerating"
        :disabled="!hasReport"
        @click="emit('openAiModal')"
      >
        {{ hasAIReport ? '重新定制 AI 总结' : 'AI 定制年度报告' }}
      </NButton>
    </NSpace>
  </div>
</template>
