import { request } from '@/services/http'

import type {
  CreateExtensionSourcePayload,
  ExtensionCatalogResponse,
  ExtensionRecord,
  ExtensionSettings,
  ExtensionSourceRecord,
  ExtensionSyncResult,
  InstallExtensionPayload,
  UpdateExtensionModePayload,
  UpdateExtensionModeResult,
  UpdateExtensionSourcePayload,
  UpgradeExtensionPayload,
} from '../model/types'
import type { SiteEffectsConfig } from '@shared/extensions'

const sourcesBasePath = '/admin/extension-sources'
const extensionsBasePath = '/admin/extensions'

export function listExtensionSources() {
  return request<ExtensionSourceRecord[]>(sourcesBasePath)
}

export function createExtensionSource(payload: CreateExtensionSourcePayload) {
  return request<ExtensionSourceRecord>(sourcesBasePath, {
    method: 'POST',
    body: payload,
  })
}

export function updateExtensionSource(id: number, payload: UpdateExtensionSourcePayload) {
  return request<ExtensionSourceRecord>(`${sourcesBasePath}/${id}`, {
    method: 'PUT',
    body: payload,
  })
}

export function deleteExtensionSource(id: number) {
  return request<{ id: number }>(`${sourcesBasePath}/${id}`, {
    method: 'DELETE',
  })
}

export function syncExtensionSource(id: number) {
  return request<ExtensionSyncResult>(`${sourcesBasePath}/${id}/sync`, {
    method: 'POST',
  })
}

export function listExtensions() {
  return request<ExtensionRecord[]>(extensionsBasePath)
}

export function getExtensionSettings() {
  return request<ExtensionSettings>(`${extensionsBasePath}/settings`)
}

export function updateExtensionMode(payload: UpdateExtensionModePayload) {
  return request<UpdateExtensionModeResult>(`${extensionsBasePath}/settings`, {
    method: 'PUT',
    body: payload,
  })
}

export function getExtensionCatalog() {
  return request<ExtensionCatalogResponse>(`${extensionsBasePath}/catalog`)
}

export function checkExtensionUpdates(force = false) {
  return request<ExtensionCatalogResponse>(`${extensionsBasePath}/check-updates`, {
    method: 'POST',
    query: force ? { force: '1' } : undefined,
  })
}

export function installExtension(payload: InstallExtensionPayload) {
  return request<ExtensionRecord>(`${extensionsBasePath}/install`, {
    method: 'POST',
    body: payload,
  })
}

export function upgradeExtension(id: number, payload: UpgradeExtensionPayload) {
  return request<ExtensionRecord>(`${extensionsBasePath}/${id}/upgrade`, {
    method: 'POST',
    body: payload,
  })
}

export function rollbackExtension(id: number) {
  return request<ExtensionRecord>(`${extensionsBasePath}/${id}/rollback`, {
    method: 'POST',
  })
}

export function toggleExtensionEnabled(id: number, enabled: boolean) {
  return request<ExtensionRecord>(`${extensionsBasePath}/${id}/enabled`, {
    method: 'PUT',
    body: { enabled },
  })
}

export function uninstallExtension(id: number) {
  return request<{ id: number }>(`${extensionsBasePath}/${id}`, {
    method: 'DELETE',
  })
}

export function getSiteEffectsConfig() {
  return request<SiteEffectsConfig>(`${extensionsBasePath}/site-effects`)
}

export function updateSiteEffectsConfig(payload: SiteEffectsConfig) {
  return request<SiteEffectsConfig>(`${extensionsBasePath}/site-effects`, {
    method: 'PUT',
    body: payload,
  })
}
