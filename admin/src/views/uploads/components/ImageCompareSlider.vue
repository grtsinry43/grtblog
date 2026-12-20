<script setup lang="ts">
import { NButton, NButtonGroup } from 'naive-ui'
import { computed, shallowRef, useTemplateRef } from 'vue'

const props = defineProps<{
  originalSrc: string
  compressedSrc: string
  originalLabel?: string
  compressedLabel?: string
}>()

const stageRef = useTemplateRef<HTMLDivElement>('stage')
const splitPercent = shallowRef(50)
const dragging = shallowRef(false)
const zoomMode = shallowRef<'fit' | 'zoom'>('fit')

const clipStyle = computed(() => ({
  clipPath: `inset(0 ${100 - splitPercent.value}% 0 0)`,
}))

const dividerStyle = computed(() => ({
  left: `${splitPercent.value}%`,
}))

function updatePositionFromClientX(clientX: number) {
  const el = stageRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  if (rect.width <= 0) return
  const raw = ((clientX - rect.left) / rect.width) * 100
  splitPercent.value = Math.max(0, Math.min(100, Math.round(raw * 10) / 10))
}

function handlePointerDown(event: PointerEvent) {
  const el = stageRef.value
  if (!el) return
  dragging.value = true
  el.setPointerCapture(event.pointerId)
  updatePositionFromClientX(event.clientX)
}

function handlePointerMove(event: PointerEvent) {
  if (!dragging.value) return
  updatePositionFromClientX(event.clientX)
}

function handlePointerUp(event: PointerEvent) {
  if (!dragging.value) return
  dragging.value = false
  stageRef.value?.releasePointerCapture(event.pointerId)
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowLeft') {
    event.preventDefault()
    splitPercent.value = Math.max(0, splitPercent.value - 5)
  } else if (event.key === 'ArrowRight') {
    event.preventDefault()
    splitPercent.value = Math.min(100, splitPercent.value + 5)
  }
}
</script>

<template>
  <div class="compare-wrapper">
    <div class="compare-toolbar">
      <span class="compare-tip">左右拖动滑块对比原图与压缩后清晰度细节</span>
      <NButtonGroup size="tiny">
        <NButton
          :type="zoomMode === 'fit' ? 'primary' : 'default'"
          :secondary="zoomMode !== 'fit'"
          @click="zoomMode = 'fit'"
        >
          适应视野
        </NButton>
        <NButton
          :type="zoomMode === 'zoom' ? 'primary' : 'default'"
          :secondary="zoomMode !== 'zoom'"
          @click="zoomMode = 'zoom'"
        >
          2× 细节放大
        </NButton>
      </NButtonGroup>
    </div>

    <div
      ref="stage"
      class="compare-stage"
      :class="{ 'is-dragging': dragging, 'is-zoomed': zoomMode === 'zoom' }"
      @pointerdown="handlePointerDown"
      @pointermove="handlePointerMove"
      @pointerup="handlePointerUp"
      @pointercancel="handlePointerUp"
    >
      <img
        :src="props.compressedSrc"
        alt="压缩预览"
        class="compare-image compare-image-base"
        draggable="false"
      />
      <img
        :src="props.originalSrc"
        alt="原图"
        class="compare-image compare-image-overlay"
        :style="clipStyle"
        draggable="false"
      />

      <span class="badge badge-left">原图 {{ props.originalLabel ?? '' }}</span>
      <span class="badge badge-right">压缩预览 {{ props.compressedLabel ?? '' }}</span>

      <div
        class="divider"
        :style="dividerStyle"
        role="slider"
        tabindex="0"
        aria-label="对比滑块位置"
        :aria-valuemin="0"
        :aria-valuemax="100"
        :aria-valuenow="Math.round(splitPercent)"
        @keydown="handleKeydown"
      >
        <div class="divider-handle">⇄</div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.compare-wrapper {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.compare-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.compare-tip {
  font-size: 12px;
  color: var(--n-text-color-3);
}

.compare-stage {
  position: relative;
  width: 100%;
  height: 360px;
  overflow: hidden;
  border-radius: 8px;
  border: 1px solid var(--n-border-color);
  user-select: none;
  touch-action: none;
  cursor: ew-resize;
  background-color: #1c1c1e;
  background-image:
    linear-gradient(45deg, rgba(255, 255, 255, 0.06) 25%, transparent 25%),
    linear-gradient(-45deg, rgba(255, 255, 255, 0.06) 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, rgba(255, 255, 255, 0.06) 75%),
    linear-gradient(-45deg, transparent 75%, rgba(255, 255, 255, 0.06) 75%);
  background-size: 16px 16px;
  background-position:
    0 0,
    0 8px,
    8px -8px,
    -8px 0;
}

.compare-image {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: contain;
  pointer-events: none;
  transition: transform 0.2s ease;
}

.compare-stage.is-zoomed .compare-image {
  transform: scale(2);
  transform-origin: center center;
}

.badge {
  position: absolute;
  top: 10px;
  z-index: 3;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 500;
  color: #fff;
  background: rgba(0, 0, 0, 0.62);
  backdrop-filter: blur(4px);
  pointer-events: none;
}

.badge-left {
  left: 10px;
}

.badge-right {
  right: 10px;
}

.divider {
  position: absolute;
  top: 0;
  bottom: 0;
  z-index: 4;
  width: 2px;
  background: rgba(255, 255, 255, 0.92);
  box-shadow: 0 0 8px rgba(0, 0, 0, 0.55);
  transform: translateX(-1px);
  outline: none;
}

.divider-handle {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 30px;
  height: 30px;
  border-radius: 999px;
  background: #fff;
  color: #18181c;
  font-size: 13px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.35);
  transform: translate(-50%, -50%);
}
</style>
