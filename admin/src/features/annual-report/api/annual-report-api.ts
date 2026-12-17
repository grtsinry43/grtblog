import { API_BASE_URL, getAuthToken, request } from '@/services/http'

import type {
  AnnualAIPreferences,
  AnnualReportResponse,
  AnnualReportYearsResponse,
  StoredAnnualAIReport,
} from '../model/types'

const basePath = '/admin/annual-report'

export function listAnnualReportYears() {
  return request<AnnualReportYearsResponse>(`${basePath}/years`)
}

export function getAnnualReport(year: number) {
  return request<AnnualReportResponse>(`${basePath}/${year}`)
}

export function deleteAnnualAIReport(year: number) {
  return request<null>(`${basePath}/${year}/ai`, { method: 'DELETE' })
}

export interface AnnualReportStreamHandlers {
  onStage?: (stage: string, message: string) => void
  onOpening?: (text: string) => void
  onResult?: (data: StoredAnnualAIReport) => void
  onError?: (err: string) => void
  onIdle?: () => void
}

async function readAnnualSSEStream(
  resp: Response,
  handlers: AnnualReportStreamHandlers,
): Promise<void> {
  if (!resp.ok) {
    throw new Error(`请求失败（${resp.status}）`)
  }

  const reader = resp.body?.getReader()
  if (!reader) {
    throw new Error('无法读取响应流')
  }

  const decoder = new TextDecoder()
  let buffer = ''

  while (true) {
    const { done, value } = await reader.read()
    if (done) break

    buffer += decoder.decode(value, { stream: true })
    const lines = buffer.split('\n')
    buffer = lines.pop() || ''

    for (const line of lines) {
      if (!line.startsWith('data: ')) continue
      const raw = line.slice(6)
      if (raw === '[DONE]') return
      try {
        const parsed = JSON.parse(raw) as {
          type?: string
          stage?: string
          message?: string
          text?: string
          data?: StoredAnnualAIReport
          error?: string
        }
        if (parsed.type === 'stage' && parsed.message) {
          handlers.onStage?.(parsed.stage ?? '', parsed.message)
        } else if (parsed.type === 'opening' && typeof parsed.text === 'string') {
          handlers.onOpening?.(parsed.text)
        } else if (parsed.type === 'result' && parsed.data) {
          handlers.onResult?.(parsed.data)
        } else if (parsed.type === 'error' && parsed.error) {
          handlers.onError?.(parsed.error)
        } else if (parsed.type === 'idle') {
          handlers.onIdle?.()
        }
      } catch {
        // 忽略单行解析异常
      }
    }
  }
}

export async function streamAnnualAIReport(
  year: number,
  prefs: AnnualAIPreferences,
  handlers: AnnualReportStreamHandlers,
  signal?: AbortSignal,
): Promise<void> {
  const token = getAuthToken()
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const resp = await fetch(`${API_BASE_URL}${basePath}/${year}/ai/stream`, {
    method: 'POST',
    headers,
    body: JSON.stringify(prefs),
    signal,
  })
  await readAnnualSSEStream(resp, handlers)
}

export async function attachAnnualAIReportStream(
  year: number,
  handlers: AnnualReportStreamHandlers,
  signal?: AbortSignal,
): Promise<void> {
  const token = getAuthToken()
  const headers: Record<string, string> = {}
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const resp = await fetch(`${API_BASE_URL}${basePath}/${year}/ai/stream`, {
    method: 'GET',
    headers,
    signal,
  })
  await readAnnualSSEStream(resp, handlers)
}
