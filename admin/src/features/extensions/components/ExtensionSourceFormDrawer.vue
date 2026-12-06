<script setup lang="ts">
import {
  NAlert,
  NButton,
  NDrawer,
  NDrawerContent,
  NForm,
  NFormItem,
  NInput,
  NSpace,
  NSwitch,
  NTag,
} from 'naive-ui'
import { computed, reactive, watch } from 'vue'

import { ScrollContainer } from '@/components'

import type {
  CreateExtensionSourcePayload,
  ExtensionSourceRecord,
  UpdateExtensionSourcePayload,
} from '../model/types'

const visible = defineModel<boolean>('visible', { required: true })

const props = defineProps<{
  editingSource: ExtensionSourceRecord | null
  saving: boolean
}>()

const emit = defineEmits<{
  submit: [payload: CreateExtensionSourcePayload | UpdateExtensionSourcePayload]
}>()

const form = reactive({
  name: '',
  gitUrl: '',
  ref: 'main',
  authToken: '',
  clearAuthToken: false,
})

const isEdit = computed(() => Boolean(props.editingSource))
const drawerTitle = computed(() =>
  isEdit.value ? `编辑仓库源 · ${props.editingSource?.name ?? ''}` : '新增扩展 Git 仓库源',
)
const canSubmit = computed(() => Boolean(form.name.trim() && form.gitUrl.trim()))

watch(
  () => [visible.value, props.editingSource] as const,
  ([isOpen, source]) => {
    if (!isOpen) return
    if (source) {
      form.name = source.name
      form.gitUrl = source.gitUrl
      form.ref = source.ref
      form.authToken = ''
      form.clearAuthToken = false
    } else {
      form.name = ''
      form.gitUrl = ''
      form.ref = 'main'
      form.authToken = ''
      form.clearAuthToken = false
    }
  },
)

function handleSubmit() {
  if (!canSubmit.value) return
  if (isEdit.value) {
    const payload: UpdateExtensionSourcePayload = {
      name: form.name.trim(),
      gitUrl: form.gitUrl.trim(),
      ref: form.ref.trim(),
    }
    if (form.clearAuthToken) {
      payload.clearAuthToken = true
    } else if (form.authToken.trim()) {
      payload.authToken = form.authToken.trim()
    }
    emit('submit', payload)
    return
  }

  emit('submit', {
    name: form.name.trim(),
    gitUrl: form.gitUrl.trim(),
    ref: form.ref.trim(),
    authToken: form.authToken.trim(),
  })
}
</script>

<template>
  <NDrawer
    :show="visible"
    placement="right"
    width="min(500px, 100%)"
    @update:show="visible = $event"
  >
    <NDrawerContent
      :title="drawerTitle"
      closable
      header-style="padding: 20px 24px"
      body-style="padding: 0"
    >
      <ScrollContainer wrapper-class="flex flex-col gap-4">
        <NAlert
          type="info"
          :bordered="false"
        >
          仅支持公网可达的 HTTPS Git 仓库（内置 SSRF 与 50 MiB 拉取保护，禁止私有网段与本地回环）。
        </NAlert>

        <NForm label-placement="top">
          <NFormItem
            label="源名称"
            required
          >
            <NInput
              v-model:value="form.name"
              placeholder="例如：我的扩展合集"
            />
          </NFormItem>

          <NFormItem
            label="Git 仓库地址 (HTTPS)"
            required
          >
            <NInput
              v-model:value="form.gitUrl"
              :disabled="editingSource?.trust === 'official'"
              placeholder="https://github.com/username/grtblog-extensions.git"
            />
          </NFormItem>

          <NFormItem label="分支 / Tag (Ref)">
            <NInput
              v-model:value="form.ref"
              placeholder="留空则使用默认分支，如 main"
            />
          </NFormItem>

          <NFormItem label="访问令牌 (Access Token，可选)">
            <div class="w-full space-y-2">
              <div
                v-if="editingSource?.hasAuthToken"
                class="flex items-center justify-between rounded border border-[var(--divider-color)] px-3 py-2 text-xs"
              >
                <div class="flex items-center gap-2">
                  <NTag
                    size="small"
                    type="success"
                    :bordered="false"
                  >
                    已保存加密 Token
                  </NTag>
                  <span class="text-[var(--text-color-3)]">留空则保持不变</span>
                </div>
                <div class="flex items-center gap-2">
                  <span class="text-[var(--text-color-2)]">清除 Token</span>
                  <NSwitch v-model:value="form.clearAuthToken" />
                </div>
              </div>

              <NInput
                v-model:value="form.authToken"
                type="password"
                show-password-on="click"
                :disabled="form.clearAuthToken"
                :placeholder="
                  editingSource?.hasAuthToken
                    ? '输入新 Token 以覆盖（AES-256-GCM 加密存储）'
                    : '私有仓库填写 Personal Access Token，公开仓库留空'
                "
              />
            </div>
          </NFormItem>
        </NForm>
      </ScrollContainer>

      <template #footer>
        <NSpace justify="end">
          <NButton
            :disabled="saving"
            @click="visible = false"
          >
            取消
          </NButton>
          <NButton
            type="primary"
            :loading="saving"
            :disabled="!canSubmit"
            @click="handleSubmit"
          >
            {{ isEdit ? '保存修改' : '创建仓库源' }}
          </NButton>
        </NSpace>
      </template>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped></style>
