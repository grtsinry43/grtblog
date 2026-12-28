<script setup lang="ts">
import { NColorPicker, NRadioButton, NRadioGroup, NSlider, NSwitch, NTag } from 'naive-ui'
import { computed } from 'vue'

import {
  DUOTONE_PRESETS,
  LINE_ART_PRESETS,
  STYLE_MODE_OPTIONS,
  type FaviconOutputFormat,
  type FaviconOutputSize,
  type FaviconShape,
  type FaviconStudioOptions,
  type FaviconStyleMode,
} from '../model/types'

const props = defineProps<{
  options: FaviconStudioOptions
}>()

const emit = defineEmits<{
  patch: [partial: Partial<FaviconStudioOptions>]
}>()

const activeStyleHint = computed(
  () => STYLE_MODE_OPTIONS.find((item) => item.value === props.options.style)?.hint ?? '',
)

function update<K extends keyof FaviconStudioOptions>(key: K, value: FaviconStudioOptions[K]) {
  emit('patch', { [key]: value } as Partial<FaviconStudioOptions>)
}

function applyDuotonePreset(dark: string, light: string) {
  emit('patch', { duotoneDark: dark, duotoneLight: light })
}

function applyLineArtPreset(stroke: string, background: string, transparentBackground: boolean) {
  emit('patch', {
    lineColor: stroke,
    lineBackground: background,
    lineTransparentBg: transparentBackground,
  })
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <!-- 1. 形状与底衬 -->
    <section class="control-card">
      <div class="control-title">形状与留白</div>

      <div class="flex flex-wrap items-center justify-between gap-2">
        <NRadioGroup
          :value="options.shape"
          size="small"
          @update:value="(v: FaviconShape) => update('shape', v)"
        >
          <NRadioButton value="circle">圆形</NRadioButton>
          <NRadioButton value="rounded">圆角矩形</NRadioButton>
          <NRadioButton value="square">方形</NRadioButton>
        </NRadioGroup>

        <div class="flex items-center gap-2 text-xs text-neutral-500">
          <span>填充底色</span>
          <NSwitch
            :value="options.fillBackground"
            size="small"
            @update:value="(v: boolean) => update('fillBackground', v)"
          />
          <NColorPicker
            v-if="options.fillBackground"
            :value="options.backgroundColor"
            :show-alpha="false"
            size="small"
            style="width: 72px"
            @update:value="(v: string) => update('backgroundColor', v)"
          />
        </div>
      </div>

      <div class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
        <div
          v-if="options.shape === 'rounded'"
          class="slider-field"
        >
          <div class="slider-header">
            <span>圆角比例</span>
            <span class="font-mono">{{ Math.round(options.roundedRatio * 100) }}%</span>
          </div>
          <NSlider
            :value="options.roundedRatio"
            :min="0.1"
            :max="0.45"
            :step="0.02"
            @update:value="(v: number) => update('roundedRatio', v)"
          />
        </div>

        <div class="slider-field">
          <div class="slider-header">
            <span>内边距留白</span>
            <span class="font-mono">{{ Math.round(options.paddingRatio * 100) }}%</span>
          </div>
          <NSlider
            :value="options.paddingRatio"
            :min="0"
            :max="0.22"
            :step="0.01"
            @update:value="(v: number) => update('paddingRatio', v)"
          />
        </div>
      </div>
    </section>

    <!-- 2. 风格化模式 -->
    <section class="control-card">
      <div class="mb-2 flex items-center justify-between gap-2">
        <span class="control-title mb-0">风格化滤镜</span>
        <span class="text-xs text-neutral-500">{{ activeStyleHint }}</span>
      </div>

      <div class="grid grid-cols-2 gap-2 sm:grid-cols-3">
        <button
          v-for="item in STYLE_MODE_OPTIONS"
          :key="item.value"
          type="button"
          class="style-pill"
          :class="{ 'style-pill-active': options.style === item.value }"
          @click="update('style', item.value as FaviconStyleMode)"
        >
          <span class="text-xs font-medium">{{ item.label }}</span>
        </button>
      </div>

      <!-- 原图精修参数 -->
      <div
        v-if="options.style === 'original'"
        class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2"
      >
        <div class="slider-field">
          <div class="slider-header">
            <span>对比度</span>
            <span class="font-mono">{{ options.contrast }}</span>
          </div>
          <NSlider
            :value="options.contrast"
            :min="-40"
            :max="60"
            :step="2"
            @update:value="(v: number) => update('contrast', v)"
          />
        </div>

        <div class="slider-field">
          <div class="slider-header">
            <span>饱和度</span>
            <span class="font-mono">{{ options.saturation }}</span>
          </div>
          <NSlider
            :value="options.saturation"
            :min="-100"
            :max="100"
            :step="5"
            @update:value="(v: number) => update('saturation', v)"
          />
        </div>
      </div>

      <!-- 简笔画 / 线稿参数 -->
      <div
        v-else-if="options.style === 'line-art'"
        class="mt-3 flex flex-col gap-3"
      >
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            v-for="preset in LINE_ART_PRESETS"
            :key="preset.id"
            type="button"
            class="preset-chip"
            @click="
              applyLineArtPreset(preset.stroke, preset.background, preset.transparentBackground)
            "
          >
            <span
              class="h-2.5 w-2.5 rounded-full border border-neutral-300"
              :style="{ backgroundColor: preset.stroke }"
            />
            <span>{{ preset.label }}</span>
          </button>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div class="slider-field">
            <div class="slider-header">
              <span>边缘阈值（越小线条越密）</span>
              <span class="font-mono">{{ options.lineThreshold }}</span>
            </div>
            <NSlider
              :value="options.lineThreshold"
              :min="20"
              :max="160"
              :step="2"
              @update:value="(v: number) => update('lineThreshold', v)"
            />
          </div>

          <div class="slider-field">
            <div class="slider-header">
              <span>线条强度</span>
              <span class="font-mono">{{ options.lineStrength.toFixed(1) }}×</span>
            </div>
            <NSlider
              :value="options.lineStrength"
              :min="0.8"
              :max="3"
              :step="0.1"
              @update:value="(v: number) => update('lineStrength', v)"
            />
          </div>
        </div>

        <div
          class="flex flex-wrap items-center gap-4 text-xs text-neutral-600 dark:text-neutral-300"
        >
          <label class="flex items-center gap-1.5">
            <span>线条色</span>
            <NColorPicker
              :value="options.lineColor"
              :show-alpha="false"
              size="small"
              style="width: 72px"
              @update:value="(v: string) => update('lineColor', v)"
            />
          </label>
          <label class="flex items-center gap-1.5">
            <span>透明背景</span>
            <NSwitch
              :value="options.lineTransparentBg"
              size="small"
              @update:value="(v: boolean) => update('lineTransparentBg', v)"
            />
          </label>
          <label
            v-if="!options.lineTransparentBg"
            class="flex items-center gap-1.5"
          >
            <span>底色</span>
            <NColorPicker
              :value="options.lineBackground"
              :show-alpha="false"
              size="small"
              style="width: 72px"
              @update:value="(v: string) => update('lineBackground', v)"
            />
          </label>
        </div>
      </div>

      <!-- 色阶海报参数 -->
      <div
        v-else-if="options.style === 'posterize'"
        class="mt-3 flex flex-col gap-3"
      >
        <div class="slider-field">
          <div class="slider-header">
            <span>色阶数量（2~8 阶）</span>
            <span class="font-mono">{{ options.posterizeLevels }} 阶</span>
          </div>
          <NSlider
            :value="options.posterizeLevels"
            :min="2"
            :max="8"
            :step="1"
            @update:value="(v: number) => update('posterizeLevels', v)"
          />
        </div>
        <div class="flex items-center gap-2 text-xs text-neutral-600 dark:text-neutral-300">
          <span>色块前平滑降噪</span>
          <NSwitch
            :value="options.posterizeSmooth"
            size="small"
            @update:value="(v: boolean) => update('posterizeSmooth', v)"
          />
        </div>
      </div>

      <!-- 双色印章参数 -->
      <div
        v-else-if="options.style === 'duotone'"
        class="mt-3 flex flex-col gap-3"
      >
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            v-for="preset in DUOTONE_PRESETS"
            :key="preset.id"
            type="button"
            class="preset-chip"
            @click="applyDuotonePreset(preset.dark, preset.light)"
          >
            <span
              class="h-2.5 w-2.5 rounded-full border border-neutral-300"
              :style="{
                background: `linear-gradient(135deg, ${preset.dark} 50%, ${preset.light} 50%)`,
              }"
            />
            <span>{{ preset.label }}</span>
          </button>
        </div>

        <div
          class="flex flex-wrap items-center gap-4 text-xs text-neutral-600 dark:text-neutral-300"
        >
          <label class="flex items-center gap-1.5">
            <span>暗部主色</span>
            <NColorPicker
              :value="options.duotoneDark"
              :show-alpha="false"
              size="small"
              style="width: 72px"
              @update:value="(v: string) => update('duotoneDark', v)"
            />
          </label>
          <label class="flex items-center gap-1.5">
            <span>亮部底色</span>
            <NColorPicker
              :value="options.duotoneLight"
              :show-alpha="false"
              size="small"
              style="width: 72px"
              @update:value="(v: string) => update('duotoneLight', v)"
            />
          </label>
        </div>

        <div class="slider-field">
          <div class="slider-header">
            <span>明暗对比度</span>
            <span class="font-mono">{{ options.duotoneContrast }}</span>
          </div>
          <NSlider
            :value="options.duotoneContrast"
            :min="-30"
            :max="60"
            :step="2"
            @update:value="(v: number) => update('duotoneContrast', v)"
          />
        </div>
      </div>

      <!-- 复古像素参数 -->
      <div
        v-else-if="options.style === 'pixel-art'"
        class="mt-3 flex flex-col gap-3"
      >
        <div class="flex items-center justify-between gap-2 text-xs">
          <span class="text-neutral-600 dark:text-neutral-300">像素网格密度</span>
          <NRadioGroup
            :value="options.pixelGrid"
            size="small"
            @update:value="(v: 16 | 24 | 32) => update('pixelGrid', v)"
          >
            <NRadioButton :value="16">16×16</NRadioButton>
            <NRadioButton :value="24">24×24</NRadioButton>
            <NRadioButton :value="32">32×32</NRadioButton>
          </NRadioGroup>
        </div>

        <div class="slider-field">
          <div class="slider-header">
            <span>调色板色阶</span>
            <span class="font-mono">{{ options.pixelPaletteLevels }} 阶</span>
          </div>
          <NSlider
            :value="options.pixelPaletteLevels"
            :min="3"
            :max="8"
            :step="1"
            @update:value="(v: number) => update('pixelPaletteLevels', v)"
          />
        </div>
      </div>

      <!-- 高反差剪影参数 -->
      <div
        v-else-if="options.style === 'monochrome'"
        class="mt-3 flex flex-col gap-3"
      >
        <div class="slider-field">
          <div class="slider-header">
            <span>黑白分割阈值</span>
            <span class="font-mono">{{ options.monoThreshold }}</span>
          </div>
          <NSlider
            :value="options.monoThreshold"
            :min="40"
            :max="220"
            :step="2"
            @update:value="(v: number) => update('monoThreshold', v)"
          />
        </div>

        <div
          class="flex flex-wrap items-center gap-4 text-xs text-neutral-600 dark:text-neutral-300"
        >
          <label class="flex items-center gap-1.5">
            <span>反色</span>
            <NSwitch
              :value="options.monoInvert"
              size="small"
              @update:value="(v: boolean) => update('monoInvert', v)"
            />
          </label>
          <label class="flex items-center gap-1.5">
            <span>亮部透明</span>
            <NSwitch
              :value="options.monoTransparentLight"
              size="small"
              @update:value="(v: boolean) => update('monoTransparentLight', v)"
            />
          </label>
          <label class="flex items-center gap-1.5">
            <span>前景色</span>
            <NColorPicker
              :value="options.monoColor"
              :show-alpha="false"
              size="small"
              style="width: 72px"
              @update:value="(v: string) => update('monoColor', v)"
            />
          </label>
          <label
            v-if="!options.monoTransparentLight"
            class="flex items-center gap-1.5"
          >
            <span>底色</span>
            <NColorPicker
              :value="options.monoBackground"
              :show-alpha="false"
              size="small"
              style="width: 72px"
              @update:value="(v: string) => update('monoBackground', v)"
            />
          </label>
        </div>
      </div>
    </section>

    <!-- 3. 尺寸与压缩导出 -->
    <section class="control-card">
      <div class="mb-2 flex items-center justify-between gap-2">
        <span class="control-title mb-0">尺寸与压缩导出</span>
        <NTag
          size="tiny"
          :bordered="false"
          type="success"
        >
          推荐 128×128 PNG
        </NTag>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2 text-xs">
          <span class="text-neutral-500">分辨率</span>
          <NRadioGroup
            :value="options.outputSize"
            size="small"
            @update:value="(v: FaviconOutputSize) => update('outputSize', v)"
          >
            <NRadioButton :value="64">64px</NRadioButton>
            <NRadioButton :value="128">128px</NRadioButton>
            <NRadioButton :value="256">256px</NRadioButton>
          </NRadioGroup>
        </div>

        <div class="flex items-center gap-2 text-xs">
          <span class="text-neutral-500">格式</span>
          <NRadioGroup
            :value="options.outputFormat"
            size="small"
            @update:value="(v: FaviconOutputFormat) => update('outputFormat', v)"
          >
            <NRadioButton value="image/png">PNG</NRadioButton>
            <NRadioButton value="image/webp">WebP</NRadioButton>
          </NRadioGroup>
        </div>
      </div>

      <div
        v-if="options.outputFormat === 'image/webp'"
        class="slider-field mt-3"
      >
        <div class="slider-header">
          <span>WebP 压缩质量</span>
          <span class="font-mono">{{ Math.round(options.outputQuality * 100) }}%</span>
        </div>
        <NSlider
          :value="options.outputQuality"
          :min="0.6"
          :max="0.95"
          :step="0.01"
          @update:value="(v: number) => update('outputQuality', v)"
        />
      </div>
    </section>
  </div>
</template>

<style scoped>
.control-card {
  border: 1px solid rgba(128, 128, 128, 0.16);
  border-radius: 10px;
  padding: 12px 14px;
}

.control-title {
  margin-bottom: 10px;
  font-size: 13px;
  font-weight: 600;
}

.style-pill {
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  border: 1px solid rgba(128, 128, 128, 0.22);
  padding: 7px 10px;
  background: transparent;
  cursor: pointer;
  transition: all 0.15s ease;
}

.style-pill:hover {
  border-color: rgba(20, 184, 166, 0.55);
}

.style-pill-active {
  border-color: rgb(13, 148, 136);
  background: rgba(20, 184, 166, 0.12);
  color: rgb(15, 118, 110);
}

.preset-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border-radius: 999px;
  border: 1px solid rgba(128, 128, 128, 0.22);
  padding: 3px 9px;
  font-size: 11px;
  background: transparent;
  cursor: pointer;
  transition: border-color 0.15s ease;
}

.preset-chip:hover {
  border-color: rgb(13, 148, 136);
}

.slider-field {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.slider-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: var(--n-text-color-2, #78716c);
}
</style>
