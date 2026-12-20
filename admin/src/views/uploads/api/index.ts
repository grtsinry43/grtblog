import { API_BASE_URL, ApiError, getAuthToken, request } from '@/services/http'

import type { UploadFileResponse, UploadSyncResponse } from '@/services/uploads'

export interface UploadCompressPayload {
  targetSizeKb: number
  convertToWebp?: boolean
  previewToken?: string
}

export interface UploadCompressBatchJobPayload {
  ids: number[]
  targetSizeKb: number
  convertToWebp?: boolean
}

export interface UploadCompressResponse {
  file: UploadFileResponse
  originalSize: number
  compressedSize: number
  savedBytes: number
  originalWidth?: number
  originalHeight?: number
  compressedWidth?: number
  compressedHeight?: number
  quality?: number
  lossless: boolean
  reachedTarget: boolean
  psnr?: number
  ssim?: number
  skipped: boolean
  skipReason?: string
  pathChanged: boolean
  oldPublicUrl: string
  newPublicUrl: string
  replacedReferences: number
}

export interface UploadCompressPreviewResponse {
  previewToken?: string
  previewUrl?: string
  originalUrl: string
  originalSize: number
  compressedSize: number
  savedBytes: number
  originalWidth?: number
  originalHeight?: number
  compressedWidth?: number
  compressedHeight?: number
  quality?: number
  lossless: boolean
  reachedTarget: boolean
  psnr?: number
  ssim?: number
  format?: string
  skipped: boolean
  skipReason?: string
}

export interface UploadBackfillThumbnailsResponse {
  total: number
  generated: number
  skipped: number
  failed: number
}

export interface UploadOrphanScanResponse {
  totalUploads: number
  orphanCount: number
  totalBytes: number
  items: UploadFileResponse[]
}

export interface ExtInfoBackfillSummary {
  totalContents: number
  updatedContents: number
  skippedContents: number
  failedContents: number
  enrichedImages: number
}

export type MediaJobType = 'compress_batch' | 'sync' | 'ext_info_backfill'
export type MediaJobStatus = 'queued' | 'running' | 'completed' | 'failed' | 'cancelled'

export interface MediaJobLogEntry {
  time: string
  action: string
  message: string
}

export interface CompressJobItemResponse {
  id: number
  name: string
  publicUrl: string
  resultPublicUrl?: string
  status: 'pending' | 'running' | 'done' | 'skipped' | 'error' | 'cancelled'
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
  pathChanged?: boolean
  replacedReferences?: number
  message?: string
}

export interface CompressBatchSummary {
  total: number
  done: number
  skipped: number
  failed: number
  cancelled: number
  totalSavedBytes: number
  totalReplacedReferences: number
}

export interface MediaJobSnapshot {
  id: string
  type: MediaJobType
  status: MediaJobStatus
  phase: string
  phaseTitle: string
  current: number
  total: number
  currentItem?: string
  processingIds?: number[]
  targetSizeKb?: number
  convertToWebp?: boolean
  items?: CompressJobItemResponse[]
  logs: MediaJobLogEntry[]
  indexSummary?: UploadSyncResponse | null
  thumbnailSummary?: UploadBackfillThumbnailsResponse | null
  extInfoSummary?: ExtInfoBackfillSummary | null
  compressSummary?: CompressBatchSummary | null
  message?: string
  error?: string
  createdAt: string
  startedAt?: string
  finishedAt?: string
}

export function isActiveMediaJob(status?: MediaJobStatus | null): boolean {
  return status === 'queued' || status === 'running'
}

export function previewCompressUpload(
  id: number,
  payload: UploadCompressPayload,
): Promise<UploadCompressPreviewResponse> {
  return request<UploadCompressPreviewResponse>(`/upload/${id}/compress/preview`, {
    method: 'POST',
    body: payload,
  })
}

export async function fetchCompressPreviewBlobUrl(token: string): Promise<string> {
  const authToken = getAuthToken()
  const resp = await fetch(`${API_BASE_URL}/upload/compress-preview/${encodeURIComponent(token)}`, {
    method: 'GET',
    headers: authToken ? { Authorization: `Bearer ${authToken}` } : undefined,
  })
  if (!resp.ok) {
    throw new ApiError(`预览图加载失败（${resp.status}）`, { status: resp.status })
  }
  const blob = await resp.blob()
  return URL.createObjectURL(blob)
}

export function compressUpload(
  id: number,
  payload: UploadCompressPayload,
): Promise<UploadCompressResponse> {
  return request<UploadCompressResponse>(`/upload/${id}/compress`, {
    method: 'POST',
    body: payload,
  })
}

export function scanOrphanUploads(): Promise<UploadOrphanScanResponse> {
  return request<UploadOrphanScanResponse>('/uploads/orphans/scan', {
    method: 'POST',
  })
}

export function startCompressBatchJob(
  payload: UploadCompressBatchJobPayload,
): Promise<MediaJobSnapshot> {
  return request<MediaJobSnapshot>('/uploads/jobs/compress', {
    method: 'POST',
    body: payload,
  })
}

export function startSyncJob(): Promise<MediaJobSnapshot> {
  return request<MediaJobSnapshot>('/uploads/jobs/sync', {
    method: 'POST',
  })
}

export function startExtInfoBackfillJob(): Promise<MediaJobSnapshot> {
  return request<MediaJobSnapshot>('/uploads/jobs/ext-info-backfill', {
    method: 'POST',
  })
}

export function listUploadJobs(): Promise<MediaJobSnapshot[]> {
  return request<MediaJobSnapshot[]>('/uploads/jobs', {
    method: 'GET',
  })
}

export function getUploadJob(id: string): Promise<MediaJobSnapshot> {
  return request<MediaJobSnapshot>(`/uploads/jobs/${encodeURIComponent(id)}`, {
    method: 'GET',
  })
}

export function cancelUploadJob(id: string): Promise<MediaJobSnapshot> {
  return request<MediaJobSnapshot>(`/uploads/jobs/${encodeURIComponent(id)}/cancel`, {
    method: 'POST',
  })
}
