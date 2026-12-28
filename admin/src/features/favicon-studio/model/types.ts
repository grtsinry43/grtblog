export type FaviconShape = 'circle' | 'rounded' | 'square'

export type FaviconStyleMode =
  'original' | 'line-art' | 'posterize' | 'duotone' | 'pixel-art' | 'monochrome'

export type FaviconOutputFormat = 'image/png' | 'image/webp'

export type FaviconOutputSize = 64 | 128 | 256

export interface RgbColor {
  r: number
  g: number
  b: number
}

export interface DuotonePreset {
  id: string
  label: string
  dark: string
  light: string
}

export interface LineArtPreset {
  id: string
  label: string
  stroke: string
  background: string
  transparentBackground: boolean
}

export interface FaviconStudioOptions {
  shape: FaviconShape
  /** Corner radius ratio (0.1 - 0.45) when shape === 'rounded' */
  roundedRatio: number
  /** Whether to fill background behind transparent areas */
  fillBackground: boolean
  backgroundColor: string
  /** Inner padding ratio (0 - 0.25) so icon breathes nicely inside mask */
  paddingRatio: number

  style: FaviconStyleMode

  // Original fine-tuning
  contrast: number // -40 .. 60
  saturation: number // -100 .. 100

  // Line art / sketch
  lineThreshold: number // 20 .. 160
  lineStrength: number // 1 .. 3
  lineColor: string
  lineBackground: string
  lineTransparentBg: boolean

  // Posterize
  posterizeLevels: number // 2 .. 8
  posterizeSmooth: boolean

  // Duotone / stamp
  duotoneDark: string
  duotoneLight: string
  duotoneContrast: number // -30 .. 60

  // Pixel art
  pixelGrid: 16 | 24 | 32
  pixelPaletteLevels: number // 3 .. 8

  // Monochrome / silhouette
  monoThreshold: number // 40 .. 220
  monoInvert: boolean
  monoTransparentLight: boolean
  monoColor: string
  monoBackground: string

  // Export
  outputSize: FaviconOutputSize
  outputFormat: FaviconOutputFormat
  outputQuality: number // 0.6 .. 0.95 (for webp)
}

export const DUOTONE_PRESETS: readonly DuotonePreset[] = [
  { id: 'jade-paper', label: '青玉宣纸', dark: '#0f766e', light: '#fbf9f5' },
  { id: 'ink-paper', label: '水墨暖纸', dark: '#1c1917', light: '#fafaf9' },
  { id: 'cinnabar-seal', label: '朱砂印章', dark: '#b91c1c', light: '#fbf9f5' },
  { id: 'night-jade', label: '夜墨青玉', dark: '#1c1917', light: '#2dd4bf' },
  { id: 'amber-ink', label: '琥珀墨韵', dark: '#292524', light: '#fde68a' },
]

export const LINE_ART_PRESETS: readonly LineArtPreset[] = [
  {
    id: 'ink-on-paper',
    label: '墨线宣纸',
    stroke: '#1c1917',
    background: '#fbf9f5',
    transparentBackground: false,
  },
  {
    id: 'ink-transparent',
    label: '墨线透明',
    stroke: '#1c1917',
    background: '#ffffff',
    transparentBackground: true,
  },
  {
    id: 'jade-on-paper',
    label: '青玉线稿',
    stroke: '#0f766e',
    background: '#f0fdfa',
    transparentBackground: false,
  },
  {
    id: 'white-on-ink',
    label: '暗底白线',
    stroke: '#fafaf9',
    background: '#1c1917',
    transparentBackground: false,
  },
]

export const STYLE_MODE_OPTIONS: ReadonlyArray<{
  value: FaviconStyleMode
  label: string
  hint: string
}> = [
  { value: 'original', label: '原图精修', hint: '仅裁剪、遮罩与轻微对比/饱和度优化' },
  { value: 'line-art', label: '简笔画线稿', hint: '边缘提取为利落线条，适合头像与插画' },
  { value: 'posterize', label: '色阶海报', hint: '合并色彩为 2~8 阶色块，小尺寸高辨识' },
  { value: 'duotone', label: '双色印章', hint: '明暗双色映射，呼应站点视觉主题' },
  { value: 'pixel-art', label: '复古像素', hint: '16/24/32px 像素格重构，经典图标感' },
  { value: 'monochrome', label: '高反差剪影', hint: '极简黑白/单色剪影，文件体积最小' },
]

export function createDefaultFaviconOptions(): FaviconStudioOptions {
  return {
    shape: 'circle',
    roundedRatio: 0.24,
    fillBackground: false,
    backgroundColor: '#fbf9f5',
    paddingRatio: 0,
    style: 'original',
    contrast: 8,
    saturation: 6,
    lineThreshold: 68,
    lineStrength: 1.4,
    lineColor: '#1c1917',
    lineBackground: '#fbf9f5',
    lineTransparentBg: false,
    posterizeLevels: 4,
    posterizeSmooth: true,
    duotoneDark: '#0f766e',
    duotoneLight: '#fbf9f5',
    duotoneContrast: 15,
    pixelGrid: 24,
    pixelPaletteLevels: 5,
    monoThreshold: 128,
    monoInvert: false,
    monoTransparentLight: false,
    monoColor: '#1c1917',
    monoBackground: '#fbf9f5',
    outputSize: 128,
    outputFormat: 'image/png',
    outputQuality: 0.88,
  }
}
