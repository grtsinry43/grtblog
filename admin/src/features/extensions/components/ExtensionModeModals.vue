<script setup lang="ts">
import { NAlert, NButton, NCheckbox, NModal, NSpace } from 'naive-ui'
import { ref } from 'vue'

import type { ExtensionMode } from '../model/types'

const props = defineProps<{
  switching: boolean
  enabledCommunityCount: number
}>()

const emit = defineEmits<{
  confirm: [mode: ExtensionMode, acceptDisclaimer: boolean]
}>()

const disclaimerVisible = ref(false)
const disclaimerChecked = ref(false)
const pendingTargetMode = ref<ExtensionMode | null>(null)
const downgradeVisible = ref(false)

function openDisclaimer(targetMode: ExtensionMode) {
  pendingTargetMode.value = targetMode
  disclaimerChecked.value = false
  disclaimerVisible.value = true
}

function openDowngrade() {
  downgradeVisible.value = true
}

function confirmDisclaimer() {
  if (!disclaimerChecked.value || !pendingTargetMode.value) return
  const target = pendingTargetMode.value
  disclaimerVisible.value = false
  pendingTargetMode.value = null
  emit('confirm', target, true)
}

function confirmDowngrade() {
  downgradeVisible.value = false
  emit('confirm', 'official', false)
}

defineExpose({
  openDisclaimer,
  openDowngrade,
})
</script>

<template>
  <!-- 第三方扩展风险提示弹窗 -->
  <NModal
    v-model:show="disclaimerVisible"
    preset="card"
    title="第三方扩展风险提示"
    class="max-w-[520px]"
    :mask-closable="false"
  >
    <div class="flex flex-col gap-3.5 text-sm leading-relaxed">
      <NAlert
        type="warning"
        :bordered="false"
      >
        开启「{{
          pendingTargetMode === 'developer' ? '开发者模式' : '第三方扩展源'
        }}」后，系统将允许从自定义 Git 仓库安装第三方扩展。
      </NAlert>

      <div class="space-y-2 text-[13px] text-[var(--text-color-2)]">
        <p>
          第三方扩展由其作者独立开发和维护，未经 GrtBlog
          官方审核。扩展代码会在访客的浏览器中运行，可能读取页面内容、发起网络请求，或影响页面性能与显示效果。
        </p>
        <p>
          GrtBlog 仅校验扩展的文件完整性（SHA-256
          内容哈希），不担保其安全性、可用性与合规性。因安装或使用第三方扩展造成的数据泄露、页面异常、访客投诉或法律风险，由站点管理员自行承担。
        </p>
        <p>
          请仅安装你信任的来源，并在启用前审阅扩展源码。随时关闭第三方扩展源将自动停用所有已启用的第三方扩展。
        </p>
      </div>

      <NCheckbox v-model:checked="disclaimerChecked">
        我已阅读并理解上述风险，愿意自行承担使用第三方扩展的责任
      </NCheckbox>
    </div>

    <template #footer>
      <NSpace justify="end">
        <NButton
          size="small"
          @click="disclaimerVisible = false"
        >
          取消
        </NButton>
        <NButton
          size="small"
          type="warning"
          :disabled="!disclaimerChecked"
          :loading="props.switching"
          @click="confirmDisclaimer"
        >
          确认开启
        </NButton>
      </NSpace>
    </template>
  </NModal>

  <!-- 关闭第三方源自动停用确认弹窗 -->
  <NModal
    v-model:show="downgradeVisible"
    preset="card"
    title="关闭第三方扩展源"
    class="max-w-[440px]"
  >
    <p class="text-sm leading-relaxed text-[var(--text-color-2)]">
      当前有
      <strong>{{ props.enabledCommunityCount }}</strong>
      个已启用的第三方扩展。切回仅官方源后，这些第三方扩展将自动停用（文件会保留，之后重新开启可再启用）。
    </p>

    <template #footer>
      <NSpace justify="end">
        <NButton
          size="small"
          @click="downgradeVisible = false"
        >
          取消
        </NButton>
        <NButton
          size="small"
          type="primary"
          :loading="props.switching"
          @click="confirmDowngrade"
        >
          确认并停用
        </NButton>
      </NSpace>
    </template>
  </NModal>
</template>
