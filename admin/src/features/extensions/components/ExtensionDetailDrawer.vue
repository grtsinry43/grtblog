<script setup lang="ts">
import {
  NAlert,
  NButton,
  NCard,
  NCollapse,
  NCollapseItem,
  NDescriptions,
  NDescriptionsItem,
  NDrawer,
  NDrawerContent,
  NPopconfirm,
  NSpace,
  NSwitch,
  NTable,
  NTag,
  useMessage,
} from 'naive-ui'
import { computed } from 'vue'

import { ScrollContainer } from '@/components'
import { formatBytes, formatDate } from '@/utils/format'

import type { ExtensionCatalogItem, ExtensionDetailTarget, ExtensionRecord } from '../model/types'

const visible = defineModel<boolean>('visible', { required: true })

const props = defineProps<{
  target: ExtensionDetailTarget | null
  developerMode?: boolean
  actionLoading: boolean
  toggling: boolean
  rollingBack: boolean
  uninstalling: boolean
}>()

const emit = defineEmits<{
  install: [item: ExtensionCatalogItem]
  upgrade: [item: ExtensionCatalogItem]
  toggleEnabled: [extension: ExtensionRecord, enabled: boolean]
  rollback: [extension: ExtensionRecord]
  uninstall: [extension: ExtensionRecord]
}>()

const message = useMessage()

const manifest = computed(() => {
  if (!props.target) return null
  return props.target.mode === 'installed'
    ? props.target.extension.manifest
    : (props.target.item.manifest ?? null)
})

const lockfile = computed(() => {
  if (!props.target) return null
  return props.target.mode === 'installed'
    ? props.target.extension.lockfile
    : (props.target.item.lockfile ?? null)
})

const installedExtension = computed(() =>
  props.target?.mode === 'installed' ? props.target.extension : null,
)

const title = computed(() => {
  if (!props.target) return '扩展详情'
  const fallbackName =
    props.target.mode === 'installed' ? props.target.extension.name : props.target.item.name
  return manifest.value?.displayName || fallbackName
})

const version = computed(() => {
  if (!props.target) return ''
  return props.target.mode === 'installed'
    ? props.target.extension.version
    : (manifest.value?.version ?? '')
})

const extId = computed(() => {
  if (!props.target) return ''
  return props.target.mode === 'installed' ? props.target.extension.extId : props.target.item.extId
})

const kindLabel = computed(() => {
  switch (manifest.value?.kind) {
    case 'page-effect':
      return '页面效果'
    case 'site-effect':
      return '站点效果'
    case 'block':
      return '内容块'
    default:
      return ''
  }
})

const isolation = computed(() => {
  if (!props.target) return 'shadow'
  if (props.target.mode === 'installed') return props.target.extension.isolation
  return manifest.value?.isolation ?? 'shadow'
})

const permissions = computed(() => manifest.value?.permissions ?? [])
const hasElevatedRisk = computed(() => isolation.value === 'light' || permissions.value.length > 0)

const updateItem = computed<ExtensionCatalogItem | null>(() => {
  if (!props.target) return null
  if (props.target.mode === 'installed') return props.target.updateItem ?? null
  return props.target.item.installed && props.target.item.hasUpdate ? props.target.item : null
})

const blockAttrs = computed(() => manifest.value?.block?.attrs ?? [])
const blockBody = computed(() => manifest.value?.block?.body)
const insertSnippet = computed(() => manifest.value?.block?.insertTemplate?.trim() ?? '')

const lockfileEntries = computed(() => {
  const files = lockfile.value?.files ?? {}
  return Object.entries(files).map(([path, entry]) => ({
    path,
    size: entry.size,
    sha256: entry.sha256,
  }))
})

const validationErrors = computed(() => {
  if (props.target?.mode !== 'catalog' || props.target.item.valid) return []
  return props.target.item.validationErrors ?? []
})

async function copyInsertSnippet() {
  if (!insertSnippet.value) return
  try {
    await navigator.clipboard.writeText(insertSnippet.value)
    message.success('已复制插入语法到剪贴板')
  } catch {
    message.error('复制失败，请手动选中复制')
  }
}
</script>

<template>
  <NDrawer
    :show="visible"
    placement="right"
    width="min(620px, 100%)"
    @update:show="visible = $event"
  >
    <NDrawerContent
      :title="title"
      closable
      header-style="padding: 20px 24px"
      body-style="padding: 0"
    >
      <ScrollContainer
        v-if="target"
        wrapper-class="flex flex-col gap-4"
      >
        <NCard size="small">
          <div class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-2">
                <NTag
                  v-if="version"
                  size="small"
                  type="info"
                  :bordered="false"
                >
                  v{{ version }}
                </NTag>
                <NTag
                  v-if="kindLabel"
                  size="small"
                  :bordered="false"
                >
                  {{ kindLabel }}
                </NTag>
                <NTag
                  v-if="hasElevatedRisk"
                  size="small"
                  type="warning"
                  :bordered="false"
                >
                  需授权
                </NTag>
                <NTag
                  v-if="target.mode === 'installed'"
                  size="small"
                  :type="target.extension.enabled ? 'success' : 'default'"
                  :bordered="false"
                >
                  {{ target.extension.enabled ? '已启用' : '已停用' }}
                </NTag>
              </div>

              <NSwitch
                v-if="installedExtension"
                :value="installedExtension.enabled"
                :loading="toggling"
                @update:value="(val: boolean) => emit('toggleEnabled', installedExtension!, val)"
              />
            </div>

            <p class="text-sm leading-relaxed text-[var(--text-color-2)]">
              {{ manifest?.description || '作者暂未填写说明。' }}
            </p>

            <div
              class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-[var(--text-color-3)]"
            >
              <span v-if="manifest?.author">作者：{{ manifest.author }}</span>
              <span v-if="manifest?.license">协议：{{ manifest.license }}</span>
              <span v-if="target.mode === 'catalog'">来源：{{ target.item.sourceName }}</span>
              <span v-else-if="target.sourceName">来源：{{ target.sourceName }}</span>
            </div>
          </div>
        </NCard>

        <NAlert
          v-if="validationErrors.length > 0"
          type="error"
          :bordered="false"
          title="该扩展包未通过安全校验"
        >
          <ul class="list-disc space-y-0.5 pl-4 text-xs">
            <li
              v-for="err in validationErrors"
              :key="err"
            >
              {{ err }}
            </li>
          </ul>
        </NAlert>

        <NAlert
          v-if="hasElevatedRisk"
          type="warning"
          :bordered="false"
          title="权限提示"
        >
          <div class="space-y-1 text-xs">
            <div v-if="isolation === 'light'">
              此扩展将在主文档上下文直接运行，可影响页面整体样式与 DOM，请确认来源可信。
            </div>
            <div v-if="permissions.length > 0">
              声明能力：<span class="font-mono">{{ permissions.join(', ') }}</span>
            </div>
          </div>
        </NAlert>

        <NAlert
          v-if="updateItem"
          type="info"
          :bordered="false"
          :title="`发现新版本 v${updateItem.manifest?.version ?? ''}`"
        >
          <div class="flex items-center justify-between gap-2 text-xs">
            <span>当前版本 v{{ version }}，可升级体验最新内容。</span>
            <NButton
              size="small"
              type="primary"
              :loading="actionLoading"
              @click="emit('upgrade', updateItem)"
            >
              立即更新
            </NButton>
          </div>
        </NAlert>

        <NCard
          v-if="manifest?.kind === 'block' && manifest.block"
          title="使用说明与可用参数"
          size="small"
        >
          <div class="space-y-3">
            <div
              v-if="insertSnippet"
              class="space-y-1.5"
            >
              <div class="flex items-center justify-between text-xs text-[var(--text-color-3)]">
                <span
                  >文章中使用（也可在编辑器输入 <code class="font-mono">/</code> 快速插入）</span
                >
                <NButton
                  size="tiny"
                  quaternary
                  @click="copyInsertSnippet"
                >
                  复制示例
                </NButton>
              </div>
              <pre
                class="overflow-x-auto rounded border border-[var(--divider-color)] bg-[var(--code-color)] px-3 py-2 font-mono text-xs leading-relaxed"
                >{{ insertSnippet }}</pre>
            </div>

            <div v-if="blockAttrs.length > 0">
              <div class="mb-1.5 text-xs text-[var(--text-color-3)]">支持的参数</div>
              <NTable
                size="small"
                :bordered="false"
              >
                <thead>
                  <tr>
                    <th>参数名</th>
                    <th>说明</th>
                    <th>默认值</th>
                    <th>填写提示</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="attr in blockAttrs"
                    :key="attr.key"
                  >
                    <td class="font-mono text-xs">{{ attr.key }}</td>
                    <td>{{ attr.label }}</td>
                    <td class="font-mono text-xs">{{ attr.defaultValue ?? '—' }}</td>
                    <td class="text-xs text-[var(--text-color-3)]">
                      {{ attr.placeholder || '—' }}
                    </td>
                  </tr>
                </tbody>
              </NTable>
            </div>

            <div
              v-if="blockBody"
              class="rounded border border-[var(--divider-color)] px-3 py-2 text-xs"
            >
              <span class="font-medium">正文内容区（{{ blockBody.label || '内容' }}）：</span>
              <span class="text-[var(--text-color-3)]">
                {{ blockBody.placeholder || '支持在组件标签内传入补充文本' }}
              </span>
            </div>
          </div>
        </NCard>

        <NCollapse v-if="developerMode">
          <NCollapseItem
            title="技术信息与文件清单"
            name="tech"
          >
            <div class="space-y-3">
              <NDescriptions
                :column="1"
                label-placement="left"
                bordered
                size="small"
              >
                <NDescriptionsItem label="扩展 ID">
                  <span class="font-mono text-xs">{{ extId }}</span>
                </NDescriptionsItem>
                <NDescriptionsItem label="隔离模式">
                  {{ isolation === 'light' ? 'Light DOM（主文档）' : 'Shadow DOM（沙箱隔离）' }}
                </NDescriptionsItem>
                <NDescriptionsItem label="Commit">
                  <span class="font-mono text-xs">
                    {{
                      target.mode === 'installed'
                        ? target.extension.commitSha
                        : target.item.commitSha
                    }}
                  </span>
                </NDescriptionsItem>
                <NDescriptionsItem
                  v-if="target.mode === 'installed'"
                  label="资源路径"
                >
                  <span class="font-mono text-xs">{{ target.extension.assetBase }}</span>
                </NDescriptionsItem>
                <NDescriptionsItem
                  v-if="target.mode === 'installed' && target.extension.hasPreviousVersion"
                  label="可回滚版本"
                >
                  v{{ target.extension.previousVersion }}（{{
                    target.extension.previousCommitSha.slice(0, 8)
                  }}）
                </NDescriptionsItem>
                <NDescriptionsItem
                  v-if="target.mode === 'installed'"
                  label="安装 / 更新时间"
                >
                  {{ formatDate(target.extension.installedAt) }} ·
                  {{ formatDate(target.extension.updatedAt) }}
                </NDescriptionsItem>
              </NDescriptions>

              <div
                v-if="
                  updateItem &&
                  (updateItem.addedFiles?.length ||
                    updateItem.changedFiles?.length ||
                    updateItem.removedFiles?.length)
                "
                class="rounded border border-[var(--divider-color)] px-3 py-2 text-xs"
              >
                <div class="mb-1 font-medium">新版本文件变更</div>
                <div
                  v-if="updateItem.addedFiles?.length"
                  class="text-emerald-600"
                >
                  + {{ updateItem.addedFiles.join(', ') }}
                </div>
                <div
                  v-if="updateItem.changedFiles?.length"
                  class="text-amber-600"
                >
                  ~ {{ updateItem.changedFiles.join(', ') }}
                </div>
                <div
                  v-if="updateItem.removedFiles?.length"
                  class="text-rose-600"
                >
                  - {{ updateItem.removedFiles.join(', ') }}
                </div>
              </div>

              <NTable
                v-if="lockfileEntries.length > 0"
                size="small"
                :bordered="false"
              >
                <thead>
                  <tr>
                    <th>产物文件</th>
                    <th>大小</th>
                    <th>SHA-256</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="entry in lockfileEntries"
                    :key="entry.path"
                  >
                    <td class="font-mono text-xs">{{ entry.path }}</td>
                    <td class="text-xs whitespace-nowrap">{{ formatBytes(entry.size) }}</td>
                    <td
                      class="max-w-[200px] truncate font-mono text-xs"
                      :title="entry.sha256"
                    >
                      {{ entry.sha256 }}
                    </td>
                  </tr>
                </tbody>
              </NTable>
            </div>
          </NCollapseItem>
        </NCollapse>
      </ScrollContainer>

      <template #footer>
        <div
          v-if="target"
          class="flex w-full items-center justify-between gap-2"
        >
          <NSpace v-if="target.mode === 'installed'">
            <NPopconfirm
              v-if="target.extension.hasPreviousVersion"
              positive-text="确认回滚"
              negative-text="取消"
              @positive-click="emit('rollback', target.extension)"
            >
              <template #trigger>
                <NButton
                  size="small"
                  type="warning"
                  secondary
                  :loading="rollingBack"
                >
                  回滚至 v{{ target.extension.previousVersion }}
                </NButton>
              </template>
              确认回滚到上一版本 v{{ target.extension.previousVersion }}？
            </NPopconfirm>
            <NPopconfirm
              positive-text="确认卸载"
              negative-text="取消"
              @positive-click="emit('uninstall', target.extension)"
            >
              <template #trigger>
                <NButton
                  size="small"
                  type="error"
                  secondary
                  :loading="uninstalling"
                >
                  卸载
                </NButton>
              </template>
              确认卸载该扩展？已插入文章的内容块会自动降级为提示卡片。
            </NPopconfirm>
          </NSpace>
          <div v-else />

          <NSpace>
            <NButton
              v-if="
                target.mode === 'catalog' &&
                target.item.valid &&
                !target.item.conflictWithOtherSource &&
                !target.item.installed
              "
              type="primary"
              :loading="actionLoading"
              @click="emit('install', target.item)"
            >
              安装扩展
            </NButton>
            <NButton @click="visible = false">关闭</NButton>
          </NSpace>
        </div>
      </template>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped></style>
