<script setup lang="ts">
import { h } from 'vue'

import FaviconFieldInput from '@/features/favicon-studio/components/FaviconFieldInput.vue'
import { listSysConfigs, updateSysConfigs } from '@/services/sysconfig'

import ConfigPanel from '../ConfigPanel'

import type { ConfigItemCustomRenderer } from '@/components/config/ConfigItem'

const emit = defineEmits<{ 'dirty-change': [dirty: boolean] }>()

const customRenderers: Record<string, ConfigItemCustomRenderer> = {
  'site.favicon': ({ value, update }) =>
    h(FaviconFieldInput, {
      value: typeof value === 'string' && value ? value : null,
      'onUpdate:value': (next: string | null) => {
        update(next ?? '')
      },
    }),
}
</script>

<template>
  <ConfigPanel
    :list-fn="listSysConfigs"
    :update-fn="updateSysConfigs"
    title="站点信息"
    description="网站基础信息、OG 默认值与搜索支持。搜索与 AI 阅读分组可设置 robots.txt 爬取策略和 llms.txt 阅读指南；站点地图和正文目录自动生成。"
    :filter-groups="['site']"
    :exclude-item-keys="['site.theme_extend_info']"
    :custom-renderers="customRenderers"
    :on-dirty-change="(dirty: boolean) => emit('dirty-change', dirty)"
  />
</template>
