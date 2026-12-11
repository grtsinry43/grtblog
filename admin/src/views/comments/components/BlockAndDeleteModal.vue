<script setup lang="ts">
import {
  NAlert,
  NButton,
  NCheckbox,
  NModal,
  NRadioButton,
  NRadioGroup,
  NSpace,
  NSpin,
  NTag,
  useMessage,
} from 'naive-ui'
import { computed, ref, watch } from 'vue'

import { blockAndDeleteComment } from '@/services/comments'

import type {
  BlockAndDeleteCommentResponse,
  BlockAndDeleteRange,
  Comment,
} from '@/types/comments'

interface Props {
  show: boolean
  comment: Comment | null
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'update:show': [value: boolean]
  completed: [result: BlockAndDeleteCommentResponse]
}>()

const message = useMessage()

const matchAuthorId = ref(false)
const matchEmail = ref(false)
const matchVisitorId = ref(false)
const matchIp = ref(false)
const range = ref<BlockAndDeleteRange>('24h')

const previewLoading = ref(false)
const submitting = ref(false)
const previewResult = ref<BlockAndDeleteCommentResponse | null>(null)
const previewError = ref<string | null>(null)

let previewSeq = 0

const rangeOptions: Array<{ label: string; value: BlockAndDeleteRange }> = [
  { label: '1 小时内', value: '1h' },
  { label: '24 小时内', value: '24h' },
  { label: '7 天内', value: '7d' },
  { label: '30 天内', value: '30d' },
  { label: '全部历史', value: 'all' },
]

const hasAuthorId = computed(() => Boolean(props.comment?.authorId && props.comment.authorId > 0))
const hasEmail = computed(() => Boolean(props.comment?.email?.trim()))
const hasVisitorId = computed(() => Boolean(props.comment?.visitorId?.trim()))
const hasIp = computed(() => Boolean(props.comment?.ip?.trim()))

function resetDefaults(comment: Comment | null) {
  matchAuthorId.value = Boolean(comment?.authorId && comment.authorId > 0)
  matchEmail.value = Boolean(comment?.email?.trim())
  matchVisitorId.value = Boolean(comment?.visitorId?.trim())
  matchIp.value = false
  range.value = '24h'
  previewResult.value = null
  previewError.value = null
}

const previewParams = computed(() => {
  if (!props.show || !props.comment) return null
  return {
    id: props.comment.id,
    matchAuthorId: matchAuthorId.value,
    matchEmail: matchEmail.value,
    matchVisitorId: matchVisitorId.value,
    matchIp: matchIp.value,
    range: range.value,
  }
})

async function fetchPreview(params: NonNullable<typeof previewParams.value>) {
  const seq = ++previewSeq
  previewLoading.value = true
  previewError.value = null
  try {
    const res = await blockAndDeleteComment(params.id, {
      matchAuthorId: params.matchAuthorId,
      matchEmail: params.matchEmail,
      matchVisitorId: params.matchVisitorId,
      matchIp: params.matchIp,
      range: params.range,
      dryRun: true,
    })
    if (seq !== previewSeq) return
    previewResult.value = res
  } catch (err) {
    if (seq !== previewSeq) return
    previewResult.value = null
    previewError.value = err instanceof Error ? err.message : '预览命中数量失败'
  } finally {
    if (seq === previewSeq) {
      previewLoading.value = false
    }
  }
}

watch(
  () => [props.show, props.comment?.id] as const,
  ([show]) => {
    if (show && props.comment) {
      resetDefaults(props.comment)
    }
  },
)

watch(previewParams, (params) => {
  if (params) {
    void fetchPreview(params)
  }
})

function handleClose() {
  if (submitting.value) return
  emit('update:show', false)
}

async function handleConfirm() {
  if (!props.comment || submitting.value) return
  submitting.value = true
  try {
    const res = await blockAndDeleteComment(props.comment.id, {
      matchAuthorId: matchAuthorId.value,
      matchEmail: matchEmail.value,
      matchVisitorId: matchVisitorId.value,
      matchIp: matchIp.value,
      range: range.value,
      dryRun: false,
    })
    message.success(`已封禁并删除 ${res.deletedCount} 条评论`)
    emit('completed', res)
    emit('update:show', false)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '封禁并删除失败')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    title="封禁并删除期间评论"
    class="block-delete-modal"
    :mask-closable="!submitting"
    :closable="!submitting"
    @update:show="handleClose"
  >
    <div
      v-if="comment"
      class="flex flex-col gap-4"
    >
      <n-alert
        type="warning"
        :bordered="false"
      >
        当前目标评论将标记为「已封禁」并软删除作为封禁记录保留；该期间内命中的其余评论将被<strong>物理删除（不可恢复，含其下的子回复）</strong>。封禁后该用户、邮箱或访客 ID 将无法再发表评论（博主本人评论已自动排除）。
      </n-alert>

      <div class="flex flex-col gap-2">
        <div class="text-sm font-medium">匹配身份维度（任一命中即匹配）</div>
        <div class="flex flex-col gap-2 rounded-md border border-gray-200 p-3 dark:border-gray-700">
          <n-checkbox
            v-model:checked="matchAuthorId"
            :disabled="!hasAuthorId"
          >
            <span>注册用户 ID：</span>
            <span class="font-mono text-xs text-gray-500">
              {{ hasAuthorId ? `#${comment.authorId}` : '无（访客评论）' }}
            </span>
          </n-checkbox>

          <n-checkbox
            v-model:checked="matchEmail"
            :disabled="!hasEmail"
          >
            <span>邮箱地址：</span>
            <span class="font-mono text-xs text-gray-500">
              {{ hasEmail ? comment.email : '无' }}
            </span>
          </n-checkbox>

          <n-checkbox
            v-model:checked="matchVisitorId"
            :disabled="!hasVisitorId"
          >
            <span>访客 ID：</span>
            <span class="font-mono text-xs text-gray-500">
              {{ hasVisitorId ? comment.visitorId : '无' }}
            </span>
          </n-checkbox>

          <n-checkbox
            v-model:checked="matchIp"
            :disabled="!hasIp"
          >
            <span>IP 地址（共享网络请谨慎勾选）：</span>
            <span class="font-mono text-xs text-gray-500">
              {{ hasIp ? comment.ip : '无' }}
            </span>
          </n-checkbox>
        </div>
      </div>

      <div class="flex flex-col gap-2">
        <div class="text-sm font-medium">清理时间范围（以该评论发布时间为基准向前追溯至当前）</div>
        <n-radio-group
          v-model:value="range"
          size="small"
        >
          <n-radio-button
            v-for="opt in rangeOptions"
            :key="opt.value"
            :value="opt.value"
          >
            {{ opt.label }}
          </n-radio-button>
        </n-radio-group>
      </div>

      <div class="rounded-md bg-gray-50 p-3 text-sm dark:bg-gray-800/60">
        <n-spin
          :show="previewLoading"
          size="small"
        >
          <div
            v-if="previewError"
            class="text-red-500"
          >
            {{ previewError }}
          </div>
          <div
            v-else-if="previewResult"
            class="flex flex-wrap items-center gap-2"
          >
            <span>预计将封禁并删除</span>
            <n-tag
              type="error"
              size="small"
              :bordered="false"
            >
              {{ previewResult.matchedCount }} 条评论
            </n-tag>
            <span class="text-xs text-gray-500">
              （涉及 {{ previewResult.affectedAreaIds.length }} 个评论区）
            </span>
          </div>
          <div
            v-else
            class="text-gray-400"
          >
            正在计算预计命中评论数...
          </div>
        </n-spin>
      </div>
    </div>

    <template #footer>
      <n-space justify="end">
        <n-button
          :disabled="submitting"
          @click="handleClose"
        >
          取消
        </n-button>
        <n-button
          type="error"
          :loading="submitting"
          :disabled="previewLoading || Boolean(previewError)"
          @click="handleConfirm"
        >
          确认封禁并删除{{ previewResult ? `（${previewResult.matchedCount} 条）` : '' }}
        </n-button>
      </n-space>
    </template>
  </n-modal>
</template>

<style scoped>
.block-delete-modal {
  width: 540px;
  max-width: 92vw;
}
</style>
