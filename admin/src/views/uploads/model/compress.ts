import type { UploadFileResponse } from '@/services/uploads'

export type CompressTaskStatus = 'pending' | 'running' | 'done' | 'skipped' | 'error' | 'cancelled'

export interface CompressTaskItem {
  id: number
  name: string
  publicUrl: string
  originalSize: number
  compressedSize?: number
  savedBytes?: number
  originalWidth?: number
  originalHeight?: number
  compressedWidth?: number
  compressedHeight?: number
  quality?: number
  lossless?: boolean
  reachedTarget?: boolean
  psnr?: number
  ssim?: number
  pathChanged?: boolean
  replacedReferences?: number
  resultPublicUrl?: string
  status: CompressTaskStatus
  message?: string
}

export interface SyncLogItem {
  id: number
  time: string
  phase: 'index' | 'thumbnail' | 'done' | 'error'
  action: string
  label: string
  detail?: string
}

const UNSUPPORTED_COMPRESS_EXTS = new Set(['.gif', '.svg', '.ico', '.avif', '.heic', '.heif'])

export function canCompressImageFile(file: UploadFileResponse): boolean {
  if (file.compressible !== undefined) {
    return file.compressible && file.diskExists !== false
  }
  if (file.type !== 'picture') {
    return false
  }
  const lower = file.path.toLowerCase()
  const dotIdx = lower.lastIndexOf('.')
  if (dotIdx < 0) {
    return true
  }
  return !UNSUPPORTED_COMPRESS_EXTS.has(lower.slice(dotIdx))
}

export function formatDimensions(width?: number, height?: number): string {
  if (!width || !height) return '-'
  return `${width} × ${height}`
}

export function formatSsimPercent(ssim?: number): string {
  if (ssim === undefined || ssim <= 0) return '-'
  return `${(ssim * 100).toFixed(2)}%`
}

export function describeQualityGrade(
  lossless?: boolean,
  ssim?: number,
  psnr?: number,
): { label: string; type: 'success' | 'info' | 'warning' | 'error' } {
  if (lossless) {
    return { label: '无损保持', type: 'success' }
  }
  if ((ssim !== undefined && ssim >= 0.97) || (psnr !== undefined && psnr >= 38)) {
    return { label: '几乎无损', type: 'success' }
  }
  if ((ssim !== undefined && ssim >= 0.93) || (psnr !== undefined && psnr >= 33)) {
    return { label: '高清晰度', type: 'info' }
  }
  if ((ssim !== undefined && ssim >= 0.86) || (psnr !== undefined && psnr >= 28)) {
    return { label: '轻度有损', type: 'warning' }
  }
  return { label: '明显降质', type: 'error' }
}

export const TARGET_SIZE_PRESETS = [
  { label: '300 KB', value: 300 },
  { label: '500 KB', value: 500 },
  { label: '1 MB', value: 1024 },
  { label: '2 MB', value: 2048 },
] as const

export const MIN_SIZE_FILTER_OPTIONS = [
  { label: '全部大小', value: 0 },
  { label: '> 500 KB', value: 500 * 1024 },
  { label: '> 1 MB', value: 1024 * 1024 },
  { label: '> 2 MB', value: 2 * 1024 * 1024 },
  { label: '> 5 MB', value: 5 * 1024 * 1024 },
] as const

export const OPTIMIZATION_STATUS_OPTIONS = [
  { label: '全部状态', value: 'all' },
  { label: '完整就绪', value: 'ready' },
  { label: '缺少缩略图', value: 'missing_thumbnail' },
  { label: '磁盘缺失', value: 'missing_file' },
] as const

export const SORT_OPTIONS = [
  { label: '最新上传', value: 'created_at:desc' },
  { label: '最早上传', value: 'created_at:asc' },
  { label: '体积从大到小', value: 'size:desc' },
  { label: '体积从小到大', value: 'size:asc' },
] as const
