<script setup lang="ts">
import { NEmpty, NTag } from 'naive-ui'

import type { DeterministicAnnualData } from '../model/types'

defineOptions({
  name: 'AnnualHighlightsGrid',
})

defineProps<{
  data: DeterministicAnnualData
}>()

function formatNum(n: number): string {
  return n.toLocaleString('zh-CN')
}
</script>

<template>
  <section class="grid grid-cols-1 gap-4 xl:grid-cols-12">
    <!-- 热门文章与手记 -->
    <div class="rounded-lg border border-naive-border bg-naive-card p-5 xl:col-span-7">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-medium text-neutral-700 dark:text-neutral-200">
          年度热门内容
        </h2>
        <span
          v-if="data.longestArticle"
          class="text-xs text-neutral-400"
        >
          最长篇幅：{{ formatNum(data.longestArticle.words) }} 字
        </span>
      </div>

      <div
        v-if="data.topArticles.length > 0"
        class="mt-4 flex flex-col gap-2.5"
      >
        <div
          v-for="(item, index) in data.topArticles"
          :key="`article-${item.id}`"
          class="flex items-center justify-between gap-3 rounded-md bg-neutral-50/70 px-3 py-2.5 dark:bg-neutral-800/40"
        >
          <div class="flex min-w-0 items-center gap-2.5">
            <span
              class="flex h-5 w-5 shrink-0 items-center justify-center rounded text-xs font-semibold"
              :class="
                index === 0
                  ? 'bg-primary/15 text-primary'
                  : 'bg-neutral-200/70 text-neutral-500 dark:bg-neutral-700 dark:text-neutral-300'
              "
            >
              {{ index + 1 }}
            </span>
            <span class="truncate text-sm font-medium text-neutral-700 dark:text-neutral-200">
              {{ item.title }}
            </span>
          </div>
          <div class="flex shrink-0 items-center gap-3 text-xs text-neutral-400">
            <span>{{ formatNum(item.views) }} 阅读</span>
            <span>{{ formatNum(item.likes) }} 赞</span>
            <span>{{ formatNum(item.comments) }} 评</span>
          </div>
        </div>
      </div>
      <NEmpty
        v-else
        class="py-8"
        description="该年份暂无已发布文章"
      />

      <div
        v-if="data.topMoments.length > 0"
        class="mt-5 border-t border-naive-border pt-4"
      >
        <div class="mb-2.5 text-xs font-medium text-neutral-500 dark:text-neutral-400">
          热门手记
        </div>
        <div class="flex flex-col gap-2">
          <div
            v-for="item in data.topMoments.slice(0, 3)"
            :key="`moment-${item.id}`"
            class="flex items-center justify-between gap-3 text-xs"
          >
            <span class="truncate text-neutral-600 dark:text-neutral-300">{{ item.title }}</span>
            <span class="shrink-0 text-neutral-400">{{ formatNum(item.views) }} 阅读</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 内容版图与活跃读者 -->
    <div class="flex flex-col gap-4 xl:col-span-5">
      <div class="rounded-lg border border-naive-border bg-naive-card p-5">
        <h2 class="text-base font-medium text-neutral-700 dark:text-neutral-200">
          内容版图与高频标签
        </h2>

        <div
          v-if="data.topCategories.length > 0"
          class="mt-3"
        >
          <div class="mb-2 text-xs text-neutral-400">主要分类</div>
          <div class="flex flex-wrap gap-2">
            <NTag
              v-for="cat in data.topCategories"
              :key="cat.name"
              size="small"
              :bordered="false"
            >
              {{ cat.name }} · {{ cat.count }}
            </NTag>
          </div>
        </div>

        <div
          v-if="data.topTags.length > 0"
          class="mt-4"
        >
          <div class="mb-2 text-xs text-neutral-400">高频标签</div>
          <div class="flex flex-wrap gap-2">
            <NTag
              v-for="tag in data.topTags"
              :key="tag.name"
              size="small"
              round
              :bordered="false"
              type="info"
            >
              #{{ tag.name }} ({{ tag.count }})
            </NTag>
          </div>
        </div>

        <NEmpty
          v-if="data.topCategories.length === 0 && data.topTags.length === 0"
          class="py-6"
          description="暂无分类与标签数据"
        />
      </div>

      <div class="rounded-lg border border-naive-border bg-naive-card p-5">
        <h2 class="text-base font-medium text-neutral-700 dark:text-neutral-200">
          年度活跃读者
        </h2>
        <div
          v-if="data.topCommenters.length > 0"
          class="mt-3 flex flex-wrap gap-2"
        >
          <div
            v-for="reader in data.topCommenters"
            :key="reader.nickName"
            class="flex items-center gap-1.5 rounded-full border border-naive-border px-3 py-1 text-xs"
          >
            <span class="font-medium text-neutral-700 dark:text-neutral-200">
              {{ reader.nickName }}
            </span>
            <span class="text-neutral-400">{{ reader.count }} 条</span>
          </div>
        </div>
        <NEmpty
          v-else
          class="py-5"
          description="该年份暂无读者评论记录"
        />
      </div>
    </div>
  </section>
</template>
