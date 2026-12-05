<script setup lang="ts">
import { validateExtensionManifest, validateRepoManifest } from '@shared/extensions'
import {
  NAlert,
  NButton,
  NInput,
  NRadioButton,
  NRadioGroup,
  NTabs,
  NTabPane,
  NTag,
  useMessage,
} from 'naive-ui'
import { computed, ref } from 'vue'

const message = useMessage()

const REPO_TEMPLATE = `{
  "schemaVersion": 1,
  "namespace": "your-namespace",
  "repository": "https://github.com/yourname/grtblog-extensions",
  "extensions": [
    { "name": "hello-widget", "path": "packages/hello-widget" }
  ]
}`

const MANIFEST_TEMPLATE = `{
  "schemaVersion": 1,
  "name": "hello-widget",
  "version": "0.1.0",
  "kind": "block",
  "displayName": "Hello Widget",
  "description": "使用 @grtblog/extension-sdk 构建的互动组件",
  "author": "yourname",
  "license": "MIT",
  "engine": { "sdk": 1 },
  "entry": "dist/entry.js",
  "style": "dist/style.css",
  "isolation": "shadow",
  "block": {
    "label": "Hello 组件",
    "attrs": [
      { "key": "title", "label": "标题", "defaultValue": "你好，世界" }
    ],
    "insertTemplate": "::: ext use=\\"your-namespace/hello-widget\\" title=\\"你好，世界\\"\\n\\n:::",
    "reserveHeight": "96px",
    "fallbackText": "该组件需要启用 JavaScript 才能查看。"
  }
}`

const VITE_TEMPLATE = `import { defineConfig } from 'vite'
import { grtblogExtensionPlugin } from '@grtblog/extension-sdk/vite'

export default defineConfig({
  build: {
    lib: {
      entry: 'src/entry.ts',
      formats: ['es'],
      fileName: () => 'entry.js',
    },
    outDir: 'dist',
    emptyOutDir: true,
    cssFileName: 'style',
  },
  plugins: [grtblogExtensionPlugin()],
})`

const ENTRY_TEMPLATE = `import { defineBlock } from '@grtblog/extension-sdk'
import '@grtblog/extension-sdk/tokens.css'
import './style.css'

export default defineBlock({
  mount(target, props, sdk) {
    const box = document.createElement('div')
    box.className = 'hello-card'
    box.textContent = \`\${props.attrs.title || 'Hello'} (\${sdk.theme})\`

    const stopTheme = sdk.onThemeChange((theme) => {
      box.dataset.theme = theme
    })

    target.appendChild(box)
    return () => {
      stopTheme()
      target.replaceChildren()
    }
  },
})`

const TEMPLATE_ITEMS = [
  { key: 'repo', label: 'grtblog-extensions.json', code: REPO_TEMPLATE },
  { key: 'manifest', label: 'extension.json', code: MANIFEST_TEMPLATE },
  { key: 'vite', label: 'vite.config.ts', code: VITE_TEMPLATE },
  { key: 'entry', label: 'src/entry.ts', code: ENTRY_TEMPLATE },
]

const HOST_SDK_INDEX = [
  { name: 'sdk.apiVersion', type: '1', desc: '当前宿主 SDK 协议版本号' },
  { name: 'sdk.extensionId', type: 'string', desc: '当前扩展完整 ID（namespace/name）' },
  {
    name: 'sdk.theme / onThemeChange(cb)',
    type: "'light' | 'dark'",
    desc: '读取并实时订阅站点明暗主题切换',
  },
  {
    name: 'sdk.reducedMotion / onReducedMotionChange(cb)',
    type: 'boolean',
    desc: '监听系统“减弱动态效果”偏好',
  },
  {
    name: 'sdk.signal',
    type: 'AbortSignal',
    desc: '组件卸载或切换时自动 abort，可直接传给事件/定时器',
  },
  {
    name: 'sdk.context',
    type: '{ contentType, contentId, slug, title, locale }',
    desc: '当前宿主文章/手记/页面只读上下文',
  },
  {
    name: 'sdk.assetUrl(relPath)',
    type: 'string',
    desc: '将包内相对资源路径解析为内容寻址安全 URL',
  },
  {
    name: 'sdk.ui.toast(msg, variant)',
    type: 'void',
    desc: '调用站点统一提示条（info / success / warning / error）',
  },
]

const activeTemplate = ref('manifest')
const validateTarget = ref<'extension' | 'repo'>('extension')
const manifestInput = ref(MANIFEST_TEMPLATE)

const validationResult = computed(() => {
  try {
    const parsed: unknown = JSON.parse(manifestInput.value)
    return validateTarget.value === 'extension'
      ? validateExtensionManifest(parsed)
      : validateRepoManifest(parsed)
  } catch (err) {
    return {
      ok: false as const,
      errors: [
        {
          path: '$',
          code: 'invalid_json',
          message: err instanceof Error ? err.message : 'JSON 解析失败',
        },
      ],
    }
  }
})

function switchValidateTarget(next: 'extension' | 'repo') {
  validateTarget.value = next
  manifestInput.value = next === 'extension' ? MANIFEST_TEMPLATE : REPO_TEMPLATE
}

async function copyCode(code: string, label: string) {
  try {
    await navigator.clipboard.writeText(code)
    message.success(`已复制 ${label}`)
  } catch {
    message.error('复制失败，请手动复制')
  }
}
</script>

<template>
  <div class="flex flex-col gap-5">
    <div class="grid grid-cols-1 gap-3 md:grid-cols-4">
      <div class="rounded-lg border border-neutral-200/70 p-3.5 dark:border-neutral-800">
        <div class="text-xs font-medium opacity-60">STEP 1</div>
        <div class="mt-1 font-medium">安装 SDK</div>
        <p class="mt-1 text-xs opacity-75">
          在扩展仓库安装 <code class="font-mono">@grtblog/extension-sdk</code>，引入类型、设计 Token
          与 Vite 插件。
        </p>
      </div>
      <div class="rounded-lg border border-neutral-200/70 p-3.5 dark:border-neutral-800">
        <div class="text-xs font-medium opacity-60">STEP 2</div>
        <div class="mt-1 font-medium">编写挂载逻辑</div>
        <p class="mt-1 text-xs opacity-75">
          使用 <code class="font-mono">defineBlock</code> 导出纯 ESM，挂载到
          <code class="font-mono">target</code> 并返回 cleanup。
        </p>
      </div>
      <div class="rounded-lg border border-neutral-200/70 p-3.5 dark:border-neutral-800">
        <div class="text-xs font-medium opacity-60">STEP 3</div>
        <div class="mt-1 font-medium">本地联调构建</div>
        <p class="mt-1 text-xs opacity-75">
          运行 <code class="font-mono">npx grtblog-ext dev --port 5174</code> 或
          <code class="font-mono">npx vite preview --port 5174 --cors</code
          >，即可在「实时调试台」或文章预览里联调。
        </p>
      </div>
      <div class="rounded-lg border border-neutral-200/70 p-3.5 dark:border-neutral-800">
        <div class="text-xs font-medium opacity-60">STEP 4</div>
        <div class="mt-1 font-medium">提交产物并安装</div>
        <p class="mt-1 text-xs opacity-75">
          构建插件自动生成 <code class="font-mono">manifest.lock.json</code>，连同
          <code class="font-mono">dist/</code> 推到 Git 后即可在市场同步安装。
        </p>
      </div>
    </div>

    <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
      <div
        class="flex flex-col gap-2.5 rounded-lg border border-neutral-200/70 p-4 dark:border-neutral-800"
      >
        <div class="flex items-center justify-between">
          <span class="text-sm font-medium">快速起步模板</span>
          <NButton
            secondary
            size="tiny"
            @click="
              () => {
                const cur = TEMPLATE_ITEMS.find((t) => t.key === activeTemplate)
                if (cur) void copyCode(cur.code, cur.label)
              }
            "
          >
            复制当前模板
          </NButton>
        </div>

        <NTabs
          v-model:value="activeTemplate"
          type="card"
          size="small"
        >
          <NTabPane
            v-for="tpl in TEMPLATE_ITEMS"
            :key="tpl.key"
            :name="tpl.key"
            :tab="tpl.label"
          >
            <pre
              class="max-h-[300px] overflow-auto rounded border border-neutral-200/60 bg-neutral-50/70 p-3 font-mono text-xs leading-relaxed dark:border-neutral-800 dark:bg-neutral-900/60"
              >{{ tpl.code }}</pre>
          </NTabPane>
        </NTabs>
      </div>

      <div
        class="flex flex-col gap-2.5 rounded-lg border border-neutral-200/70 p-4 dark:border-neutral-800"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="text-sm font-medium">清单在线校验器</span>
          <NRadioGroup
            :value="validateTarget"
            size="small"
            @update:value="switchValidateTarget"
          >
            <NRadioButton value="extension">extension.json</NRadioButton>
            <NRadioButton value="repo">grtblog-extensions.json</NRadioButton>
          </NRadioGroup>
        </div>

        <NInput
          v-model:value="manifestInput"
          type="textarea"
          :autosize="{ minRows: 9, maxRows: 12 }"
          class="font-mono text-xs"
        />

        <NAlert
          v-if="validationResult.ok"
          type="success"
          :bordered="false"
        >
          校验通过，结构完全符合 GrtBlog Extension v1 规范。
        </NAlert>
        <NAlert
          v-else
          type="error"
          :bordered="false"
        >
          <div class="flex flex-col gap-1 text-xs">
            <div
              v-for="(err, idx) in validationResult.errors"
              :key="idx"
            >
              <code class="font-mono font-semibold">{{ err.path }}</code
              >：{{ err.message }}
            </div>
          </div>
        </NAlert>
      </div>
    </div>

    <div class="rounded-lg border border-neutral-200/70 p-4 dark:border-neutral-800">
      <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
        <span class="text-sm font-medium">HostSDK v1 API 索引</span>
        <div class="flex flex-wrap gap-1.5">
          <NTag
            size="small"
            :bordered="false"
          >
            禁止裸外部 import
          </NTag>
          <NTag
            size="small"
            :bordered="false"
          >
            默认 Shadow DOM（可选 Light）
          </NTag>
          <NTag
            size="small"
            :bordered="false"
          >
            单文件 ≤ 5MB · 总包 ≤ 10MB
          </NTag>
        </div>
      </div>

      <div class="grid grid-cols-1 gap-2 md:grid-cols-2">
        <div
          v-for="apiItem in HOST_SDK_INDEX"
          :key="apiItem.name"
          class="flex flex-col gap-0.5 rounded border border-neutral-200/60 px-3 py-2 dark:border-neutral-800/80"
        >
          <div class="flex items-center justify-between gap-2">
            <code class="font-mono text-xs font-semibold">{{ apiItem.name }}</code>
            <span class="font-mono text-[11px] opacity-60">{{ apiItem.type }}</span>
          </div>
          <span class="text-xs opacity-75">{{ apiItem.desc }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped></style>
