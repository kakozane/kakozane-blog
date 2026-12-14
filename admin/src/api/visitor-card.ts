import type {
  VisitorCardList,
  VisitorCardProofInput,
  VisitorCardProofResult,
  VisitorCardRecord,
  VisitorCardTemplate,
  VisitorCardTemplateInput,
} from '../types/visitor-card'

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    credentials: 'same-origin',
    ...options,
    headers: options?.body ? { 'Content-Type': 'application/json', ...options.headers } : options?.headers,
  })
  const data = (await response.json()) as T & { error?: string }
  if (!response.ok) throw new Error(data.error ?? '请求失败')
  return data
}

export function getVisitorCardTemplate(): Promise<{ template: VisitorCardTemplate; rendererReady: boolean }> {
  return request('/api/v1/admin/visitor-card/template')
}

export function saveVisitorCardTemplate(
  input: VisitorCardTemplateInput,
): Promise<{ template: VisitorCardTemplate; rendererReady: boolean }> {
  return request('/api/v1/admin/visitor-card/template', {
    method: 'PUT',
    body: JSON.stringify(input),
  })
}

export function previewVisitorCardHtml(input: VisitorCardProofInput): Promise<{ html: string }> {
  return request('/api/v1/admin/visitor-card/preview-html', {
    method: 'POST',
    body: JSON.stringify(input),
  })
}

export function proofVisitorCard(input: VisitorCardProofInput): Promise<VisitorCardProofResult> {
  return request('/api/v1/admin/visitor-card/proof', {
    method: 'POST',
    body: JSON.stringify(input),
  })
}

export function listVisitorCards(page = 1, pageSize = 20, q = ''): Promise<VisitorCardList> {
  const params = new URLSearchParams({ page: String(page), pageSize: String(pageSize) })
  if (q.trim()) params.set('q', q.trim())
  return request(`/api/v1/admin/visitor-cards?${params.toString()}`)
}

export function generateVisitorCards(payload: { userId?: number; all?: boolean }): Promise<{
  queuedCount: number
  item?: VisitorCardRecord
}> {
  return request('/api/v1/admin/visitor-cards/generate', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function visitorCardFileUrl(
  userId: number,
  format: 'png' | 'pdf',
  download = false,
  cacheBust?: string | number,
): string {
  const params = new URLSearchParams({ format })
  if (download) params.set('download', '1')
  if (cacheBust !== undefined) params.set('v', String(cacheBust))
  return `/api/v1/admin/visitor-cards/${userId}/file?${params.toString()}`
}
