<script setup lang="ts">
import { NAlert, NButton, NInput, NSwitch, NTag } from 'naive-ui'
import { computed, ref } from 'vue'

import {
  useExtensionSettingsQuery,
  useInstalledExtensionsQuery,
} from '../composables/use-extensions-query'
import {
  INLINE_JS_STARTER_TEMPLATE,
  MAX_CONTENT_PAGE_EFFECTS,
  addPageEffect,
  clearInlineJs,
  clonePresentation,
  movePageEffect,
  removePageEffect,
  updatePageEffectParam,
} from '../model/presentation'

import PresentationCodeEditor from './PresentationCodeEditor.vue'

import type { ContentPresentation, ExtensionParamDefinition } from '@shared/extensions'

const props = defineProps<{
  modelValue: ContentPresentation | null
}>()

const emit = defineEmits<{
  'update:modelValue': [value: ContentPresentation]
}>()

const { extensions } = useInstalledExtensionsQuery()
const { settings } = useExtensionSettingsQuery()

const isDeveloperMode = computed(() => settings.value.mode === 'developer')
const codeTab = ref<'css' | 'js'>('css')

const current = computed(() => clonePresentation(props.modelValue))
const effects = computed(() => current.value.effects ?? [])
const inlineCss = computed(() => current.value.inline?.css ?? '')
const inlineJs = computed(() => current.value.inline?.js ?? '')

const installedPageEffects = computed(() =>
  extensions.value.filter((ext) => ext.enabled && ext.kind === 'page-effect'),
)

const extById = computed(() => {
  const map = new Map<string, (typeof installedPageEffects.value)[number]>()
  for (const ext of installedPageEffects.value) {
    map.set(ext.extId, ext)
  }
  return map
})

const activeEffectIndexById = computed(() => {
  const map = new Map<string, number>()
  effects.value.forEach((eff, idx) => {
    map.set(eff.use, idx)
  })
  return map
})

const orphanedEffects = computed(() =>
  effects.value.map((eff, idx) => ({ eff, idx })).filter(({ eff }) => !extById.value.has(eff.use)),
)

const configurableActiveEffects = computed(() =>
  effects.value
    .map((eff, idx) => ({
      eff,
      idx,
      params: getParamDefs(eff.use),
      title: getEffectTitle(eff.use),
    }))
    .filter((item) => item.params.length > 0 || effects.value.length > 1),
)

function getParamDefs(extId: string): ExtensionParamDefinition[] {
  return extById.value.get(extId)?.manifest?.params ?? []
}

function getEffectTitle(extId: string): string {
  return extById.value.get(extId)?.manifest?.displayName || extId
}

function handleToggleEffect(extId: string) {
  const existingIdx = activeEffectIndexById.value.get(extId)
  if (existingIdx !== undefined) {
    emit('update:modelValue', removePageEffect(current.value, existingIdx))
    return
  }
  if (effects.value.length >= MAX_CONTENT_PAGE_EFFECTS) return
  const defs = getParamDefs(extId)
  emit('update:modelValue', addPageEffect(current.value, extId, defs))
}

function handleRemoveEffect(index: number) {
  emit('update:modelValue', removePageEffect(current.value, index))
}

function handleMoveEffect(index: number, direction: -1 | 1) {
  emit('update:modelValue', movePageEffect(current.value, index, direction))
}

function handleParamChange(index: number, key: string, value: string) {
  emit('update:modelValue', updatePageEffectParam(current.value, index, key, value))
}

function handleCssChange(css: string) {
  const next = clonePresentation(current.value)
  next.inline = { css, js: next.inline?.js ?? '' }
  emit('update:modelValue', next)
}

function handleJsChange(js: string) {
  const next = clonePresentation(current.value)
  next.inline = { css: next.inline?.css ?? '', js }
  emit('update:modelValue', next)
}

function handleInsertJsTemplate() {
  handleJsChange(INLINE_JS_STARTER_TEMPLATE)
}

function handleClearCss() {
  handleCssChange('')
}

function handleClearJs() {
  emit('update:modelValue', clearInlineJs(current.value))
}

function isSwitchTruthy(raw: string | undefined, defaultVal?: string): boolean {
  const v = (raw ?? defaultVal ?? '').trim().toLowerCase()
  return v !== '' && v !== 'false' && v !== '0' && v !== 'off'
}
</script>

<template>
  <div class="h-full overflow-y-auto px-6 py-6">
    <div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <!-- 1. 页面效果 -->
      <section class="flex flex-col gap-3">
        <div class="flex items-baseline justify-between gap-2">
          <div class="flex items-center gap-2">
            <h3 class="text-sm font-medium">页面效果</h3>
            <span class="text-xs text-[var(--text-color-3)]">
              已选 {{ effects.length }} / {{ MAX_CONTENT_PAGE_EFFECTS }}
            </span>
          </div>
          <span class="text-xs text-[var(--text-color-3)]">点击卡片即可启用或取消</span>
        </div>

        <div
          v-if="installedPageEffects.length === 0"
          class="flex items-center gap-2 rounded-naive border border-dashed border-naive-border px-4 py-3 text-xs text-naive-text3"
        >
          <span class="iconify text-sm ph--info" />
          <span
            >尚未安装页面效果扩展，可前往「扩展市场」安装（如首字下沉、信笺纸张、竖排古文）。</span
          >
        </div>

        <div
          v-else
          class="grid grid-cols-1 gap-2.5 sm:grid-cols-2"
        >
          <button
            v-for="ext in installedPageEffects"
            :key="ext.extId"
            type="button"
            class="group flex items-start justify-between gap-3 rounded-naive border px-3.5 py-2.5 text-left transition-colors"
            :class="[
              activeEffectIndexById.has(ext.extId)
                ? 'border-primary bg-primary/6'
                : 'border-naive-border hover:border-primary/50',
              !activeEffectIndexById.has(ext.extId) && effects.length >= MAX_CONTENT_PAGE_EFFECTS
                ? 'cursor-not-allowed opacity-50'
                : 'cursor-pointer',
            ]"
            :disabled="
              !activeEffectIndexById.has(ext.extId) && effects.length >= MAX_CONTENT_PAGE_EFFECTS
            "
            @click="handleToggleEffect(ext.extId)"
          >
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-1.5">
                <span class="truncate text-sm font-medium">
                  {{ ext.manifest?.displayName || ext.name }}
                </span>
                <span
                  v-if="activeEffectIndexById.has(ext.extId) && effects.length > 1"
                  class="text-[11px] text-[var(--primary-color)]"
                >
                  #{{ (activeEffectIndexById.get(ext.extId) ?? 0) + 1 }}
                </span>
              </div>
              <p class="mt-0.5 line-clamp-1 text-xs text-[var(--text-color-3)]">
                {{ ext.manifest?.description || ext.extId }}
              </p>
            </div>
            <span
              class="mt-0.5 iconify shrink-0 text-base transition-colors"
              :class="
                activeEffectIndexById.has(ext.extId)
                  ? 'text-[var(--primary-color)] ph--check-circle-fill'
                  : 'text-[var(--text-color-3)]/50 ph--circle group-hover:text-[var(--text-color-2)]'
              "
            />
          </button>
        </div>

        <!-- 已引用但已禁用/卸载的页面效果提示 -->
        <div
          v-if="orphanedEffects.length > 0"
          class="flex flex-wrap items-center gap-2"
        >
          <div
            v-for="item in orphanedEffects"
            :key="item.eff.use"
            class="flex items-center gap-1.5 rounded-naive-sm border border-amber-500/30 bg-amber-500/5 px-2.5 py-1 text-xs"
          >
            <span class="text-amber-600 dark:text-amber-400">
              {{ item.eff.use }}（未启用或未安装）
            </span>
            <NButton
              size="tiny"
              quaternary
              type="error"
              @click="handleRemoveEffect(item.idx)"
            >
              移除
            </NButton>
          </div>
        </div>

        <!-- 已选效果参数与顺序（仅在有参数或多于 1 个效果时显示） -->
        <div
          v-if="configurableActiveEffects.length > 0"
          class="flex flex-col divide-y divide-naive-border rounded-naive border border-naive-border"
        >
          <div
            v-for="item in configurableActiveEffects"
            :key="item.eff.use"
            class="flex flex-col gap-2.5 px-4 py-3"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <NTag
                  v-if="effects.length > 1"
                  size="tiny"
                  :bordered="false"
                  type="info"
                >
                  #{{ item.idx + 1 }}
                </NTag>
                <span class="text-xs font-medium">{{ item.title }}</span>
              </div>
              <div
                v-if="effects.length > 1"
                class="flex items-center gap-0.5"
              >
                <NButton
                  size="tiny"
                  quaternary
                  circle
                  :disabled="item.idx === 0"
                  @click="handleMoveEffect(item.idx, -1)"
                >
                  <template #icon><span class="iconify ph--arrow-up" /></template>
                </NButton>
                <NButton
                  size="tiny"
                  quaternary
                  circle
                  :disabled="item.idx === effects.length - 1"
                  @click="handleMoveEffect(item.idx, 1)"
                >
                  <template #icon><span class="iconify ph--arrow-down" /></template>
                </NButton>
              </div>
            </div>

            <div
              v-if="item.params.length > 0"
              class="grid grid-cols-1 gap-x-4 gap-y-2.5 sm:grid-cols-2"
            >
              <div
                v-for="param in item.params"
                :key="param.key"
                class="flex items-center justify-between gap-3"
                :class="param.inputType === 'switch' ? '' : 'flex-col items-stretch gap-1'"
              >
                <span class="text-xs text-[var(--text-color-2)]">{{ param.label }}</span>
                <NSwitch
                  v-if="param.inputType === 'switch'"
                  size="small"
                  :value="isSwitchTruthy(item.eff.params?.[param.key], param.defaultValue)"
                  @update:value="handleParamChange(item.idx, param.key, $event ? 'true' : 'false')"
                />
                <NInput
                  v-else
                  size="small"
                  :value="item.eff.params?.[param.key] ?? param.defaultValue ?? ''"
                  :placeholder="param.placeholder || param.defaultValue || ''"
                  @update:value="handleParamChange(item.idx, param.key, $event)"
                />
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- 2. 自定义样式与脚本 -->
      <section class="flex flex-col gap-2.5">
        <div class="flex items-baseline justify-between gap-2">
          <h3 class="text-sm font-medium">自定义代码</h3>
          <span class="text-xs text-[var(--text-color-3)]">
            CSS 自动限定于当前内容，支持 <code>:post</code> 指代容器
          </span>
        </div>

        <NAlert
          v-if="!isDeveloperMode && inlineJs.trim()"
          type="warning"
          size="small"
          :bordered="false"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs">
              当前内容包含自定义 JS。非开发者模式不可编辑，可保持原样保存或一键清空。
            </span>
            <NButton
              size="tiny"
              secondary
              type="warning"
              @click="handleClearJs"
            >
              清空旧脚本
            </NButton>
          </div>
        </NAlert>

        <div class="overflow-hidden rounded-naive border border-naive-border">
          <!-- 代码编辑器顶栏 -->
          <div
            class="flex items-center justify-between border-b border-naive-border bg-[var(--action-color)] px-3 py-1.5"
          >
            <div class="flex items-center gap-1">
              <NButton
                size="tiny"
                :type="codeTab === 'css' ? 'primary' : 'default'"
                :secondary="codeTab === 'css'"
                :quaternary="codeTab !== 'css'"
                @click="codeTab = 'css'"
              >
                CSS 样式
              </NButton>
              <NButton
                v-if="isDeveloperMode"
                size="tiny"
                :type="codeTab === 'js' ? 'primary' : 'default'"
                :secondary="codeTab === 'js'"
                :quaternary="codeTab !== 'js'"
                @click="codeTab = 'js'"
              >
                JS 脚本
              </NButton>
            </div>

            <div class="flex items-center gap-1.5">
              <NButton
                v-if="codeTab === 'css' && inlineCss.trim()"
                size="tiny"
                quaternary
                type="error"
                @click="handleClearCss"
              >
                清空
              </NButton>
              <template v-if="codeTab === 'js' && isDeveloperMode">
                <NButton
                  v-if="!inlineJs.trim()"
                  size="tiny"
                  quaternary
                  @click="handleInsertJsTemplate"
                >
                  插入模板
                </NButton>
                <NButton
                  v-else
                  size="tiny"
                  quaternary
                  type="error"
                  @click="handleClearJs"
                >
                  清空
                </NButton>
              </template>
            </div>
          </div>

          <!-- CodeMirror 容器 -->
          <div class="h-[320px]">
            <PresentationCodeEditor
              v-if="codeTab === 'css'"
              :model-value="inlineCss"
              language="css"
              placeholder="/* 仅作用于当前内容，例如：&#10;:post p { line-height: 2; }&#10;*/"
              class="rounded-none! border-0!"
              @update:model-value="handleCssChange"
            />
            <PresentationCodeEditor
              v-else-if="isDeveloperMode"
              :model-value="inlineJs"
              language="js"
              placeholder="export default { mount({ contentRoot, signal }) { return () => {} } }"
              class="rounded-none! border-0!"
              @update:model-value="handleJsChange"
            />
          </div>

          <div
            v-if="codeTab === 'js' && isDeveloperMode"
            class="border-t border-naive-border bg-[var(--action-color)] px-3 py-1.5 text-[11px] text-naive-text3"
          >
            导出 <code>mount(ctx) =&gt; cleanup</code>，路由切换自动清理，异常不影响正文。
          </div>
        </div>
      </section>
    </div>
  </div>
</template>
