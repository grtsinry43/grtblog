<script setup lang="ts">
import { computed } from 'vue'

import type { DeterministicAnnualData, YoYDelta } from '../model/types'

defineOptions({
  name: 'AnnualHeroOverview',
})

const props = defineProps<{
  data: DeterministicAnnualData
}>()

interface StatCard {
  label: string
  value: string
  sub: string
  yoy?: YoYDelta
}

function formatNum(n: number): string {
  return n.toLocaleString('zh-CN')
}

function formatYoYBadge(
  delta?: YoYDelta,
): { text: string; positive: boolean; neutral: boolean } | null {
  if (!delta || !props.data.yoy.hasPreviousYear) return null
  if (delta.diff === 0) {
    return { text: '持平', positive: false, neutral: true }
  }
  const sign = delta.diff > 0 ? '+' : ''
  if (typeof delta.percent === 'number') {
    return {
      text: `${sign}${delta.percent}%`,
      positive: delta.diff > 0,
      neutral: false,
    }
  }
  return {
    text: `${sign}${formatNum(delta.diff)}`,
    positive: delta.diff > 0,
    neutral: false,
  }
}

const statCards = computed<StatCard[]>(() => {
  const { overview, yoy, mostActiveMonth } = props.data
  const totalPosts = overview.articles + overview.moments + overview.thinkings
  return [
    {
      label: '全年创作产出',
      value: `${formatNum(totalPosts)} 篇/条`,
      sub: `文章 ${overview.articles} · 手记 ${overview.moments} · 思考 ${overview.thinkings}`,
      yoy: yoy.articles,
    },
    {
      label: '累计创作字数',
      value: formatNum(overview.totalWords),
      sub: `活跃 ${overview.activeDays} 天${mostActiveMonth > 0 ? ` · 最高产 ${mostActiveMonth} 月` : ''}`,
      yoy: yoy.totalWords,
    },
    {
      label: '全年浏览量 (PV)',
      value: formatNum(overview.totalPV),
      sub: `独立访客 UV ${formatNum(overview.totalUV)}`,
      yoy: yoy.totalPV,
    },
    {
      label: '读者互动',
      value: `${formatNum(overview.totalComments)} 评论`,
      sub: `获赞 ${formatNum(overview.totalLikes)} · 新增友链 ${overview.newFriendLinks}`,
      yoy: yoy.totalComments,
    },
  ]
})
</script>

<template>
  <section class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
    <div
      v-for="card in statCards"
      :key="card.label"
      class="rounded-lg border border-naive-border bg-naive-card p-4 transition-[background-color,border-color]"
    >
      <div class="flex items-center justify-between gap-2">
        <span class="text-xs text-neutral-500 dark:text-neutral-400">
          {{ card.label }}
        </span>
        <span
          v-if="formatYoYBadge(card.yoy)"
          class="rounded px-1.5 py-0.5 text-[11px] font-medium"
          :class="
            formatYoYBadge(card.yoy)!.neutral
              ? 'bg-neutral-100 text-neutral-500 dark:bg-neutral-800 dark:text-neutral-400'
              : formatYoYBadge(card.yoy)!.positive
                ? 'bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400'
                : 'bg-amber-50 text-amber-600 dark:bg-amber-950/60 dark:text-amber-400'
          "
        >
          同比 {{ formatYoYBadge(card.yoy)!.text }}
        </span>
      </div>
      <div class="mt-2 text-2xl font-semibold tracking-tight text-neutral-800 dark:text-neutral-100">
        {{ card.value }}
      </div>
      <div class="mt-1.5 text-xs text-neutral-400 dark:text-neutral-500">
        {{ card.sub }}
      </div>
    </div>
  </section>
</template>
