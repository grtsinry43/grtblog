import { API_BASE_URL, ApiError, getAuthToken, request } from '@/services/http'

import type { UploadFileResponse, UploadSyncResponse } from '@/services/uploads'

export interface UploadCompressPayload {
  targetSizeKb: number
  convertToWebp?: boolean
  previewToken?: string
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

export interface SyncStreamEvent {
  phase: 'index' | 'thumbnail' | 'done' | 'error'
  action?: string
  current: number
  total: number
  fileId?: number
  name?: string
  path?: string
  message?: string
  index?: UploadSyncResponse
  thumbnails?: UploadBackfillThumbnailsResponse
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

export interface ExtInfoBackfillEvent {
  phase: 'scanning' | 'processing' | 'done' | 'error'
  action?: string
  kind?: 'article' | 'moment' | 'page'
  id?: number
  title?: string
  current: number
  total: number
  message?: string
  summary?: ExtInfoBackfillSummary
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

async function readSSEStream<T>(
  path: string,
  onEvent: (event: T) => void,
  signal?: AbortSignal,
): Promise<void> {
  const authToken = getAuthToken()
  const headers: Record<string, string> = {
    Accept: 'text/event-stream',
  }
  if (authToken) {
    headers.Authorization = `Bearer ${authToken}`
  }

  const resp = await fetch(`${API_BASE_URL}${path}`, {
    method: 'POST',
    headers,
    signal,
  })

  if (!resp.ok) {
    let msg = `请求失败（${resp.status}）`
    try {
      const json = (await resp.json()) as { msg?: string }
      if (json?.msg) msg = json.msg
    } catch {
      // ignore non-JSON error body
    }
    throw new ApiError(msg, { status: resp.status })
  }

  const reader = resp.body?.getReader()
  if (!reader) {
    throw new ApiError('浏览器不支持流式响应读取')
  }

  const decoder = new TextDecoder()
  let buffer = ''

  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })

    const lines = buffer.split('\n')
    buffer = lines.pop() ?? ''

    for (const rawLine of lines) {
      const line = rawLine.trim()
      if (!line || !line.startsWith('data:')) continue
      const payload = line.slice(5).trim()
      if (!payload || payload === '[DONE]') continue
      try {
        const parsed = JSON.parse(payload) as T
        onEvent(parsed)
      } catch {
        // ignore malformed chunk
      }
    }
  }
}

export function streamSyncUploads(
  onEvent: (event: SyncStreamEvent) => void,
  signal?: AbortSignal,
): Promise<void> {
  return readSSEStream<SyncStreamEvent>('/uploads/sync/stream', onEvent, signal)
}

export function streamBackfillContentExtInfo(
  onEvent: (event: ExtInfoBackfillEvent) => void,
  signal?: AbortSignal,
): Promise<void> {
  return readSSEStream<ExtInfoBackfillEvent>('/uploads/ext-info/backfill/stream', onEvent, signal)
}
