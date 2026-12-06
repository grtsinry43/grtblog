<script setup lang="ts">
import { NButton, NCard, NEmpty, NSpace, NTabPane, NTabs, NTag, useMessage } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'

import { ScrollContainer } from '@/components'
import { listWebsiteInfo } from '@/services/website-info'

import {
  type DevExtensionOverride,
  useExtensionDevOverrides,
} from '../composables/use-extension-dev-overrides'
import { useExtensionsCenter } from '../composables/use-extensions-center'

import ExtensionDevGuidePanel from './ExtensionDevGuidePanel.vue'
import ExtensionDevOverridesPanel from './ExtensionDevOverridesPanel.vue'
import ExtensionDevPlayground from './ExtensionDevPlayground.vue'
import ExtensionModeModals from './ExtensionModeModals.vue'

const message = useMessage()
const { activeOverrides } = useExtensionDevOverrides()
const { disclaimerAccepted, isDeveloperMode, modeSwitching, switchExtensionMode, extensions } =
  useExtensionsCenter(message)

const activeTab = ref<'playground' | 'overrides' | 'guide'>('playground')
const publicUrl = ref('')
const prefillOverride = ref<DevExtensionOverride | null>(null)
const modeModalsRef = ref<InstanceType<typeof ExtensionModeModals> | null>(null)

const activeCount = computed(() => activeOverrides.value.length)
const enabledCommunityCount = computed(
  () => extensions.value.filter((item) => item.enabled && item.sourceTrust !== 'official').length,
)

onMounted(async () => {
  try {
    const list = await listWebsiteInfo()
    const item = list?.find((info) => info.key === 'public_url')
    publicUrl.value = item?.value?.trim() ?? ''
  } catch (err) {
    message.error(err instanceof Error ? err.message : '加载站点 public_url 失败')
  }
})

function handleOpenPlayground(item: DevExtensionOverride) {
  prefillOverride.value = { ...item }
  activeTab.value = 'playground'
}

function handleEnableDeveloper() {
  if (!disclaimerAccepted.value) {
    modeModalsRef.value?.openDisclaimer('developer')
    return
  }
  void switchExtensionMode('developer', false)
}
</script>

<template>
  <ScrollContainer wrapper-class="flex flex-col gap-y-4">
    <NCard :bordered="false">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2.5">
          <div class="text-lg font-medium">扩展开发</div>
          <NTag
            v-if="isDeveloperMode && activeCount > 0"
            size="small"
            type="info"
            :bordered="false"
          >
            {{ activeCount }} 个本地映射生效中
          </NTag>
        </div>

        <NSpace
          align="center"
          :size="8"
        >
          <span class="text-xs opacity-65">SDK · 实时沙盒 · 文章预览本地映射</span>
        </NSpace>
      </div>
    </NCard>

    <NCard
      v-if="!isDeveloperMode"
      :bordered="false"
    >
      <NEmpty
        description="扩展开发工作台仅在开启「开发者模式」后可用"
        class="py-16"
      >
        <template #extra>
          <NButton
            type="primary"
            size="small"
            :loading="modeSwitching"
            @click="handleEnableDeveloper"
          >
            开启开发者模式
          </NButton>
        </template>
      </NEmpty>
    </NCard>

    <NCard
      v-else
      :bordered="false"
    >
      <NTabs
        v-model:value="activeTab"
        type="line"
        animated
      >
        <NTabPane
          name="playground"
          tab="实时调试台"
        >
          <ExtensionDevPlayground
            :public-url="publicUrl"
            :prefill-override="prefillOverride"
          />
        </NTabPane>

        <NTabPane
          name="overrides"
          tab="本地预览映射"
        >
          <ExtensionDevOverridesPanel @open-playground="handleOpenPlayground" />
        </NTabPane>

        <NTabPane
          name="guide"
          tab="开发指南与工具"
        >
          <ExtensionDevGuidePanel />
        </NTabPane>
      </NTabs>
    </NCard>

    <ExtensionModeModals
      ref="modeModalsRef"
      :switching="modeSwitching"
      :enabled-community-count="enabledCommunityCount"
      @confirm="switchExtensionMode"
    />
  </ScrollContainer>
</template>

<style scoped></style>
