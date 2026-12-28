<script setup lang="ts">
import 'cropperjs/dist/cropper.css'
import 'vue-picture-cropper/style.css'
import { NButton, NTooltip } from 'naive-ui'
import { computed, shallowRef } from 'vue'
import { useCropper } from 'vue-picture-cropper'

const props = defineProps<{
  imageUrl: string
}>()

const emit = defineEmits<{
  cropChange: [canvas: HTMLCanvasElement | null]
}>()

const flippedX = shallowRef(false)

function emitCroppedCanvas() {
  const instance = cropper.getInstance()
  if (!instance) {
    emit('cropChange', null)
    return
  }
  const canvas = instance.getCroppedCanvas({
    width: 512,
    height: 512,
    imageSmoothingEnabled: true,
    imageSmoothingQuality: 'high',
  })
  emit('cropChange', canvas ?? null)
}

const [CropperComponent, cropper] = useCropper(
  computed(() => ({
    boxStyle: {
      width: '100%',
      height: '100%',
      backgroundColor: 'transparent',
      margin: 'auto',
    },
    img: props.imageUrl,
    options: {
      viewMode: 1,
      dragMode: 'move',
      aspectRatio: 1,
      autoCropArea: 1,
      cropBoxMovable: true,
      cropBoxResizable: true,
      responsive: true,
      background: true,
      ready: emitCroppedCanvas,
      cropend: emitCroppedCanvas,
      zoom: emitCroppedCanvas,
    },
  })),
)

function handleZoom(ratio: number) {
  cropper.getInstance()?.zoom(ratio)
  emitCroppedCanvas()
}

function handleRotate(degree: number) {
  cropper.getInstance()?.rotate(degree)
  emitCroppedCanvas()
}

function handleFlipX() {
  flippedX.value = !flippedX.value
  cropper.getInstance()?.scaleX(flippedX.value ? -1 : 1)
  emitCroppedCanvas()
}

function handleReset() {
  flippedX.value = false
  cropper.reset()
  emitCroppedCanvas()
}
</script>

<template>
  <div class="flex flex-col gap-2.5">
    <div
      class="cropper-stage relative h-72 w-full overflow-hidden rounded-lg border border-neutral-200 bg-neutral-100 dark:border-neutral-700 dark:bg-neutral-900"
    >
      <CropperComponent />
    </div>

    <div class="flex flex-wrap items-center justify-between gap-1.5">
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
        重置裁剪
      </NButton>
    </div>
  </div>
</template>

<style scoped>
.cropper-stage :deep(.cropper-view-box) {
  outline: 1px solid rgba(20, 184, 166, 0.85);
}
</style>
