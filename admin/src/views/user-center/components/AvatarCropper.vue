<script setup lang="ts">
import 'cropperjs/dist/cropper.css'
import 'vue-picture-cropper/style.css'
import { NButton, NModal, NTooltip } from 'naive-ui'
import { computed, shallowRef } from 'vue'
import { useCropper } from 'vue-picture-cropper'

const props = defineProps<{
  visible: boolean
  cropperImg: string
  isUploading: boolean
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
  confirm: [file: File]
}>()

const flippedX = shallowRef(false)

const [CropperComponent, cropper] = useCropper(
  computed(() => ({
    boxStyle: {
      width: '100%',
      height: '100%',
      backgroundColor: 'transparent',
      margin: 'auto',
    },
    img: props.cropperImg,
    options: {
      viewMode: 1,
      dragMode: 'move',
      aspectRatio: 1,
      autoCropArea: 1,
      cropBoxMovable: true,
      cropBoxResizable: true,
      responsive: true,
      background: true,
    },
  })),
)

function handleZoom(ratio: number) {
  cropper.getInstance()?.zoom(ratio)
}

function handleRotate(degree: number) {
  cropper.getInstance()?.rotate(degree)
}

function handleFlipX() {
  flippedX.value = !flippedX.value
  cropper.getInstance()?.scaleX(flippedX.value ? -1 : 1)
}

function handleReset() {
  flippedX.value = false
  cropper.reset()
}

async function handleConfirm() {
  const instance = cropper.getInstance()
  if (!instance) return

  const canvas = instance.getCroppedCanvas({
    maxWidth: 768,
    maxHeight: 768,
    imageSmoothingEnabled: true,
    imageSmoothingQuality: 'high',
  })
  if (!canvas) return

  const blob = await new Promise<Blob | null>((resolve) => {
    canvas.toBlob(resolve, 'image/webp', 0.92)
  })
  if (!blob) return

  const file = new File([blob], `avatar-${Date.now().toString(36)}.webp`, {
    type: 'image/webp',
  })
  emit('confirm', file)
}
</script>

<template>
  <NModal
    :show="visible"
    preset="card"
    style="max-width: 600px"
    title="裁剪与缩放头像"
    :mask-closable="false"
    :closable="!isUploading"
    @update:show="emit('update:visible', $event)"
  >
    <div class="flex flex-col gap-3">
      <div
        class="avatar-cropper-stage h-80 w-full overflow-hidden rounded-lg border border-neutral-200 bg-neutral-100 dark:border-neutral-700 dark:bg-neutral-900"
      >
        <CropperComponent />
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-1.5">
          <NTooltip>
            <template #trigger>
              <NButton
                size="tiny"
                secondary
                @click="handleZoom(0.12)"
              >
                <template #icon><div class="iconify ph--magnifying-glass-plus" /></template>
              </NButton>
            </template>
            放大
          </NTooltip>

          <NTooltip>
            <template #trigger>
              <NButton
                size="tiny"
                secondary
                @click="handleZoom(-0.12)"
              >
                <template #icon><div class="iconify ph--magnifying-glass-minus" /></template>
              </NButton>
            </template>
            缩小
          </NTooltip>

          <NTooltip>
            <template #trigger>
              <NButton
                size="tiny"
                secondary
                @click="handleRotate(-90)"
              >
                <template #icon><div class="iconify ph--arrow-counter-clockwise" /></template>
              </NButton>
            </template>
            左旋 90°
          </NTooltip>

          <NTooltip>
            <template #trigger>
              <NButton
                size="tiny"
                secondary
                @click="handleRotate(90)"
              >
                <template #icon><div class="iconify ph--arrow-clockwise" /></template>
              </NButton>
            </template>
            右旋 90°
          </NTooltip>

          <NTooltip>
            <template #trigger>
              <NButton
                size="tiny"
                secondary
                @click="handleFlipX"
              >
                <template #icon><div class="iconify ph--flip-horizontal" /></template>
              </NButton>
            </template>
            水平翻转
          </NTooltip>
        </div>

        <NButton
          size="tiny"
          quaternary
          @click="handleReset"
        >
          重置范围
        </NButton>
      </div>
    </div>

    <template #footer>
      <div class="flex items-center justify-between gap-2">
        <span class="text-xs text-neutral-500">默认完整保留原图比例，导出为 768px 高清 WebP</span>
        <div class="flex gap-2">
          <NButton
            :disabled="isUploading"
            @click="emit('update:visible', false)"
            >取消</NButton
          >
          <NButton
            type="primary"
            :loading="isUploading"
            @click="handleConfirm"
            >确认并上传</NButton
          >
        </div>
      </div>
    </template>
  </NModal>
</template>

<style scoped>
.avatar-cropper-stage :deep(.cropper-view-box) {
  outline: 1px solid rgba(20, 184, 166, 0.85);
}
</style>
