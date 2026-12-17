<script setup lang="ts">
import chroma from 'chroma-js'
import {
  NAlert,
  NButton,
  NCheckbox,
  NCheckboxGroup,
  NInput,
  NModal,
  NRadio,
  NRadioGroup,
  NSelect,
  NSpace,
  useThemeVars,
} from 'naive-ui'
import { computed, ref, watch } from 'vue'

import { FOCUS_OPTIONS, TONE_OPTIONS } from '../model/types'

import type {
  AnnualAIModelOption,
  AnnualAIPreferences,
  AnnualReportFocus,
  AnnualReportTone,
} from '../model/types'

defineOptions({
  name: 'AnnualAIConsentModal',
})

const show = defineModel<boolean>('show', { required: true })

const props = defineProps<{
  year: number
  models: AnnualAIModelOption[]
  initialPreferences: AnnualAIPreferences
  generating: boolean
}>()

const emit = defineEmits<{
  confirm: [prefs: AnnualAIPreferences]
}>()

const modelRecordId = ref<number | null>(null)
const tone = ref<AnnualReportTone>('warm')
const focuses = ref<AnnualReportFocus[]>(['writing', 'interaction', 'outlook'])
const ownerNote = ref('')
const agreed = ref(false)
const themeVars = useThemeVars()

const modelOptions = computed(() =>
  props.models.map((m) => ({
    label: `${m.name} (${m.providerName} · ${m.modelId})`,
    value: m.id,
  })),
)

function toneCardStyle(value: AnnualReportTone) {
  const active = tone.value === value
  return {
    borderColor: active ? themeVars.value.primaryColor : themeVars.value.borderColor,
    borderRadius: themeVars.value.borderRadius,
    backgroundColor: active
      ? chroma(themeVars.value.primaryColor).alpha(0.06).css()
      : 'transparent',
  }
}

watch(
  () => show.value,
  (visible) => {
    if (visible) {
      modelRecordId.value =
        props.initialPreferences.modelRecordId ?? props.models[0]?.id ?? null
      tone.value = props.initialPreferences.tone
      focuses.value = [...props.initialPreferences.focuses]
      ownerNote.value = props.initialPreferences.ownerNote
      agreed.value = false
    }
  },
)

function handleConfirm() {
  if (!agreed.value || !modelRecordId.value) return
  emit('confirm', {
    modelRecordId: modelRecordId.value,
    tone: tone.value,
    focuses: focuses.value.length > 0 ? focuses.value : ['writing', 'interaction', 'outlook'],
    ownerNote: ownerNote.value.trim(),
  })
}
</script>

<template>
  <NModal
    v-model:show="show"
    preset="card"
    :title="`定制 ${year} 年度 AI 报告`"
    class="w-full max-w-xl"
    :mask-closable="!generating"
  >
    <div class="flex flex-col gap-5">
      <NAlert
        type="info"
        :bordered="false"
      >
        开启后，服务端会将 {{ year }} 年的<strong>运营汇总指标、热门文章/手记标题与摘要、少量公开评论摘录</strong>发送至你选择的 AI 模型，生成的报告将按年份持久化保存。
      </NAlert>

      <div>
        <div class="mb-2 text-sm font-medium text-neutral-700 dark:text-neutral-200">
          生成模型
        </div>
        <NSelect
          v-model:value="modelRecordId"
          :options="modelOptions"
          placeholder="请选择已启用的 AI 模型"
          filterable
        />
      </div>

      <div>
        <div class="mb-2 text-sm font-medium text-neutral-700 dark:text-neutral-200">
          文风基调
        </div>
        <NRadioGroup v-model:value="tone">
          <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
            <label
              v-for="opt in TONE_OPTIONS"
              :key="opt.value"
              class="tone-option-card flex cursor-pointer items-start gap-2 border p-2.5 transition-colors"
              :style="toneCardStyle(opt.value)"
            >
              <NRadio
                :value="opt.value"
                class="mt-0.5"
              />
              <div>
                <div class="text-sm font-medium text-neutral-700 dark:text-neutral-200">
                  {{ opt.label }}
                </div>
                <div class="text-xs text-neutral-400">
                  {{ opt.description }}
                </div>
              </div>
            </label>
          </div>
        </NRadioGroup>
      </div>

      <div>
        <div class="mb-2 text-sm font-medium text-neutral-700 dark:text-neutral-200">
          重点关注维度
        </div>
        <NCheckboxGroup v-model:value="focuses">
          <NSpace :size="[16, 10]">
            <NCheckbox
              v-for="opt in FOCUS_OPTIONS"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </NSpace>
        </NCheckboxGroup>
      </div>

      <div>
        <div class="mb-2 text-sm font-medium text-neutral-700 dark:text-neutral-200">
          站长补充说明（可选）
        </div>
        <NInput
          v-model:value="ownerNote"
          type="textarea"
          :rows="3"
          :maxlength="300"
          show-count
          placeholder="例如：今年换了新城市、重点折腾了某个开源项目，或希望报告里特别回顾的一件事…"
        />
      </div>

      <NCheckbox v-model:checked="agreed">
        我同意将上述 {{ year }} 年度运营数据与精选内容摘要发送给已配置的 AI 模型以生成报告
      </NCheckbox>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <NButton
          size="small"
          :disabled="generating"
          @click="show = false"
        >
          取消
        </NButton>
        <NButton
          size="small"
          type="primary"
          :disabled="!agreed || !modelRecordId"
          :loading="generating"
          @click="handleConfirm"
        >
          确认并生成
        </NButton>
      </div>
    </template>
  </NModal>
</template>

<style scoped>
.tone-option-card:hover {
  border-color: v-bind('themeVars.primaryColorHover') !important;
}
</style>
