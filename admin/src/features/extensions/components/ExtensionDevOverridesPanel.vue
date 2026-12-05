<script setup lang="ts">
import { EXTENSION_ID_REGEX, type ExtensionIsolation } from '@shared/extensions'
import {
  NAlert,
  NButton,
  NEmpty,
  NInput,
  NSelect,
  NSpace,
  NSwitch,
  NTag,
  useMessage,
} from 'naive-ui'
import { computed, ref } from 'vue'

import {
  isValidLocalDevUrl,
  type DevExtensionOverride,
  useExtensionDevOverrides,
} from '../composables/use-extension-dev-overrides'

const emit = defineEmits<{
  (e: 'open-playground', override: DevExtensionOverride): void
}>()

const message = useMessage()
const { overrides, upsertOverride, toggleOverride, removeOverride, bumpDevReloadNonce } =
  useExtensionDevOverrides()

const formExtId = ref('grtblog-demo/svelte-counter')
const formEntryUrl = ref('http://localhost:5174/entry.js')
const formStyleUrl = ref('http://localhost:5174/style.css')
const formIsolation = ref<ExtensionIsolation>('shadow')

const formValid = computed(
  () =>
    EXTENSION_ID_REGEX.test(formExtId.value.trim()) &&
    isValidLocalDevUrl(formEntryUrl.value) &&
    (!formStyleUrl.value.trim() || isValidLocalDevUrl(formStyleUrl.value)),
)

function handleAdd() {
  try {
    upsertOverride({
      extId: formExtId.value.trim(),
      entryUrl: formEntryUrl.value.trim(),
      styleUrl: formStyleUrl.value.trim(),
      isolation: formIsolation.value,
      enabled: true,
    })
    message.success(`已保存 ${formExtId.value.trim()} 的本地预览映射`)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '保存失败')
  }
}

function handleRefreshAll() {
  bumpDevReloadNonce()
  message.success('已向打开中的网页预览发送热重载信号')
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <NAlert
      type="info"
      :bordered="false"
    >
      启用本地映射后，你在「文章 / 手记 / 页面」编辑器中打开「网页预览」时，匹配扩展会优先加载你的
      <code class="font-mono text-xs">localhost</code>
      产物；映射仅保存在当前浏览器，不会影响正式访客。
    </NAlert>

    <div
      class="grid grid-cols-1 gap-3 rounded-lg border border-neutral-200/70 p-4 md:grid-cols-[1fr_1.3fr_1.1fr_130px_auto] dark:border-neutral-800"
    >
      <div class="flex flex-col gap-1">
        <span class="text-xs opacity-70">扩展 ID</span>
        <NInput
          v-model:value="formExtId"
          placeholder="namespace/name"
        />
      </div>
      <div class="flex flex-col gap-1">
        <span class="text-xs opacity-70">本地入口 URL</span>
        <NInput
          v-model:value="formEntryUrl"
          placeholder="http://localhost:5174/entry.js"
        />
      </div>
      <div class="flex flex-col gap-1">
        <span class="text-xs opacity-70">本地样式 URL（可选）</span>
        <NInput
          v-model:value="formStyleUrl"
          placeholder="http://localhost:5174/style.css"
        />
      </div>
      <div class="flex flex-col gap-1">
        <span class="text-xs opacity-70">DOM 隔离</span>
        <NSelect
          v-model:value="formIsolation"
          :options="[
            { label: 'Shadow', value: 'shadow' },
            { label: 'Light', value: 'light' },
          ]"
        />
      </div>
      <div class="flex items-end">
        <NButton
          type="primary"
          :disabled="!formValid"
          @click="handleAdd"
        >
          保存映射
        </NButton>
      </div>
    </div>

    <div class="flex items-center justify-between">
      <span class="text-sm font-medium">已配置映射（{{ overrides.length }}）</span>
      <NButton
        v-if="overrides.length > 0"
        secondary
        size="small"
        @click="handleRefreshAll"
      >
        强制刷新预览页
      </NButton>
    </div>

    <NEmpty
      v-if="overrides.length === 0"
      description="暂未添加本地预览映射"
      class="py-8"
    />

    <div
      v-else
      class="flex flex-col gap-2.5"
    >
      <div
        v-for="item in overrides"
        :key="item.extId"
        class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-neutral-200/70 px-4 py-3 dark:border-neutral-800"
      >
        <div class="flex min-w-0 flex-1 flex-col gap-1">
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-medium">{{ item.extId }}</span>
            <NTag
              size="small"
              :bordered="false"
            >
              {{ item.isolation === 'light' ? 'Light DOM' : 'Shadow DOM' }}
            </NTag>
            <NTag
              size="small"
              :type="item.enabled ? 'success' : 'default'"
              :bordered="false"
            >
              {{ item.enabled ? '生效中' : '已暂停' }}
            </NTag>
          </div>
          <div class="truncate font-mono text-xs opacity-70">
            {{ item.entryUrl }}
            <span v-if="item.styleUrl"> · {{ item.styleUrl }}</span>
          </div>
        </div>

        <NSpace
          align="center"
          :size="8"
        >
          <NSwitch
            :value="item.enabled"
            size="small"
            @update:value="(val) => toggleOverride(item.extId, val)"
          />
          <NButton
            secondary
            size="small"
            @click="emit('open-playground', item)"
          >
            调试台预览
          </NButton>
          <NButton
            quaternary
            size="small"
            type="error"
            @click="removeOverride(item.extId)"
          >
            删除
          </NButton>
        </NSpace>
      </div>
    </div>
  </div>
</template>

<style scoped></style>
