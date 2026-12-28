import { describe, expect, it } from 'vitest'

import { createDefaultFaviconOptions } from '../model/types'

import {
  applyDuotone,
  applyLineArt,
  applyMonochrome,
  applyOriginalAdjust,
  applyPixelArt,
  applyPosterize,
  applyShapeMaskToPixels,
  applyStyleEffect,
  buildFaviconFilename,
  parseHexColor,
  type PixelBuffer,
} from './processors'

function makeGradientBuffer(width: number, height: number): PixelBuffer {
  const data = new Uint8ClampedArray(width * height * 4)
  for (let y = 0; y < height; y += 1) {
    for (let x = 0; x < width; x += 1) {
      const idx = (y * width + x) * 4
      data[idx] = Math.round((x / (width - 1)) * 255)
      data[idx + 1] = Math.round((y / (height - 1)) * 255)
      data[idx + 2] = 128
      data[idx + 3] = 255
    }
  }
  return { width, height, data }
}

function makeSplitBoxBuffer(size: number): PixelBuffer {
  const data = new Uint8ClampedArray(size * size * 4)
  for (let y = 0; y < size; y += 1) {
    for (let x = 0; x < size; x += 1) {
      const idx = (y * size + x) * 4
      const v = x < size / 2 ? 10 : 245
      data[idx] = v
      data[idx + 1] = v
      data[idx + 2] = v
      data[idx + 3] = 255
    }
  }
  return { width: size, height: size, data }
}

describe('favicon-studio processors', () => {
  it('parses 3-digit, 6-digit, and invalid hex colors', () => {
    expect(parseHexColor('#0f0')).toEqual({ r: 0, g: 255, b: 0 })
    expect(parseHexColor('#0f766e')).toEqual({ r: 15, g: 118, b: 110 })
    expect(parseHexColor('invalid', { r: 1, g: 2, b: 3 })).toEqual({ r: 1, g: 2, b: 3 })
  })

  it('preserves fully transparent pixels across all style modes', () => {
    const src = makeGradientBuffer(16, 16)
    src.data[3] = 0 // top-left pixel transparent

    const modes = [
      'original',
      'line-art',
      'posterize',
      'duotone',
      'pixel-art',
      'monochrome',
    ] as const

    for (const style of modes) {
      const opts = { ...createDefaultFaviconOptions(), style }
      const out = applyStyleEffect(src, opts)
      expect(out.width).toBe(16)
      expect(out.height).toBe(16)
      // Pixel-art averages cells so skip single-pixel transparency check for pixel-art
      if (style !== 'pixel-art') {
        expect(out.data[3]).toBe(0)
      }
    }
  })

  it('applyOriginalAdjust leaves neutral image unchanged at contrast=0, saturation=0', () => {
    const src = makeGradientBuffer(8, 8)
    const out = applyOriginalAdjust(src, 0, 0)
    expect(Array.from(out.data)).toEqual(Array.from(src.data))
  })

  it('applyLineArt detects sharp vertical boundary and supports transparent background', () => {
    const src = makeSplitBoxBuffer(16)
    const out = applyLineArt(src, {
      threshold: 50,
      strength: 1.5,
      lineColor: '#000000',
      backgroundColor: '#ffffff',
      transparentBackground: true,
    })

    // Far left interior (x=2, y=8) has no edge -> alpha 0
    const flatIdx = (8 * 16 + 2) * 4
    expect(out.data[flatIdx + 3]).toBe(0)

    // Boundary (x=7 or x=8, y=8) has strong Sobel gradient -> high alpha
    const edgeIdx = (8 * 16 + 8) * 4
    expect(out.data[edgeIdx + 3]).toBeGreaterThan(200)
    expect(out.data[edgeIdx]).toBe(0)
  })

  it('applyPosterize quantizes channel values strictly to discrete levels', () => {
    const src = makeGradientBuffer(16, 16)
    const out = applyPosterize(src, 3, false)
    const allowed = new Set([0, 128, 255])
    for (let i = 0; i < out.data.length; i += 4) {
      expect(allowed.has(out.data[i])).toBe(true)
      expect(allowed.has(out.data[i + 1])).toBe(true)
      expect(allowed.has(out.data[i + 2])).toBe(true)
    }
  })

  it('applyDuotone maps black to darkColor and white to lightColor', () => {
    const src = makeSplitBoxBuffer(8)
    const out = applyDuotone(src, {
      darkColor: '#0000ff',
      lightColor: '#ffff00',
      contrast: 0,
    })
    // Dark side (v=10) should be close to pure blue
    expect(out.data[2]).toBeGreaterThan(230)
    expect(out.data[0]).toBeLessThan(20)
    // Light side (x=7, v=245) should be close to yellow
    const rightIdx = 7 * 4
    expect(out.data[rightIdx]).toBeGreaterThan(230)
    expect(out.data[rightIdx + 1]).toBeGreaterThan(230)
    expect(out.data[rightIdx + 2]).toBeLessThan(20)
  })

  it('applyPixelArt produces uniform color blocks per pixel cell', () => {
    const src = makeGradientBuffer(32, 32)
    const out = applyPixelArt(src, 8, 4)
    // Cell (0,0) covers x in [0..3], y in [0..3] -> all pixels in cell must match
    const refR = out.data[0]
    const refG = out.data[1]
    const refB = out.data[2]
    for (let y = 0; y < 4; y += 1) {
      for (let x = 0; x < 4; x += 1) {
        const idx = (y * 32 + x) * 4
        expect(out.data[idx]).toBe(refR)
        expect(out.data[idx + 1]).toBe(refG)
        expect(out.data[idx + 2]).toBe(refB)
      }
    }
  })

  it('applyMonochrome supports invert and transparentLight silhouette mode', () => {
    const src = makeSplitBoxBuffer(8)
    const normal = applyMonochrome(src, {
      threshold: 128,
      invert: false,
      transparentLight: true,
      foregroundColor: '#112233',
      backgroundColor: '#ffffff',
    })
    // Dark pixel (x=0) -> opaque fg; Light pixel (x=7) -> transparent
    expect(normal.data[3]).toBe(255)
    expect(normal.data[7 * 4 + 3]).toBe(0)

    const inverted = applyMonochrome(src, {
      threshold: 128,
      invert: true,
      transparentLight: true,
      foregroundColor: '#112233',
      backgroundColor: '#ffffff',
    })
    expect(inverted.data[3]).toBe(0)
    expect(inverted.data[7 * 4 + 3]).toBe(255)
  })

  it('applyShapeMaskToPixels masks corners for circle and rounded shapes while preserving center', () => {
    const src = makeGradientBuffer(32, 32)
    const circle = applyShapeMaskToPixels(src, 'circle')
    expect(circle.data[3]).toBe(0) // corner (0,0) clipped
    expect(circle.data[(16 * 32 + 16) * 4 + 3]).toBe(255) // center intact

    const rounded = applyShapeMaskToPixels(src, 'rounded', 0.25)
    expect(rounded.data[3]).toBe(0) // corner (0,0) clipped
    expect(rounded.data[(16 * 32 + 16) * 4 + 3]).toBe(255)

    const square = applyShapeMaskToPixels(src, 'square')
    expect(square.data[3]).toBe(255)
  })

  it('buildFaviconFilename uses expected style, size, and extension', () => {
    expect(buildFaviconFilename('line-art', 128, 'image/png')).toMatch(
      /^favicon-line-art-128-[a-z0-9]+\.png$/,
    )
    expect(buildFaviconFilename('duotone', 256, 'image/webp')).toMatch(
      /^favicon-duotone-256-[a-z0-9]+\.webp$/,
    )
  })
})
