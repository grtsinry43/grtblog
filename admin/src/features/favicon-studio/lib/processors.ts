import type {
  FaviconOutputFormat,
  FaviconShape,
  FaviconStudioOptions,
  RgbColor,
} from '../model/types'

export interface PixelBuffer {
  width: number
  height: number
  data: Uint8ClampedArray
}

export function clampByte(value: number): number {
  if (value <= 0) return 0
  if (value >= 255) return 255
  return Math.round(value)
}

export function parseHexColor(hex: string, fallback: RgbColor = { r: 28, g: 25, b: 23 }): RgbColor {
  const cleaned = hex.trim().replace(/^#/, '')
  if (/^[0-9a-fA-F]{3}$/.test(cleaned)) {
    return {
      r: Number.parseInt(cleaned[0] + cleaned[0], 16),
      g: Number.parseInt(cleaned[1] + cleaned[1], 16),
      b: Number.parseInt(cleaned[2] + cleaned[2], 16),
    }
  }
  if (/^[0-9a-fA-F]{6}$/.test(cleaned)) {
    return {
      r: Number.parseInt(cleaned.slice(0, 2), 16),
      g: Number.parseInt(cleaned.slice(2, 4), 16),
      b: Number.parseInt(cleaned.slice(4, 6), 16),
    }
  }
  return fallback
}

function luma(r: number, g: number, b: number): number {
  return 0.299 * r + 0.587 * g + 0.114 * b
}

function boxBlur3x3(buffer: PixelBuffer): PixelBuffer {
  const { width, height, data } = buffer
  const out = new Uint8ClampedArray(data.length)

  for (let y = 0; y < height; y += 1) {
    for (let x = 0; x < width; x += 1) {
      let r = 0
      let g = 0
      let b = 0
      let a = 0
      let count = 0

      for (let dy = -1; dy <= 1; dy += 1) {
        const ny = y + dy
        if (ny < 0 || ny >= height) continue
        for (let dx = -1; dx <= 1; dx += 1) {
          const nx = x + dx
          if (nx < 0 || nx >= width) continue
          const idx = (ny * width + nx) * 4
          r += data[idx]
          g += data[idx + 1]
          b += data[idx + 2]
          a += data[idx + 3]
          count += 1
        }
      }

      const outIdx = (y * width + x) * 4
      out[outIdx] = Math.round(r / count)
      out[outIdx + 1] = Math.round(g / count)
      out[outIdx + 2] = Math.round(b / count)
      out[outIdx + 3] = Math.round(a / count)
    }
  }

  return { width, height, data: out }
}

/**
 * Original fine-tuning: contrast & saturation adjustments while preserving alpha.
 */
export function applyOriginalAdjust(
  source: PixelBuffer,
  contrast: number,
  saturation: number,
): PixelBuffer {
  const out = new Uint8ClampedArray(source.data.length)
  const cFactor = (259 * (contrast + 255)) / (255 * (259 - contrast))
  const sFactor = 1 + saturation / 100

  for (let i = 0; i < source.data.length; i += 4) {
    const a = source.data[i + 3]
    if (a === 0) {
      out[i + 3] = 0
      continue
    }
    let r = cFactor * (source.data[i] - 128) + 128
    let g = cFactor * (source.data[i + 1] - 128) + 128
    let b = cFactor * (source.data[i + 2] - 128) + 128

    const gray = luma(r, g, b)
    r = gray + (r - gray) * sFactor
    g = gray + (g - gray) * sFactor
    b = gray + (b - gray) * sFactor

    out[i] = clampByte(r)
    out[i + 1] = clampByte(g)
    out[i + 2] = clampByte(b)
    out[i + 3] = a
  }

  return { width: source.width, height: source.height, data: out }
}

/**
 * Line Art / Sketch: 3x3 smoothing + Sobel gradient magnitude with soft anti-aliased edge ramp.
 */
export function applyLineArt(
  source: PixelBuffer,
  opts: {
    threshold: number
    strength: number
    lineColor: string
    backgroundColor: string
    transparentBackground: boolean
  },
): PixelBuffer {
  const smoothed = boxBlur3x3(source)
  const { width, height, data } = smoothed
  const gray = new Float32Array(width * height)

  for (let i = 0, p = 0; i < data.length; i += 4, p += 1) {
    // Composite transparent pixels against white for stable edge detection
    const alpha = data[i + 3] / 255
    const lum = luma(data[i], data[i + 1], data[i + 2])
    gray[p] = lum * alpha + 255 * (1 - alpha)
  }

  const stroke = parseHexColor(opts.lineColor, { r: 28, g: 25, b: 23 })
  const bg = parseHexColor(opts.backgroundColor, { r: 251, g: 249, b: 245 })
  const out = new Uint8ClampedArray(data.length)
  const threshold = Math.max(10, Math.min(200, opts.threshold))
  const ramp = Math.max(12, threshold * 0.45)
  const strength = Math.max(0.5, Math.min(4, opts.strength))

  for (let y = 0; y < height; y += 1) {
    for (let x = 0; x < width; x += 1) {
      const idx = (y * width + x) * 4
      const srcAlpha = source.data[idx + 3]
      if (srcAlpha === 0) {
        out[idx + 3] = 0
        continue
      }

      let gx = 0
      let gy = 0
      if (x > 0 && x < width - 1 && y > 0 && y < height - 1) {
        const tl = gray[(y - 1) * width + (x - 1)]
        const tc = gray[(y - 1) * width + x]
        const tr = gray[(y - 1) * width + (x + 1)]
        const ml = gray[y * width + (x - 1)]
        const mr = gray[y * width + (x + 1)]
        const bl = gray[(y + 1) * width + (x - 1)]
        const bc = gray[(y + 1) * width + x]
        const br = gray[(y + 1) * width + (x + 1)]

        gx = -tl + tr - 2 * ml + 2 * mr - bl + br
        gy = -tl - 2 * tc - tr + bl + 2 * bc + br
      }

      const mag = Math.hypot(gx, gy) * strength
      const edge = Math.max(0, Math.min(1, (mag - (threshold - ramp * 0.5)) / ramp))

      if (opts.transparentBackground) {
        out[idx] = stroke.r
        out[idx + 1] = stroke.g
        out[idx + 2] = stroke.b
        out[idx + 3] = clampByte(edge * srcAlpha)
      } else {
        out[idx] = clampByte(bg.r + (stroke.r - bg.r) * edge)
        out[idx + 1] = clampByte(bg.g + (stroke.g - bg.g) * edge)
        out[idx + 2] = clampByte(bg.b + (stroke.b - bg.b) * edge)
        out[idx + 3] = srcAlpha
      }
    }
  }

  return { width, height, data: out }
}

/**
 * Posterize: optional pre-smoothing + uniform quantization into N levels per channel.
 */
export function applyPosterize(source: PixelBuffer, levels: number, smooth: boolean): PixelBuffer {
  const input = smooth ? boxBlur3x3(source) : source
  const out = new Uint8ClampedArray(input.data.length)
  const clampedLevels = Math.max(2, Math.min(12, Math.round(levels)))
  const step = 255 / (clampedLevels - 1)

  for (let i = 0; i < input.data.length; i += 4) {
    const a = source.data[i + 3]
    if (a === 0) {
      out[i + 3] = 0
      continue
    }
    out[i] = clampByte(Math.round(input.data[i] / step) * step)
    out[i + 1] = clampByte(Math.round(input.data[i + 1] / step) * step)
    out[i + 2] = clampByte(Math.round(input.data[i + 2] / step) * step)
    out[i + 3] = a
  }

  return { width: input.width, height: input.height, data: out }
}

/**
 * Duotone / Stamp: maps luminance (with contrast curve) between dark and light colors.
 */
export function applyDuotone(
  source: PixelBuffer,
  opts: {
    darkColor: string
    lightColor: string
    contrast: number
  },
): PixelBuffer {
  const dark = parseHexColor(opts.darkColor, { r: 15, g: 118, b: 110 })
  const light = parseHexColor(opts.lightColor, { r: 251, g: 249, b: 245 })
  const cFactor = (259 * (opts.contrast + 255)) / (255 * (259 - opts.contrast))
  const out = new Uint8ClampedArray(source.data.length)

  for (let i = 0; i < source.data.length; i += 4) {
    const a = source.data[i + 3]
    if (a === 0) {
      out[i + 3] = 0
      continue
    }
    const rawLum = luma(source.data[i], source.data[i + 1], source.data[i + 2])
    const adjLum = clampByte(cFactor * (rawLum - 128) + 128) / 255
    out[i] = clampByte(dark.r + (light.r - dark.r) * adjLum)
    out[i + 1] = clampByte(dark.g + (light.g - dark.g) * adjLum)
    out[i + 2] = clampByte(dark.b + (light.b - dark.b) * adjLum)
    out[i + 3] = a
  }

  return { width: source.width, height: source.height, data: out }
}

/**
 * Pixel Art: block-average downsampling onto gridSize x gridSize + palette quantization + nearest upscale.
 */
export function applyPixelArt(
  source: PixelBuffer,
  gridSize: number,
  paletteLevels: number,
): PixelBuffer {
  const { width, height, data } = source
  const grid = Math.max(8, Math.min(64, Math.round(gridSize)))
  const levels = Math.max(2, Math.min(12, Math.round(paletteLevels)))
  const step = 255 / (levels - 1)

  const cellColors = new Uint8ClampedArray(grid * grid * 4)

  for (let gy = 0; gy < grid; gy += 1) {
    const y0 = Math.floor((gy * height) / grid)
    const y1 = Math.max(y0 + 1, Math.floor(((gy + 1) * height) / grid))

    for (let gx = 0; gx < grid; gx += 1) {
      const x0 = Math.floor((gx * width) / grid)
      const x1 = Math.max(x0 + 1, Math.floor(((gx + 1) * width) / grid))

      let r = 0
      let g = 0
      let b = 0
      let a = 0
      let count = 0

      for (let y = y0; y < y1; y += 1) {
        for (let x = x0; x < x1; x += 1) {
          const idx = (y * width + x) * 4
          r += data[idx]
          g += data[idx + 1]
          b += data[idx + 2]
          a += data[idx + 3]
          count += 1
        }
      }

      const cellIdx = (gy * grid + gx) * 4
      const avgA = Math.round(a / count)
      if (avgA < 128) {
        cellColors[cellIdx + 3] = 0
      } else {
        cellColors[cellIdx] = clampByte(Math.round(r / count / step) * step)
        cellColors[cellIdx + 1] = clampByte(Math.round(g / count / step) * step)
        cellColors[cellIdx + 2] = clampByte(Math.round(b / count / step) * step)
        cellColors[cellIdx + 3] = 255
      }
    }
  }

  const out = new Uint8ClampedArray(data.length)
  for (let y = 0; y < height; y += 1) {
    const gy = Math.min(grid - 1, Math.floor((y * grid) / height))
    for (let x = 0; x < width; x += 1) {
      const gx = Math.min(grid - 1, Math.floor((x * grid) / width))
      const cellIdx = (gy * grid + gx) * 4
      const outIdx = (y * width + x) * 4
      out[outIdx] = cellColors[cellIdx]
      out[outIdx + 1] = cellColors[cellIdx + 1]
      out[outIdx + 2] = cellColors[cellIdx + 2]
      out[outIdx + 3] = cellColors[cellIdx + 3]
    }
  }

  return { width, height, data: out }
}

/**
 * High-contrast Monochrome / Silhouette with soft anti-aliased threshold edge.
 */
export function applyMonochrome(
  source: PixelBuffer,
  opts: {
    threshold: number
    invert: boolean
    transparentLight: boolean
    foregroundColor: string
    backgroundColor: string
  },
): PixelBuffer {
  const fg = parseHexColor(opts.foregroundColor, { r: 28, g: 25, b: 23 })
  const bg = parseHexColor(opts.backgroundColor, { r: 251, g: 249, b: 245 })
  const threshold = Math.max(10, Math.min(245, opts.threshold))
  const feather = 16
  const out = new Uint8ClampedArray(source.data.length)

  for (let i = 0; i < source.data.length; i += 4) {
    const a = source.data[i + 3]
    if (a === 0) {
      out[i + 3] = 0
      continue
    }
    const lum = luma(source.data[i], source.data[i + 1], source.data[i + 2])
    // 1 = dark (foreground), 0 = light (background)
    let ink = 1 - Math.max(0, Math.min(1, (lum - (threshold - feather / 2)) / feather))
    if (opts.invert) {
      ink = 1 - ink
    }

    if (opts.transparentLight) {
      out[i] = fg.r
      out[i + 1] = fg.g
      out[i + 2] = fg.b
      out[i + 3] = clampByte(ink * a)
    } else {
      out[i] = clampByte(bg.r + (fg.r - bg.r) * ink)
      out[i + 1] = clampByte(bg.g + (fg.g - bg.g) * ink)
      out[i + 2] = clampByte(bg.b + (fg.b - bg.b) * ink)
      out[i + 3] = a
    }
  }

  return { width: source.width, height: source.height, data: out }
}

/**
 * Pure pixel-level dispatch for all 6 stylization modes.
 */
export function applyStyleEffect(source: PixelBuffer, options: FaviconStudioOptions): PixelBuffer {
  switch (options.style) {
    case 'line-art':
      return applyLineArt(source, {
        threshold: options.lineThreshold,
        strength: options.lineStrength,
        lineColor: options.lineColor,
        backgroundColor: options.lineBackground,
        transparentBackground: options.lineTransparentBg,
      })
    case 'posterize':
      return applyPosterize(source, options.posterizeLevels, options.posterizeSmooth)
    case 'duotone':
      return applyDuotone(source, {
        darkColor: options.duotoneDark,
        lightColor: options.duotoneLight,
        contrast: options.duotoneContrast,
      })
    case 'pixel-art':
      return applyPixelArt(source, options.pixelGrid, options.pixelPaletteLevels)
    case 'monochrome':
      return applyMonochrome(source, {
        threshold: options.monoThreshold,
        invert: options.monoInvert,
        transparentLight: options.monoTransparentLight,
        foregroundColor: options.monoColor,
        backgroundColor: options.monoBackground,
      })
    case 'original':
    default:
      return applyOriginalAdjust(source, options.contrast, options.saturation)
  }
}

/**
 * Pure pixel-level shape mask (circle / rounded rect / square) with 1px anti-aliased edge.
 */
export function applyShapeMaskToPixels(
  source: PixelBuffer,
  shape: FaviconShape,
  roundedRatio = 0.24,
): PixelBuffer {
  if (shape === 'square') {
    return {
      width: source.width,
      height: source.height,
      data: new Uint8ClampedArray(source.data),
    }
  }

  const { width, height, data } = source
  const out = new Uint8ClampedArray(data)
  const cx = width / 2
  const cy = height / 2
  const radius = Math.min(width, height) / 2

  if (shape === 'circle') {
    for (let y = 0; y < height; y += 1) {
      for (let x = 0; x < width; x += 1) {
        const dist = Math.hypot(x + 0.5 - cx, y + 0.5 - cy)
        const coverage = Math.max(0, Math.min(1, radius - dist + 0.5))
        if (coverage < 1) {
          const idx = (y * width + x) * 4
          out[idx + 3] = clampByte(out[idx + 3] * coverage)
        }
      }
    }
    return { width, height, data: out }
  }

  // Rounded rectangle signed distance field
  const cornerR = Math.max(0, Math.min(0.49, roundedRatio)) * Math.min(width, height)
  const halfW = width / 2 - cornerR
  const halfH = height / 2 - cornerR

  for (let y = 0; y < height; y += 1) {
    for (let x = 0; x < width; x += 1) {
      const dx = Math.max(Math.abs(x + 0.5 - cx) - halfW, 0)
      const dy = Math.max(Math.abs(y + 0.5 - cy) - halfH, 0)
      const sdf = Math.hypot(dx, dy) - cornerR
      const coverage = Math.max(0, Math.min(1, 0.5 - sdf))
      if (coverage < 1) {
        const idx = (y * width + x) * 4
        out[idx + 3] = clampByte(out[idx + 3] * coverage)
      }
    }
  }

  return { width, height, data: out }
}

/**
 * Full browser Canvas rendering pipeline: source canvas -> resized working buffer -> style -> background & padding -> shape mask.
 */
export function renderFaviconToCanvas(
  sourceCanvas: HTMLCanvasElement,
  options: FaviconStudioOptions,
): HTMLCanvasElement {
  const size = options.outputSize
  const workCanvas = document.createElement('canvas')
  workCanvas.width = size
  workCanvas.height = size
  const workCtx = workCanvas.getContext('2d', { willReadFrequently: true })
  if (!workCtx) {
    throw new Error('Canvas 2D context is unavailable')
  }

  const padding = Math.round(size * Math.max(0, Math.min(0.25, options.paddingRatio)))
  const innerSize = Math.max(1, size - padding * 2)

  // Draw cropped image onto working buffer
  workCtx.imageSmoothingEnabled = true
  workCtx.imageSmoothingQuality = 'high'
  workCtx.clearRect(0, 0, size, size)
  workCtx.drawImage(sourceCanvas, padding, padding, innerSize, innerSize)

  const rawImageData = workCtx.getImageData(0, 0, size, size)
  const styled = applyStyleEffect({ width: size, height: size, data: rawImageData.data }, options)

  // Composite optional solid backdrop behind styled pixels before shape masking
  const outCanvas = document.createElement('canvas')
  outCanvas.width = size
  outCanvas.height = size
  const outCtx = outCanvas.getContext('2d', { willReadFrequently: true })
  if (!outCtx) {
    throw new Error('Canvas 2D context is unavailable')
  }

  if (options.fillBackground) {
    outCtx.fillStyle = options.backgroundColor
    outCtx.fillRect(0, 0, size, size)
  }

  const styledImageData = new ImageData(
    new Uint8ClampedArray(styled.data),
    styled.width,
    styled.height,
  )
  workCtx.putImageData(styledImageData, 0, 0)
  outCtx.drawImage(workCanvas, 0, 0)

  const composited = outCtx.getImageData(0, 0, size, size)
  const masked = applyShapeMaskToPixels(
    { width: size, height: size, data: composited.data },
    options.shape,
    options.roundedRatio,
  )
  outCtx.putImageData(new ImageData(new Uint8ClampedArray(masked.data), size, size), 0, 0)

  return outCanvas
}

export function buildFaviconFilename(
  style: FaviconStudioOptions['style'],
  size: number,
  format: FaviconOutputFormat,
): string {
  const ext = format === 'image/webp' ? 'webp' : 'png'
  const stamp = Date.now().toString(36)
  return `favicon-${style}-${size}-${stamp}.${ext}`
}

export async function canvasToFaviconBlob(
  canvas: HTMLCanvasElement,
  format: FaviconOutputFormat,
  quality: number,
): Promise<Blob> {
  return new Promise<Blob>((resolve, reject) => {
    canvas.toBlob(
      (blob) => {
        if (!blob) {
          reject(new Error('生成 Favicon 图片失败'))
          return
        }
        resolve(blob)
      },
      format,
      format === 'image/webp' ? quality : undefined,
    )
  })
}

export async function canvasToFaviconFile(
  canvas: HTMLCanvasElement,
  options: FaviconStudioOptions,
): Promise<File> {
  const blob = await canvasToFaviconBlob(canvas, options.outputFormat, options.outputQuality)
  const filename = buildFaviconFilename(options.style, options.outputSize, options.outputFormat)
  return new File([blob], filename, { type: options.outputFormat })
}
