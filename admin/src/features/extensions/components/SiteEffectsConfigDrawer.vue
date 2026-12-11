<script setup lang="ts">
import {
  NButton,
  NCard,
  NDivider,
  NDrawer,
  NDrawerContent,
  NDynamicTags,
  NEmpty,
  NFormItem,
  NInput,
  NSelect,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  useMessage,
} from 'naive-ui'
import { computed, ref, watch } from 'vue'

import { getSiteEffectsConfig, updateSiteEffectsConfig } from '../api/extensions-api'

import type { ExtensionRecord } from '../model/types'
import type { ExtensionParamDefinition, SiteEffectRule } from '@shared/extensions'
import type { SelectOption } from 'naive-ui'

const props = defineProps<{
  visible: boolean
  extensions: ExtensionRecord[]
  focusExtId?: string | null
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
}>()

const message = useMessage()

const loading = ref(false)
const saving = ref(false)
const enabled = ref(false)
const rules = ref<SiteEffectRule[]>([])
const selectedToAdd = ref<string | null>(null)

const siteEffectExtensions = computed(() =>
  props.extensions.filter((item) => item.kind === 'site-effect'),
)

const extensionById = computed(() => {
  const map = new Map<string, ExtensionRecord>()
  for (const item of siteEffectExtensions.value) {
    map.set(item.extId, item)
  }
  return map
})

const addableOptions = computed<SelectOption[]>(() =>
  siteEffectExtensions.value.map((item) => ({
    label: `${item.manifest?.displayName || item.name}${item.enabled ? '' : '（未启用）'}`,
    value: item.extId,
  })),
)

const scheduleTypeOptions: SelectOption[] = [
  { label: '全天候生效', value: 'always' },
  { label: '指定日期区间', value: 'range' },
]

function buildDefaultParams(ext?: ExtensionRecord): Record<string, string> {
  const result: Record<string, string> = {}
  const params = ext?.manifest?.params
  if (!Array.isArray(params)) return result
  for (const def of params) {
    if (def.defaultValue !== undefined && def.defaultValue !== '') {
      result[def.key] = def.defaultValue
    }
  }
  return result
}

function getParamDefs(extId: string): ExtensionParamDefinition[] {
  return extensionById.value.get(extId)?.manifest?.params ?? []
}

function isSwitchTruthy(value: string | undefined, defaultValue?: string): boolean {
  const raw = (value ?? defaultValue ?? '').trim().toLowerCase()
  return raw === 'true' || raw === '1' || raw === 'yes'
}

function createRule(extId: string): SiteEffectRule {
  const ext = extensionById.value.get(extId)
  return {
    use: extId,
    enabled: true,
    params: buildDefaultParams(ext),
    schedule: { type: 'always' },
    routes: ['*'],
  }
}

async function loadConfig() {
  loading.value = true
  try {
    const cfg = await getSiteEffectsConfig()
    enabled.value = Boolean(cfg?.enabled)
    rules.value = Array.isArray(cfg?.rules)
      ? cfg.rules.map((r) => ({
          use: r.use,
          enabled: Boolean(r.enabled),
          params: { ...(r.params ?? {}) },
          schedule: r.schedule
            ? {
                type: r.schedule.type === 'range' ? 'range' : 'always',
                start: r.schedule.start ?? '',
                end: r.schedule.end ?? '',
              }
            : { type: 'always' },
          routes: Array.isArray(r.routes) && r.routes.length > 0 ? [...r.routes] : ['*'],
        }))
      : []

    if (props.focusExtId && !rules.value.some((r) => r.use === props.focusExtId)) {
      selectedToAdd.value = props.focusExtId
    }
  } catch (err) {
    message.error(err instanceof Error ? err.message : '加载全站效果配置失败')
  } finally {
    loading.value = false
  }
}

watch(
  () => props.visible,
  (val) => {
    if (val) {
      void loadConfig()
    }
  },
)

function handleAddRule() {
  const extId = selectedToAdd.value
  if (!extId) return
  if (rules.value.length >= 10) {
    message.warning('最多只能配置 10 条全站效果规则')
    return
  }
  rules.value.push(createRule(extId))
  selectedToAdd.value = null
}

function moveRule(index: number, delta: -1 | 1) {
  const target = index + delta
  if (target < 0 || target >= rules.value.length) return
  const next = [...rules.value]
  const [moved] = next.splice(index, 1)
  if (!moved) return
  next.splice(target, 0, moved)
  rules.value = next
}

function removeRule(index: number) {
  rules.value = rules.value.filter((_, idx) => idx !== index)
}

function updateParamValue(rule: SiteEffectRule, key: string, value: string) {
  if (!rule.params) {
    rule.params = {}
  }
  rule.params[key] = value
}

function updateScheduleType(rule: SiteEffectRule, nextType: 'always' | 'range') {
  rule.schedule =
    nextType === 'range'
      ? {
          type: 'range',
          start: rule.schedule?.start || '12-20',
          end: rule.schedule?.end || '01-15',
        }
      : { type: 'always' }
}

async function handleSave() {
  saving.value = true
  try {
    await updateSiteEffectsConfig({
      enabled: enabled.value,
      rules: rules.value.map((r) => ({
        use: r.use,
        enabled: r.enabled,
        params: r.params && Object.keys(r.params).length > 0 ? r.params : undefined,
        schedule:
          r.schedule?.type === 'range'
            ? {
                type: 'range',
                start: (r.schedule.start ?? '').trim(),
                end: (r.schedule.end ?? '').trim(),
              }
            : { type: 'always' },
        routes: r.routes && r.routes.length > 0 ? r.routes : ['*'],
      })),
    })
    message.success('全站效果规则已保存')
    emit('update:visible', false)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '保存全站效果规则失败')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <NDrawer
    :show="visible"
    :width="640"
    @update:show="(val: boolean) => emit('update:visible', val)"
  >
    <NDrawerContent
      title="全站效果规则"
      :native-scrollbar="false"
      closable
    >
      <NSpin :show="loading">
        <div class="flex flex-col gap-5">
          <div class="flex items-center justify-between gap-4">
            <div>
              <div class="text-sm font-medium">启用全站效果</div>
              <div class="mt-0.5 text-xs text-naive-text3">
                仅在浏览器空闲时异步加载，不影响首屏 SSR 与
                SEO；同一时间仅生效第一条匹配规则，访客可在页脚关闭
              </div>
            </div>
            <NSwitch v-model:value="enabled" />
          </div>

          <NDivider style="margin: 0" />

          <div class="flex items-center gap-2">
            <NSelect
              v-model:value="selectedToAdd"
              clearable
              placeholder="选择已安装的站点效果扩展以添加规则"
              :options="addableOptions"
              class="flex-1"
            />
            <NButton
              type="primary"
              secondary
              :disabled="!selectedToAdd || rules.length >= 10"
              @click="handleAddRule"
            >
              添加规则
            </NButton>
          </div>

          <NEmpty
            v-if="rules.length === 0"
            description="暂未配置全站效果规则"
            class="py-8"
          />

          <div
            v-else
            class="flex flex-col gap-3"
          >
            <NCard
              v-for="(rule, index) in rules"
              :key="`${rule.use}-${index}`"
              size="small"
              embedded
            >
              <div class="flex flex-col gap-3">
                <div class="flex items-center justify-between gap-2">
                  <div class="flex min-w-0 items-center gap-2">
                    <NTag
                      size="tiny"
                      :bordered="false"
                      type="info"
                    >
                      #{{ index + 1 }}
                    </NTag>
                    <span class="truncate text-sm font-medium">
                      {{ extensionById.get(rule.use)?.manifest?.displayName || rule.use }}
                    </span>
                    <NTag
                      v-if="!extensionById.get(rule.use)"
                      size="tiny"
                      type="error"
                      :bordered="false"
                    >
                      未安装
                    </NTag>
                    <NTag
                      v-else-if="!extensionById.get(rule.use)?.enabled"
                      size="tiny"
                      type="warning"
                      :bordered="false"
                    >
                      扩展未启用
                    </NTag>
                  </div>

                  <NSpace
                    align="center"
                    :size="6"
                  >
                    <NSwitch
                      v-model:value="rule.enabled"
                      size="small"
                    />
                    <NButton
                      size="tiny"
                      quaternary
                      :disabled="index === 0"
                      @click="moveRule(index, -1)"
                    >
                      上移
                    </NButton>
                    <NButton
                      size="tiny"
                      quaternary
                      :disabled="index === rules.length - 1"
                      @click="moveRule(index, 1)"
                    >
                      下移
                    </NButton>
                    <NButton
                      size="tiny"
                      quaternary
                      type="error"
                      @click="removeRule(index)"
                    >
                      删除
                    </NButton>
                  </NSpace>
                </div>

                <!-- Dynamic extension params -->
                <div
                  v-if="getParamDefs(rule.use).length > 0"
                  class="grid grid-cols-1 gap-2 sm:grid-cols-2"
                >
                  <NFormItem
                    v-for="param in getParamDefs(rule.use)"
                    :key="param.key"
                    :label="param.label || param.key"
                    :show-feedback="false"
                    size="small"
                  >
                    <NSwitch
                      v-if="param.inputType === 'switch'"
                      size="small"
                      :value="isSwitchTruthy(rule.params?.[param.key], param.defaultValue)"
                      @update:value="
                        (val: boolean) => updateParamValue(rule, param.key, val ? 'true' : 'false')
                      "
                    />
                    <NInput
                      v-else
                      size="small"
                      :value="rule.params?.[param.key] ?? param.defaultValue ?? ''"
                      :placeholder="param.placeholder || param.key"
                      @update:value="(val: string) => updateParamValue(rule, param.key, val)"
                    />
                  </NFormItem>
                </div>

                <!-- Schedule -->
                <div class="grid grid-cols-1 gap-2 sm:grid-cols-3">
                  <NFormItem
                    label="生效时间"
                    :show-feedback="false"
                    size="small"
                  >
                    <NSelect
                      size="small"
                      :value="rule.schedule?.type === 'range' ? 'range' : 'always'"
                      :options="scheduleTypeOptions"
                      @update:value="(val: 'always' | 'range') => updateScheduleType(rule, val)"
                    />
                  </NFormItem>
                  <template v-if="rule.schedule?.type === 'range'">
                    <NFormItem
                      label="开始日期"
                      :show-feedback="false"
                      size="small"
                    >
                      <NInput
                        v-model:value="rule.schedule.start"
                        size="small"
                        placeholder="MM-DD 或 YYYY-MM-DD"
                      />
                    </NFormItem>
                    <NFormItem
                      label="结束日期"
                      :show-feedback="false"
                      size="small"
                    >
                      <NInput
                        v-model:value="rule.schedule.end"
                        size="small"
                        placeholder="MM-DD 或 YYYY-MM-DD"
                      />
                    </NFormItem>
                  </template>
                </div>

                <!-- Routes -->
                <NFormItem
                  label="生效路由（支持 *、/、/posts/*）"
                  :show-feedback="false"
                  size="small"
                >
                  <NDynamicTags
                    v-model:value="rule.routes"
                    size="small"
                  />
                </NFormItem>
              </div>
            </NCard>
          </div>
        </div>
      </NSpin>

      <template #footer>
        <NSpace justify="end">
          <NButton @click="emit('update:visible', false)">取消</NButton>
          <NButton
            type="primary"
            :loading="saving"
            @click="handleSave"
          >
            保存规则
          </NButton>
        </NSpace>
      </template>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped></style>
