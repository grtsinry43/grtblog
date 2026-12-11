import { request } from './http'

import type { ContentExtInfo } from '@/types/ext-info'
import type { FederationArticleInteractionsResp } from '@/types/federation'
import type { ContentPresentation } from '@shared/extensions'

export interface ArticleListItem {
  id: number
  title: string
  shortUrl: string
  authorName?: string
  summary: string
  avatar?: string
  cover?: string
  views: number
  categoryName?: string
  categoryShortUrl?: string
  tags: string[]
  likes: number
  comments: number
  isTop: boolean
  isHot: boolean
  isOriginal: boolean
  isPublished: boolean
  allowComment: boolean
  createdAt: string
  updatedAt: string
}

export interface ArticleListResponse {
  items: ArticleListItem[]
  total: number
  page: number
  size: number
}

export interface ArticleTag {
  id: number
  name: string
}

export interface ArticleDetail {
  id: number
  title: string
  summary: string
  aiSummary?: string | null
  leadIn?: string | null
  content: string
  contentHash: string
  authorId: number
  cover?: string | null
  activityPubObjectId?: string | null
  activityPubLastPublishedAt?: string | null
  categoryId?: number | null
  shortUrl: string
  isPublished: boolean
  isTop: boolean
  isHot: boolean
  isOriginal: boolean
  allowComment: boolean
  extInfo?: ContentExtInfo | null
  presentation?: ContentPresentation | null
  tags?: ArticleTag[]
  createdAt: string
  updatedAt: string
}

export interface ListArticlesParams {
  page?: number
  pageSize?: number
  categoryId?: number
  tagId?: number
  authorId?: number
  published?: boolean
  search?: string
}

export interface CreateArticlePayload {
  title: string
  summary: string
  aiSummary?: string | null
  leadIn?: string | null
  content: string
  cover?: string | null
  categoryId?: number | null
  tagIds?: number[]
  shortUrl?: string | null
  isPublished: boolean
  isTop: boolean
  isOriginal: boolean
  allowComment: boolean
  extInfo?: ContentExtInfo | null
  presentation?: ContentPresentation | null
  createdAt?: string | null
}

export interface UpdateArticlePayload {
  title: string
  summary: string
  aiSummary?: string | null
  leadIn?: string | null
  content: string
  cover?: string | null
  categoryId?: number | null
  tagIds?: number[]
  shortUrl: string
  isPublished: boolean
  isTop: boolean
  isOriginal: boolean
  allowComment: boolean
  extInfo?: ContentExtInfo | null
  presentation?: ContentPresentation | null
}

export interface ResetArticleFederationSignalsPayload {
  mentions?: string[]
  citations?: string[]
  retrigger?: boolean
}

export interface ResetArticleFederationSignalsResp {
  articleId: number
  retriggered: boolean
  extInfo?: ContentExtInfo | null
}

function stripEmpty<T extends object>(value: T): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(value).filter(
      ([, entry]) => entry !== undefined && entry !== null && entry !== '',
    ),
  )
}

export function listArticles(params: ListArticlesParams) {
  return request<ArticleListResponse>('/admin/articles', {
    method: 'GET',
    query: stripEmpty(params),
  })
}

export function getArticle(id: number) {
  return request<ArticleDetail>(`/admin/articles/${id}`, {
    method: 'GET',
  })
}

export function createArticle(payload: CreateArticlePayload) {
  return request<ArticleDetail>('/articles', {
    method: 'POST',
    body: payload,
  })
}

export function updateArticle(id: number, payload: UpdateArticlePayload) {
  return request<ArticleDetail>(`/articles/${id}`, {
    method: 'PUT',
    body: payload,
  })
}

export function getArticleFederationInteractions(id: number | string) {
  return request<FederationArticleInteractionsResp>(`/articles/${id}/federation/interactions`, {
    method: 'GET',
  })
}

export function resetArticleFederationSignals(
  id: number | string,
  payload?: ResetArticleFederationSignalsPayload,
) {
  return request<ResetArticleFederationSignalsResp>(
    `/admin/articles/${id}/federation/signals/reset`,
    {
      method: 'POST',
      body: payload,
    },
  )
}

export function deleteArticle(id: number) {
  return request<void>(`/articles/${id}`, {
    method: 'DELETE',
  })
}

export function batchSetArticlePublished(payload: { ids: number[]; isPublished: boolean }) {
  return request<void>('/admin/articles/published', {
    method: 'PUT',
    body: payload,
  })
}

export function batchSetArticleTop(payload: { ids: number[]; isTop: boolean }) {
  return request<void>('/admin/articles/top', {
    method: 'PUT',
    body: payload,
  })
}

export function batchDeleteArticles(payload: { ids: number[] }) {
  return request<void>('/admin/articles/batch-delete', {
    method: 'POST',
    body: payload,
  })
}
