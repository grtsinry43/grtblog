<script setup lang="ts">
import { NAlert, NButton, NPopconfirm, NSpin, NTag } from 'naive-ui'

import type { StoredAnnualAIReport } from '../model/types'

defineOptions({
  name: 'AnnualAINarrativeSection',
})

defineProps<{
  year: number
  aiAvailable: boolean
  aiReport: StoredAnnualAIReport | null
  aiGenerating: boolean
  aiStageMessage: string
  aiStreamingOpening: string
  aiError: string
}>()

const emit = defineEmits<{
  openAiModal: []
  clearAiReport: []
}>()
</script>

<template>
  <section class="rounded-lg border border-naive-border bg-naive-card p-5 md:p-6">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-base font-semibold text-neutral-800 dark:text-neutral-100">
            {{ year }} 年度 AI 复盘
          </h2>
          <span
            v-if="aiReport && !aiGenerating"
            class="text-xs text-neutral-400"
          >
            {{ aiReport.providerName || 'AI' }} · {{ aiReport.modelId }}
          </span>
        </div>
        <p class="mt-0.5 text-xs text-neutral-400">
          基于本年创作记录与读者互动生成的专属回顾
        </p>
      </div>

      <div
        v-if="aiReport && !aiGenerating"
        class="flex items-center gap-2"
      >
        <NButton
          size="small"
          secondary
          :disabled="!aiAvailable"
          @click="emit('openAiModal')"
        >
          调整风格并重新生成
        </NButton>
        <NPopconfirm @positive-click="emit('clearAiReport')">
          <template #trigger>
            <NButton
              size="small"
              quaternary
              type="error"
            >
              清除报告
            </NButton>
          </template>
          确定清除 {{ year }} 年已保存的 AI 报告吗？统计数据不受影响。
        </NPopconfirm>
      </div>
    </div>

    <NAlert
      v-if="aiError"
      type="error"
      class="mt-4"
      :bordered="false"
    >
      {{ aiError }}
    </NAlert>

    <!-- 后台异步生成中 -->
    <div
      v-if="aiGenerating"
      class="mt-5 flex flex-col gap-3 rounded-md bg-neutral-50/80 p-4 dark:bg-neutral-800/40"
    >
      <div class="flex items-center gap-2.5">
        <NSpin size="small" />
        <span class="text-sm font-medium text-neutral-700 dark:text-neutral-200">
          {{ aiStageMessage || '后台正在撰写年度总结，切页或刷新不会中断…' }}
        </span>
      </div>
      <p
        v-if="aiStreamingOpening"
        class="text-sm leading-relaxed text-neutral-600 dark:text-neutral-300"
      >
        {{ aiStreamingOpening }}
        <span class="ml-1 inline-block h-3.5 w-1.5 animate-pulse bg-primary align-middle" />
      </p>
    </div>

    <!-- 完整 AI 年度报告主体 -->
    <div
      v-else-if="aiReport"
      class="mt-5 flex flex-col gap-6"
    >
      <!-- 关键词 + 卷首寄语 -->
      <div class="rounded-lg bg-neutral-50/80 p-4 md:p-5 dark:bg-neutral-800/40">
        <div
          v-if="aiReport.report.yearKeywords.length > 0"
          class="mb-3 flex flex-wrap items-center gap-2"
        >
          <span class="text-xs font-medium text-neutral-400">年度关键词</span>
          <NTag
            v-for="kw in aiReport.report.yearKeywords"
            :key="kw"
            size="small"
            round
            :bordered="false"
            type="primary"
          >
            {{ kw }}
          </NTag>
        </div>
        <p class="text-[15px] leading-7 text-neutral-700 dark:text-neutral-200">
          {{ aiReport.report.opening }}
        </p>
      </div>

      <!-- 三大深度复盘章节 -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <div class="rounded-lg border border-naive-border p-4">
          <h3 class="text-sm font-semibold text-neutral-800 dark:text-neutral-100">
            创作节奏与年度复盘
          </h3>
          <p class="mt-2.5 text-sm leading-6 text-neutral-600 dark:text-neutral-300">
            {{ aiReport.report.writingNarrative }}
          </p>
        </div>

        <div class="rounded-lg border border-naive-border p-4">
          <h3 class="text-sm font-semibold text-neutral-800 dark:text-neutral-100">
            内容版图与主题演化
          </h3>
          <p class="mt-2.5 text-sm leading-6 text-neutral-600 dark:text-neutral-300">
            {{ aiReport.report.themeEvolution }}
          </p>
        </div>

        <div class="rounded-lg border border-naive-border p-4">
          <h3 class="text-sm font-semibold text-neutral-800 dark:text-neutral-100">
            读者共鸣与社区温度
          </h3>
          <p class="mt-2.5 text-sm leading-6 text-neutral-600 dark:text-neutral-300">
            {{ aiReport.report.audienceResonance }}
          </p>
        </div>
      </div>

      <!-- 年度高光时刻 -->
      <div v-if="aiReport.report.highlights.length > 0">
        <h3 class="text-sm font-semibold text-neutral-800 dark:text-neutral-100">
          年度高光时刻
        </h3>
        <div class="mt-3 grid grid-cols-1 gap-3 md:grid-cols-2">
          <div
            v-for="item in aiReport.report.highlights"
            :key="item.title"
            class="rounded-lg bg-neutral-50/70 p-4 dark:bg-neutral-800/40"
          >
            <div class="text-sm font-medium text-neutral-800 dark:text-neutral-100">
              {{ item.title }}
            </div>
            <p class="mt-1.5 text-xs leading-5 text-neutral-500 dark:text-neutral-400">
              {{ item.note }}
            </p>
          </div>
        </div>
      </div>

      <!-- 来年建议 -->
      <div v-if="aiReport.report.nextYearOutlook.length > 0">
        <h3 class="text-sm font-semibold text-neutral-800 dark:text-neutral-100">
          来年创作与运营建议
        </h3>
        <ul class="mt-2.5 grid grid-cols-1 gap-2 pl-4 text-sm text-neutral-600 md:grid-cols-2 dark:text-neutral-300">
          <li
            v-for="tip in aiReport.report.nextYearOutlook"
            :key="tip"
            class="list-disc leading-6"
          >
            {{ tip }}
          </li>
        </ul>
      </div>

      <!-- 年度结语 -->
      <div
        v-if="aiReport.report.closing"
        class="border-t border-naive-border pt-4 text-sm text-neutral-500 italic dark:text-neutral-400"
      >
        “{{ aiReport.report.closing }}”
      </div>
    </div>

    <!-- 未生成状态 -->
    <div
      v-else
      class="mt-5 flex flex-col items-start justify-between gap-4 rounded-md border border-dashed border-naive-border p-5 sm:flex-row sm:items-center"
    >
      <div class="text-sm text-neutral-600 dark:text-neutral-300">
        <div class="font-medium text-neutral-700 dark:text-neutral-200">
          还没有 {{ year }} 年的 AI 复盘报告
        </div>
        <p class="mt-1 text-xs text-neutral-400">
          结合这一年的文章、手记与评论区声音，为你整理一份专属年度复盘。
        </p>
      </div>
      <NButton
        type="primary"
        size="small"
        @click="emit('openAiModal')"
      >
        生成年度报告
      </NButton>
    </div>
  </section>
</template>
