<script setup lang="ts">
import { NButton, NCard, NEmpty, NPopconfirm, NSpin, NTag } from 'naive-ui'
import { computed } from 'vue'

import type { ExtensionCatalogItem, ExtensionSourceRecord } from '../model/types'
import type { ExtensionKind } from '@shared/extensions'

const props = defineProps<{
  items: ExtensionCatalogItem[]
  sources: ExtensionSourceRecord[]
  loading: boolean
  checking: boolean
  hasSearch: boolean
  grouped?: boolean
  actionExtId: string | null
}>()

const emit = defineEmits<{
  detail: [item: ExtensionCatalogItem]
  install: [item: ExtensionCatalogItem]
  upgrade: [item: ExtensionCatalogItem]
  addSource: []
  checkUpdates: []
}>()

interface ExtensionVisual {
  icon: string
  tone: string
}

const NAME_VISUALS: Record<string, ExtensionVisual> = {
  music: {
    icon: 'ph--music-notes',
    tone: 'bg-emerald-500/12 text-emerald-600 dark:text-emerald-400',
  },
  video: {
    icon: 'ph--play-circle',
    tone: 'bg-rose-500/12 text-rose-600 dark:text-rose-400',
  },
  'github-repo': {
    icon: 'ph--github-logo',
    tone: 'bg-slate-500/12 text-slate-700 dark:text-slate-300',
  },
  chart: {
    icon: 'ph--chart-line-up',
    tone: 'bg-sky-500/12 text-sky-600 dark:text-sky-400',
  },
  compare: {
    icon: 'ph--columns',
    tone: 'bg-indigo-500/12 text-indigo-600 dark:text-indigo-400',
  },
  countdown: {
    icon: 'ph--timer',
    tone: 'bg-amber-500/12 text-amber-600 dark:text-amber-400',
  },
  'media-card': {
    icon: 'ph--film-strip',
    tone: 'bg-purple-500/12 text-purple-600 dark:text-purple-400',
  },
  quiz: {
    icon: 'ph--exam',
    tone: 'bg-teal-500/12 text-teal-600 dark:text-teal-400',
  },
  location: {
    icon: 'ph--map-pin',
    tone: 'bg-cyan-500/12 text-cyan-600 dark:text-cyan-400',
  },
  'vertical-text': {
    icon: 'ph--text-align-right',
    tone: 'bg-stone-500/12 text-stone-700 dark:text-stone-300',
  },
  'drop-cap': {
    icon: 'ph--text-aa',
    tone: 'bg-amber-500/12 text-amber-700 dark:text-amber-400',
  },
  letter: {
    icon: 'ph--envelope-open',
    tone: 'bg-rose-500/12 text-rose-600 dark:text-rose-400',
  },
  reveal: {
    icon: 'ph--magic-wand',
    tone: 'bg-violet-500/12 text-violet-600 dark:text-violet-400',
  },
  festive: {
    icon: 'ph--snowflake',
    tone: 'bg-sky-500/12 text-sky-600 dark:text-sky-400',
  },
  mourning: {
    icon: 'ph--flower-lotus',
    tone: 'bg-neutral-500/12 text-neutral-600 dark:text-neutral-300',
  },
}

function resolveVisual(item: ExtensionCatalogItem): ExtensionVisual {
  const byName = NAME_VISUALS[item.name]
  if (byName) return byName
  switch (item.manifest?.kind) {
    case 'page-effect':
      return { icon: 'ph--paint-brush', tone: 'bg-amber-500/12 text-amber-600 dark:text-amber-400' }
    case 'site-effect':
      return {
        icon: 'ph--globe-hemisphere-west',
        tone: 'bg-sky-500/12 text-sky-600 dark:text-sky-400',
      }
    default:
      return { icon: 'ph--cube', tone: 'bg-primary/12 text-primary' }
  }
}

function kindLabel(kind?: ExtensionKind): string {
  switch (kind) {
    case 'page-effect':
      return '页面效果'
    case 'site-effect':
      return '全站效果'
    case 'block':
      return '内容块'
    default:
      return '扩展'
  }
}

function needsConsent(item: ExtensionCatalogItem): boolean {
  const isolation = item.manifest?.isolation ?? 'shadow'
  const permissions = item.manifest?.permissions ?? []
  return isolation === 'light' || permissions.length > 0
}

interface CatalogShelf {
  key: string
  title: string
  subtitle: string
  icon: string
  items: ExtensionCatalogItem[]
}

const shelves = computed<CatalogShelf[]>(() => {
  if (!props.grouped) {
    return [
      {
        key: 'flat',
        title: '',
        subtitle: '',
        icon: '',
        items: props.items,
      },
    ]
  }

  const blocks = props.items.filter((i) => i.manifest?.kind === 'block')
  const pageEffects = props.items.filter((i) => i.manifest?.kind === 'page-effect')
  const siteEffects = props.items.filter((i) => i.manifest?.kind === 'site-effect')
  const others = props.items.filter(
    (i) =>
      i.manifest?.kind !== 'block' &&
      i.manifest?.kind !== 'page-effect' &&
      i.manifest?.kind !== 'site-effect',
  )

  const result: CatalogShelf[] = []
  if (blocks.length > 0) {
    result.push({
      key: 'block',
      title: '内容块',
      subtitle: '在 Markdown 编辑器中输入 / 即可插入的交互与媒体组件',
      icon: 'ph--cube',
      items: blocks,
    })
  }
  if (pageEffects.length > 0) {
    result.push({
      key: 'page-effect',
      title: '页面效果',
      subtitle: '为单篇文章、手记或页面叠加排版样式与阅读氛围',
      icon: 'ph--paint-brush',
      items: pageEffects,
    })
  }
  if (siteEffects.length > 0) {
    result.push({
      key: 'site-effect',
      title: '全站效果',
      subtitle: '按时间与路由增量加载的全站氛围装饰，支持访客一键关闭',
      icon: 'ph--globe-hemisphere-west',
      items: siteEffects,
    })
  }
  if (others.length > 0) {
    result.push({
      key: 'other',
      title: '其他扩展',
      subtitle: '',
      icon: 'ph--squares-four',
      items: others,
    })
  }
  return result
})
</script>

<template>
  <NSpin :show="loading || checking">
    <NCard
      v-if="!loading && sources.length === 0"
      :bordered="false"
    >
      <NEmpty
        description="尚未添加任何扩展源，添加一个即可浏览和安装扩展"
        class="py-12"
      >
        <template #extra>
          <NButton
            type="primary"
            @click="emit('addSource')"
          >
            添加扩展源
          </NButton>
        </template>
      </NEmpty>
    </NCard>

    <NCard
      v-else-if="!loading && items.length === 0"
      :bordered="false"
    >
      <NEmpty
        :description="hasSearch ? '没有找到匹配的扩展' : '当前扩展源尚未拉取到扩展目录'"
        class="py-12"
      >
        <template
          v-if="!hasSearch"
          #extra
        >
          <NButton
            type="primary"
            :loading="checking"
            @click="emit('checkUpdates')"
          >
            拉取扩展目录
          </NButton>
        </template>
      </NEmpty>
    </NCard>

    <div
      v-else
      class="flex flex-col gap-7"
    >
      <section
        v-for="shelf in shelves"
        :key="shelf.key"
        class="flex flex-col gap-3.5"
      >
        <!-- Shelf Heading (only in grouped mode) -->
        <div
          v-if="shelf.title"
          class="flex flex-wrap items-baseline justify-between gap-2 px-0.5"
        >
          <div class="flex items-center gap-2">
            <span
              class="iconify text-base text-primary"
              :class="shelf.icon"
            />
            <h2 class="text-base font-semibold">{{ shelf.title }}</h2>
            <span class="text-xs text-naive-text3">{{ shelf.items.length }}</span>
          </div>
          <span
            v-if="shelf.subtitle"
            class="text-xs text-naive-text3"
          >
            {{ shelf.subtitle }}
          </span>
        </div>

        <!-- Extension Cards Grid -->
        <div class="grid grid-cols-1 gap-3.5 md:grid-cols-2 xl:grid-cols-3">
          <div
            v-for="item in shelf.items"
            :key="`${item.sourceId}:${item.extId || item.name}`"
            role="button"
            tabindex="0"
            class="group flex cursor-pointer flex-col justify-between gap-3 rounded-naive border border-naive-border bg-naive-card p-4 transition-all duration-200 hover:border-primary/45 hover:shadow-sm"
            @click="emit('detail', item)"
            @keydown.enter="emit('detail', item)"
          >
            <div class="flex flex-col gap-2.5">
              <!-- Card Top: Icon + Name + Primary Action -->
              <div class="flex items-start justify-between gap-3">
                <div class="flex min-w-0 items-center gap-3">
                  <div
                    class="flex h-11 w-11 shrink-0 items-center justify-center rounded-naive transition-transform duration-200 group-hover:scale-105"
                    :class="resolveVisual(item).tone"
                  >
                    <span
                      class="iconify text-[22px]"
                      :class="resolveVisual(item).icon"
                    />
                  </div>
                  <div class="min-w-0">
                    <div class="flex items-center gap-1.5">
                      <span class="truncate text-[15px] font-semibold">
                        {{ item.manifest?.displayName || item.name }}
                      </span>
                      <span
                        v-if="item.sourceTrust === 'official'"
                        class="iconify shrink-0 text-sm text-primary ph--seal-check-fill"
                        title="官方精选扩展"
                      />
                    </div>
                    <div class="mt-0.5 flex items-center gap-1.5 text-xs text-naive-text3">
                      <span class="truncate">{{ item.manifest?.author || item.sourceName }}</span>
                      <span v-if="item.manifest?.version">·</span>
                      <span
                        v-if="item.manifest?.version"
                        class="font-mono text-[11px]"
                      >
                        {{
                          item.installed && item.installedVersion && item.hasUpdate
                            ? `v${item.installedVersion} → v${item.manifest.version}`
                            : `v${item.manifest.version}`
                        }}
                      </span>
                    </div>
                  </div>
                </div>

                <!-- Right Action Pill (stop propagation so clicking button doesn't open drawer) -->
                <div
                  class="shrink-0"
                  @click.stop
                >
                  <NTag
                    v-if="item.installed && !item.hasUpdate"
                    size="small"
                    type="success"
                    :bordered="false"
                    round
                  >
                    已安装
                  </NTag>

                  <template v-else-if="item.valid && !item.conflictWithOtherSource">
                    <NPopconfirm
                      v-if="needsConsent(item)"
                      positive-text="确认授权并继续"
                      negative-text="取消"
                      @positive-click="
                        item.installed ? emit('upgrade', item) : emit('install', item)
                      "
                    >
                      <template #trigger>
                        <NButton
                          size="small"
                          :type="item.installed ? 'warning' : 'primary'"
                          secondary
                          round
                          :loading="actionExtId === item.extId"
                        >
                          {{ item.installed ? '更新' : '获取' }}
                        </NButton>
                      </template>
                      该扩展需要页面运行权限，请确认来自你信任的作者后再继续。
                    </NPopconfirm>
                    <NButton
                      v-else
                      size="small"
                      :type="item.installed ? 'warning' : 'primary'"
                      secondary
                      round
                      :loading="actionExtId === item.extId"
                      @click="item.installed ? emit('upgrade', item) : emit('install', item)"
                    >
                      {{ item.installed ? '更新' : '获取' }}
                    </NButton>
                  </template>
                </div>
              </div>

              <!-- Description / Status -->
              <p
                v-if="!item.valid"
                class="line-clamp-2 text-xs leading-relaxed text-[var(--error-color)]"
              >
                该扩展包未通过校验，暂不可安装（点击查看详情）
              </p>
              <p
                v-else-if="item.conflictWithOtherSource"
                class="line-clamp-2 text-xs leading-relaxed text-[var(--warning-color)]"
              >
                已通过其他扩展源安装同名扩展，为避免冲突已禁用操作
              </p>
              <p
                v-else
                class="line-clamp-2 min-h-[2.6em] text-[13px] leading-relaxed text-[var(--text-color-2)]"
              >
                {{ item.manifest?.description || '暂无扩展简介' }}
              </p>
            </div>

            <!-- Quiet Card Footer Meta -->
            <div class="flex items-center justify-between gap-2 pt-1 text-[11px] text-naive-text3">
              <div class="flex items-center gap-1.5">
                <span class="rounded-naive-sm bg-[var(--action-color)] px-2 py-0.5">
                  {{ kindLabel(item.manifest?.kind) }}
                </span>
                <span
                  v-if="item.sourceTrust !== 'official'"
                  class="rounded-naive-sm bg-amber-500/10 px-2 py-0.5 text-amber-600 dark:text-amber-400"
                >
                  第三方
                </span>
                <span
                  v-if="item.valid && needsConsent(item)"
                  class="rounded-naive-sm bg-amber-500/10 px-2 py-0.5 text-amber-600 dark:text-amber-400"
                >
                  需授权
                </span>
              </div>

              <span
                class="inline-flex items-center gap-0.5 opacity-0 transition-opacity group-hover:opacity-100"
              >
                详情
                <span class="iconify text-xs ph--caret-right" />
              </span>
            </div>
          </div>
        </div>
      </section>
    </div>
  </NSpin>
</template>

<style scoped></style>
