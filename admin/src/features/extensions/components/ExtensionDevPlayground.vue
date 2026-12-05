<script setup lang="ts">
import {
  EXTENSION_ID_REGEX,
  type ExtensionIsolation,
  type ExtensionManifest,
  type ExtensionTheme,
} from '@shared/extensions'
import { serializeComponentAttributes } from '@shared/markdown/components'
import {
  NAlert,
  NButton,
  NEmpty,
  NInput,
  NRadioButton,
  NRadioGroup,
  NSelect,
  NSpace,
  NSwitch,
  NTag,
  useMessage,
} from 'naive-ui'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'

import {
  isValidLocalDevUrl,
  type DevExtensionOverride,
  useExtensionDevOverrides,
} from '../composables/use-extension-dev-overrides'
import { useInstalledExtensionsQuery } from '../composables/use-extensions-query'

import type { SelectOption } from 'naive-ui'

interface AttrRow {
  key: string
  value: string
}

interface ToastLogItem {
  id: number
  message: string
  variant: string
  at: number
}

interface DevServerPackageMeta {
  extId: string
  name: string
  entry: string
  style: string
  isolation: ExtensionIsolation
  manifest: ExtensionManifest | null
  hasDist: boolean
}

interface DevServerMetadata {
  mode?: 'repo' | 'package'
  extId?: string
  entry?: string
  style?: string
  isolation?: ExtensionIsolation
  manifest?: ExtensionManifest | null
  packages?: DevServerPackageMeta[]
  warning?: string
}

const props = defineProps<{
  publicUrl: string
  prefillOverride?: DevExtensionOverride | null
}>()

const message = useMessage()
const { extensions } = useInstalledExtensionsQuery()
const { upsertOverride, bumpDevReloadNonce } = useExtensionDevOverrides()

const sourceMode = ref<'local' | 'installed'>('local')
const userSelectedMode = ref(false)
const selectedInstalledExtId = ref<string | null>(null)
const detectedPackages = ref<DevServerPackageMeta[]>([])
const selectedLocalExtId = ref<string | null>(null)
const localInput = ref('http://localhost:5174')
const localConnected = ref(false)
const connecting = ref(false)
const extId = ref('')
const entryUrl = ref('')
const styleUrl = ref('')
const isolation = ref<ExtensionIsolation>('shadow')
const themeChoice = ref<ExtensionTheme | 'auto'>('auto')
const showSampleContext = ref(true)
const attrRows = ref<AttrRow[]>([])
const bodyText = ref('')
const reloadNonce = ref(1)

const frameRef = ref<HTMLIFrameElement | null>(null)
const frameReady = ref(false)
const lifecycleStatus = ref<{
  phase: 'idle' | 'loading' | 'mounted' | 'error'
  durationMs?: number
  error?: string
}>({ phase: 'idle' })
const toastLogs = ref<ToastLogItem[]>([])

const sandboxBaseUrl = computed(() => {
  const base = props.publicUrl.trim().replace(/\/+$/, '')
  return base ? `${base}/internal/preview/extension` : ''
})

const sandboxOrigin = computed(() => {
  if (!sandboxBaseUrl.value) return '*'
  try {
    return new URL(sandboxBaseUrl.value).origin
  } catch {
    return '*'
  }
})

const installedOptions = computed<SelectOption[]>(() =>
  extensions.value
    .filter((item) => item.kind === 'block')
    .map((item) => ({
      label: `${item.manifest?.block?.label || item.manifest?.displayName || item.name} (${item.extId})`,
      value: item.extId,
    })),
)

const localPackageOptions = computed<SelectOption[]>(() =>
  detectedPackages.value.map((pkg) => ({
    label: pkg.manifest?.block?.label ? `${pkg.manifest.block.label} (${pkg.extId})` : pkg.extId,
    value: pkg.extId,
  })),
)

const shouldRenderSandbox = computed(() =>
  sourceMode.value === 'installed'
    ? Boolean(selectedInstalledExtId.value)
    : localConnected.value && Boolean(entryUrl.value.trim()),
)

const showFetchTroubleHint = computed(
  () =>
    sourceMode.value === 'local' &&
    lifecycleStatus.value.phase === 'error' &&
    /Failed to fetch|dynamically imported module/i.test(lifecycleStatus.value.error ?? ''),
)

const attrsRecord = computed<Record<string, string>>(() => {
  const out: Record<string, string> = {}
  for (const row of attrRows.value) {
    const k = row.key.trim()
    if (k && k !== 'use') {
      out[k] = row.value
    }
  }
  return out
})

const markdownSnippet = computed(() => {
  const attrsText = serializeComponentAttributes({
    use: extId.value.trim() || 'namespace/name',
    ...attrsRecord.value,
  })
  const trimmedBody = bodyText.value.trim()
  return trimmedBody ? `::: ext ${attrsText}\n${trimmedBody}\n:::` : `::: ext ${attrsText}\n\n:::`
})

const standaloneUrl = computed(() => {
  if (!sandboxBaseUrl.value || !shouldRenderSandbox.value) return ''
  const query = new URLSearchParams()
  query.set('extId', extId.value.trim() || 'dev/preview-block')
  if (sourceMode.value === 'local' && entryUrl.value.trim()) {
    query.set('entry', entryUrl.value.trim())
    if (styleUrl.value.trim()) {
      query.set('style', styleUrl.value.trim())
    }
    query.set('dev', '1')
  }
  query.set('isolation', isolation.value)
  query.set('theme', themeChoice.value)
  query.set('context', showSampleContext.value ? '1' : '0')
  const attrsJson = JSON.stringify(attrsRecord.value)
  if (attrsJson !== '{}') {
    query.set('attrs', attrsJson)
  }
  if (bodyText.value.trim()) {
    query.set('body', bodyText.value)
  }
  return `${sandboxBaseUrl.value}?${query.toString()}`
})

const canSaveOverride = computed(
  () =>
    sourceMode.value === 'local' &&
    localConnected.value &&
    EXTENSION_ID_REGEX.test(extId.value.trim()) &&
    isValidLocalDevUrl(entryUrl.value) &&
    (!styleUrl.value.trim() || isValidLocalDevUrl(styleUrl.value)),
)

function applyManifestBlockDefaults(manifest?: ExtensionManifest | null) {
  const blockMeta = manifest?.block
  if (!blockMeta) return
  attrRows.value = (blockMeta.attrs ?? [])
    .filter((a) => a.key !== 'use')
    .map((a) => ({
      key: a.key,
      value: a.defaultValue ?? '',
    }))
  bodyText.value = blockMeta.body?.defaultValue ?? ''
}

function applyInstalledSelection(targetExtId: string | null) {
  if (!targetExtId) return
  const matched = extensions.value.find((item) => item.extId === targetExtId)
  if (!matched) return

  extId.value = matched.extId
  isolation.value = matched.isolation
  entryUrl.value = ''
  styleUrl.value = ''
  lifecycleStatus.value = { phase: 'idle' }
  applyManifestBlockDefaults(matched.manifest)
}

watch(
  installedOptions,
  (options) => {
    if (props.prefillOverride || userSelectedMode.value || localConnected.value) return
    if (options.length > 0 && !selectedInstalledExtId.value) {
      sourceMode.value = 'installed'
      const first = String(options[0]?.value ?? '')
      selectedInstalledExtId.value = first
      applyInstalledSelection(first)
    }
  },
  { immediate: true },
)

watch(
  () => props.prefillOverride,
  (next) => {
    if (!next) return
    userSelectedMode.value = true
    sourceMode.value = 'local'
    localInput.value = next.entryUrl
    extId.value = next.extId
    entryUrl.value = next.entryUrl
    styleUrl.value = next.styleUrl
    isolation.value = next.isolation
    localConnected.value = true
    lifecycleStatus.value = { phase: 'idle' }
    reloadNonce.value += 1
  },
  { immediate: true },
)

watch(sourceMode, (mode) => {
  lifecycleStatus.value = { phase: 'idle' }
  if (mode === 'installed') {
    if (!selectedInstalledExtId.value && installedOptions.value.length > 0) {
      const first = String(installedOptions.value[0]?.value ?? '')
      selectedInstalledExtId.value = first
    }
    if (selectedInstalledExtId.value) {
      applyInstalledSelection(selectedInstalledExtId.value)
    }
  }
})

watch(selectedInstalledExtId, (val) => {
  if (sourceMode.value === 'installed' && val) {
    applyInstalledSelection(val)
  }
})

let payloadTimer: ReturnType<typeof setTimeout> | null = null

function sendSandboxPayload() {
  if (!shouldRenderSandbox.value) return
  if (!frameReady.value || !frameRef.value?.contentWindow || !sandboxBaseUrl.value) return
  frameRef.value.contentWindow.postMessage(
    {
      type: 'grtblog-preview:extension',
      payload: {
        extId: extId.value.trim() || 'dev/preview-block',
        entry: sourceMode.value === 'local' ? entryUrl.value.trim() : '',
        style: sourceMode.value === 'local' ? styleUrl.value.trim() : '',
        isolation: isolation.value,
        attrs: attrsRecord.value,
        body: bodyText.value,
        theme: themeChoice.value,
        showSampleContext: showSampleContext.value,
        reloadNonce: reloadNonce.value,
        allowDevOverride: sourceMode.value === 'local',
      },
    },
    sandboxOrigin.value,
  )
}

function schedulePayload() {
  if (payloadTimer) clearTimeout(payloadTimer)
  payloadTimer = setTimeout(() => {
    payloadTimer = null
    sendSandboxPayload()
  }, 150)
}

function handleMessage(event: MessageEvent) {
  const win = frameRef.value?.contentWindow
  if (!win || event.source !== win) return
  const data = event.data as { type?: string; payload?: Record<string, unknown> } | null
  if (!data?.type) return

  if (data.type === 'grtblog-preview:extension:ready') {
    frameReady.value = true
    sendSandboxPayload()
  } else if (data.type === 'grtblog-preview:extension:status') {
    const payload = data.payload ?? {}
    lifecycleStatus.value = {
      phase:
        payload.phase === 'mounted' || payload.phase === 'error' || payload.phase === 'loading'
          ? payload.phase
          : 'idle',
      durationMs: typeof payload.durationMs === 'number' ? payload.durationMs : undefined,
      error: typeof payload.error === 'string' ? payload.error : undefined,
    }
  } else if (data.type === 'grtblog-preview:extension:toast') {
    const payload = data.payload ?? {}
    toastLogs.value = [
      {
        id: Date.now() + Math.random(),
        message: typeof payload.message === 'string' ? payload.message : '',
        variant: typeof payload.variant === 'string' ? payload.variant : 'info',
        at: typeof payload.at === 'number' ? payload.at : Date.now(),
      },
      ...toastLogs.value,
    ].slice(0, 6)
  }
}

onMounted(() => {
  window.addEventListener('message', handleMessage)
})

onUnmounted(() => {
  window.removeEventListener('message', handleMessage)
  if (payloadTimer) clearTimeout(payloadTimer)
})

watch(
  [
    sourceMode,
    localConnected,
    selectedInstalledExtId,
    extId,
    entryUrl,
    styleUrl,
    isolation,
    themeChoice,
    showSampleContext,
    attrRows,
    bodyText,
    reloadNonce,
    frameReady,
  ],
  () => {
    schedulePayload()
  },
  { deep: true },
)

function handleModeChange(mode: 'local' | 'installed') {
  userSelectedMode.value = true
  sourceMode.value = mode
}

function applyLocalPackageMeta(pkg: DevServerPackageMeta) {
  extId.value = pkg.extId
  entryUrl.value = pkg.entry
  styleUrl.value = pkg.style ?? ''
  isolation.value = pkg.isolation === 'light' ? 'light' : 'shadow'
  lifecycleStatus.value = { phase: 'idle' }
  applyManifestBlockDefaults(pkg.manifest)
  if (!pkg.hasDist) {
    message.warning(`${pkg.extId} 缺少 dist/ 构建产物，请先运行构建`)
  }
  reloadNonce.value += 1
}

function handleLocalPackageSelect(val: string) {
  selectedLocalExtId.value = val
  const matched = detectedPackages.value.find((pkg) => pkg.extId === val)
  if (matched) {
    applyLocalPackageMeta(matched)
  }
}

async function handleConnectLocal() {
  const raw = localInput.value.trim()
  if (!isValidLocalDevUrl(raw)) {
    message.error('请输入有效的本地地址（http://localhost:... 或 http://127.0.0.1:...）')
    return
  }

  connecting.value = true
  lifecycleStatus.value = { phase: 'loading' }
  detectedPackages.value = []
  selectedLocalExtId.value = null
  try {
    const parsed = new URL(raw)
    const isJsEntry = /\.(?:m?js)$/i.test(parsed.pathname)

    if (!isJsEntry) {
      const origin = parsed.origin
      try {
        const resp = await fetch(`${origin}/__grtblog_dev.json`, { cache: 'no-store' })
        if (resp.ok) {
          const meta = (await resp.json()) as DevServerMetadata
          if (meta.warning) {
            message.warning(meta.warning)
          }
          const packages = Array.isArray(meta.packages) ? meta.packages : []
          if (packages.length > 0) {
            detectedPackages.value = packages
            const defaultPkg = packages.find((item) => item.extId === meta.extId) ?? packages[0]!
            selectedLocalExtId.value = defaultPkg.extId
            localConnected.value = true
            applyLocalPackageMeta(defaultPkg)
            if (!meta.warning) {
              message.success(`已连接 ${defaultPkg.extId}`)
            }
            return
          }

          extId.value = meta.extId?.trim() || extId.value.trim() || 'dev/preview-block'
          entryUrl.value = meta.entry?.trim() || `${origin}/entry.js`
          styleUrl.value = meta.style?.trim() ?? ''
          isolation.value = meta.isolation === 'light' ? 'light' : 'shadow'
          applyManifestBlockDefaults(meta.manifest)
          localConnected.value = true
          reloadNonce.value += 1
          if (!meta.warning) {
            message.success(`已连接 ${extId.value}`)
          }
          return
        }
      } catch {
        // Fallback below when connecting to plain static/vite preview server
      }

      const cleanBase = raw.replace(/\/+$/, '')
      entryUrl.value = `${cleanBase}/entry.js`
      if (!extId.value.trim()) {
        extId.value = 'dev/preview-block'
      }
      localConnected.value = true
      reloadNonce.value += 1
      message.info('已尝试连接 /entry.js（如为其它入口文件名，可直接粘贴完整 .js 地址）')
      return
    }

    entryUrl.value = raw
    if (!extId.value.trim()) {
      extId.value = 'dev/preview-block'
    }
    localConnected.value = true
    reloadNonce.value += 1
  } finally {
    connecting.value = false
  }
}

function addAttrRow() {
  attrRows.value.push({ key: '', value: '' })
}

function removeAttrRow(index: number) {
  attrRows.value.splice(index, 1)
}

function handleReload() {
  reloadNonce.value += 1
  bumpDevReloadNonce()
  sendSandboxPayload()
}

function handleSaveAsOverride() {
  try {
    upsertOverride({
      extId: extId.value.trim(),
      entryUrl: entryUrl.value.trim(),
      styleUrl: styleUrl.value.trim(),
      isolation: isolation.value,
      enabled: true,
    })
    message.success(`已为 ${extId.value.trim()} 启用文章预览本地映射`)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '保存映射失败')
  }
}

async function copyText(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    message.success(`已复制${label}`)
  } catch {
    message.error('复制失败，请手动复制')
  }
}

function openStandalone() {
  if (!standaloneUrl.value) {
    message.warning('请先连接本地扩展或选择已安装扩展，并确认已设置 public_url')
    return
  }
  window.open(standaloneUrl.value, '_blank', 'noopener,noreferrer')
}
</script>

<template>
  <div class="grid grid-cols-1 gap-4 xl:grid-cols-[380px_1fr]">
    <div
      class="flex flex-col gap-3 rounded-lg border border-neutral-200/70 p-4 dark:border-neutral-800"
    >
      <div class="flex items-center justify-between">
        <span class="text-sm font-medium">渲染来源</span>
        <NRadioGroup
          :value="sourceMode"
          size="small"
          @update:value="handleModeChange"
        >
          <NRadioButton value="installed">已安装扩展</NRadioButton>
          <NRadioButton value="local">本地服务</NRadioButton>
        </NRadioGroup>
      </div>

      <template v-if="sourceMode === 'installed'">
        <div class="flex flex-col gap-1">
          <span class="text-xs opacity-70">选择已安装的组件扩展</span>
          <NSelect
            v-model:value="selectedInstalledExtId"
            :options="installedOptions"
            placeholder="暂无已安装的 block 扩展，可切换到「本地服务」调试"
            filterable
          />
        </div>
      </template>

      <template v-else>
        <div class="flex flex-col gap-1.5">
          <span class="text-xs opacity-70">本地服务地址或入口 ESM URL</span>
          <div class="flex items-center gap-2">
            <NInput
              v-model:value="localInput"
              placeholder="http://localhost:5174"
              @keyup.enter="handleConnectLocal"
            />
            <NButton
              type="primary"
              :loading="connecting"
              @click="handleConnectLocal"
            >
              连接并渲染
            </NButton>
          </div>
          <span class="text-[11px] opacity-60">
            填根地址（如
            <code class="font-mono">http://localhost:5174</code>）会自动读取扩展配置，也可直接填具体
            <code class="font-mono">.js</code> 地址
          </span>
        </div>

        <template v-if="localConnected">
          <div
            v-if="localPackageOptions.length > 1"
            class="flex flex-col gap-1"
          >
            <span class="text-xs opacity-70"
              >选择仓库中的扩展包（{{ localPackageOptions.length }}）</span
            >
            <NSelect
              :value="selectedLocalExtId"
              size="small"
              :options="localPackageOptions"
              @update:value="handleLocalPackageSelect"
            />
          </div>
          <div class="flex flex-col gap-1">
            <span class="text-xs opacity-70">扩展 ID（namespace/name）</span>
            <NInput
              v-model:value="extId"
              size="small"
              placeholder="例如 grtsinry43/svelte-counter"
            />
          </div>
          <div class="flex flex-col gap-1">
            <span class="text-xs opacity-70">样式 CSS URL（可选）</span>
            <NInput
              v-model:value="styleUrl"
              size="small"
              placeholder="http://localhost:5174/style.css"
            />
          </div>
        </template>
      </template>

      <div class="grid grid-cols-2 gap-3">
        <div class="flex flex-col gap-1">
          <span class="text-xs opacity-70">DOM 隔离</span>
          <NSelect
            v-model:value="isolation"
            size="small"
            :disabled="sourceMode === 'installed'"
            :options="[
              { label: 'Shadow DOM', value: 'shadow' },
              { label: 'Light DOM', value: 'light' },
            ]"
          />
        </div>
        <div class="flex flex-col gap-1">
          <span class="text-xs opacity-70">预览主题</span>
          <NSelect
            v-model:value="themeChoice"
            size="small"
            :options="[
              { label: '跟随站点', value: 'auto' },
              { label: '浅色', value: 'light' },
              { label: '深色', value: 'dark' },
            ]"
          />
        </div>
      </div>

      <div class="flex items-center justify-between pt-1">
        <span class="text-xs opacity-75">显示文章正文排版上下文</span>
        <NSwitch
          v-model:value="showSampleContext"
          size="small"
        />
      </div>

      <div class="flex flex-col gap-1.5 pt-1">
        <div class="flex items-center justify-between">
          <span class="text-xs opacity-70">组件参数（attrs）</span>
          <NButton
            text
            size="tiny"
            type="primary"
            @click="addAttrRow"
          >
            + 添加参数
          </NButton>
        </div>
        <div
          v-for="(row, index) in attrRows"
          :key="index"
          class="flex items-center gap-1.5"
        >
          <NInput
            v-model:value="row.key"
            size="small"
            placeholder="key"
            style="width: 110px"
          />
          <NInput
            v-model:value="row.value"
            size="small"
            placeholder="value"
          />
          <NButton
            quaternary
            size="tiny"
            type="error"
            @click="removeAttrRow(index)"
          >
            移除
          </NButton>
        </div>
      </div>

      <div class="flex flex-col gap-1">
        <span class="text-xs opacity-70">块正文内容（body，可选）</span>
        <NInput
          v-model:value="bodyText"
          type="textarea"
          :autosize="{ minRows: 2, maxRows: 4 }"
          placeholder="::: ext ... ::: 之间的正文内容"
        />
      </div>

      <NSpace :size="8">
        <NButton
          type="primary"
          size="small"
          :disabled="!shouldRenderSandbox"
          @click="handleReload"
        >
          重新挂载
        </NButton>
        <NButton
          v-if="sourceMode === 'local'"
          secondary
          size="small"
          :disabled="!canSaveOverride"
          @click="handleSaveAsOverride"
        >
          存为文章预览映射
        </NButton>
        <NButton
          secondary
          size="small"
          :disabled="!extId.trim()"
          @click="copyText(markdownSnippet, ' Markdown 代码')"
        >
          复制 Markdown
        </NButton>
        <NButton
          quaternary
          size="small"
          :disabled="!standaloneUrl"
          @click="openStandalone"
        >
          新窗口打开
        </NButton>
      </NSpace>
    </div>

    <div
      class="flex min-h-[540px] flex-col overflow-hidden rounded-lg border border-neutral-200/70 dark:border-neutral-800"
    >
      <div
        class="flex flex-wrap items-center justify-between gap-2 border-b border-neutral-200/70 px-4 py-2.5 dark:border-neutral-800"
      >
        <div class="flex items-center gap-2 text-xs">
          <span class="font-medium">实时渲染画布</span>
          <template v-if="shouldRenderSandbox">
            <NTag
              v-if="lifecycleStatus.phase === 'mounted'"
              size="small"
              type="success"
              :bordered="false"
            >
              已挂载{{
                lifecycleStatus.durationMs !== undefined ? ` · ${lifecycleStatus.durationMs}ms` : ''
              }}
            </NTag>
            <NTag
              v-else-if="lifecycleStatus.phase === 'loading'"
              size="small"
              type="info"
              :bordered="false"
            >
              加载中…
            </NTag>
            <NTag
              v-else-if="lifecycleStatus.phase === 'error'"
              size="small"
              type="error"
              :bordered="false"
            >
              加载失败
            </NTag>
            <NTag
              v-else
              size="small"
              :bordered="false"
            >
              {{ frameReady ? '就绪' : '等待沙盒连接…' }}
            </NTag>
          </template>
          <NTag
            v-else
            size="small"
            :bordered="false"
          >
            待连接
          </NTag>
        </div>

        <div
          v-if="toastLogs.length > 0"
          class="flex flex-wrap items-center gap-1.5"
        >
          <NTag
            v-for="item in toastLogs.slice(0, 2)"
            :key="item.id"
            size="small"
            :bordered="false"
          >
            Toast: {{ item.message }}
          </NTag>
        </div>
      </div>

      <NAlert
        v-if="shouldRenderSandbox && lifecycleStatus.phase === 'error' && lifecycleStatus.error"
        type="error"
        :bordered="false"
      >
        <div class="flex flex-col gap-1 text-xs">
          <div>{{ lifecycleStatus.error }}</div>
          <div
            v-if="showFetchTroubleHint"
            class="mt-1 opacity-85"
          >
            <div>
              排查建议：1）确认本地 5174 端口服务已启动；2）<code class="font-mono"
                >vite preview</code
              >
              默认以 <code class="font-mono">dist/</code> 为根目录，入口应为
              <code class="font-mono">/entry.js</code> 而非
              <code class="font-mono">/dist/entry.js</code>；3）确认静态服务返回了
              <code class="font-mono">Access-Control-Allow-Origin: *</code>。
            </div>
          </div>
        </div>
      </NAlert>

      <div
        v-if="!sandboxBaseUrl"
        class="flex flex-1 items-center justify-center p-8"
      >
        <NEmpty description="请先在站点设置中配置 public_url，以连接前端实时渲染沙盒" />
      </div>

      <div
        v-else-if="!shouldRenderSandbox"
        class="flex flex-1 flex-col justify-center gap-4 p-8"
      >
        <div class="mx-auto flex w-full max-w-lg flex-col gap-3">
          <div class="text-sm font-medium">
            {{ sourceMode === 'local' ? '如何调试本地扩展' : '暂无已安装的内容块扩展' }}
          </div>
          <p class="text-xs opacity-75">
            在扩展包目录启动任意带 CORS 的静态服务提供构建后的
            ESM，然后在左侧填入地址点击「连接并渲染」即可实时预览。
          </p>

          <div class="rounded-lg border border-neutral-200/70 p-3.5 dark:border-neutral-800">
            <div class="flex items-center justify-between text-xs font-medium">
              <span>方式 A：SDK 一键开发服务（支持多包仓库根目录或单个扩展目录）</span>
              <NButton
                text
                size="tiny"
                type="primary"
                @click="copyText('npx grtblog-ext dev --port 5174', '命令')"
              >
                复制命令
              </NButton>
            </div>
            <pre class="mt-1.5 font-mono text-xs opacity-80">npx grtblog-ext dev --port 5174</pre>
            <div class="mt-1 text-[11px] opacity-60">
              在扩展仓库根目录或子包目录启动后，在左侧填入
              <code class="font-mono">http://localhost:5174</code> 点击「连接并渲染」。
            </div>
          </div>

          <div class="rounded-lg border border-neutral-200/70 p-3.5 dark:border-neutral-800">
            <div class="flex items-center justify-between text-xs font-medium">
              <span>方式 B：Vite 构建预览（通用静态服务）</span>
              <NButton
                text
                size="tiny"
                type="primary"
                @click="copyText('npx vite build && npx vite preview --port 5174 --cors', '命令')"
              >
                复制命令
              </NButton>
            </div>
            <pre class="mt-1.5 font-mono text-xs opacity-80">
npx vite build && npx vite preview --port 5174 --cors</pre>
            <div class="mt-1 text-[11px] opacity-60">
              然后在左侧填入
              <code class="font-mono">http://localhost:5174/entry.js</code> 点击「连接并渲染」。
            </div>
          </div>
        </div>
      </div>

      <iframe
        v-else
        ref="frameRef"
        :src="sandboxBaseUrl"
        class="h-full min-h-[480px] w-full flex-1 border-0"
        @load="frameReady = true"
      />
    </div>
  </div>
</template>

<style scoped></style>
