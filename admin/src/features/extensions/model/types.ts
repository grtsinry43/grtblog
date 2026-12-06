import type {
  ExtensionIsolation,
  ExtensionKind,
  ExtensionLockfile,
  ExtensionManifest,
} from '@shared/extensions'

export type ExtensionTrust = 'official' | 'community'
export type ExtensionMode = 'official' | 'community' | 'developer'

export interface ExtensionSettings {
  mode: ExtensionMode
  disclaimerAccepted: boolean
  disclaimerAcceptedAt: string
}

export interface UpdateExtensionModePayload {
  mode: ExtensionMode
  acceptDisclaimer?: boolean
}

export interface UpdateExtensionModeResult extends ExtensionSettings {
  disabledCount: number
}

export interface ExtensionSourceRecord {
  id: number
  name: string
  gitUrl: string
  ref: string
  namespace: string
  trust?: ExtensionTrust
  hasAuthToken: boolean
  lastCommitSha: string
  lastSyncedAt: string | null
  lastError: string
  cachedCount?: number
  updatableCount?: number
  createdAt: string
  updatedAt: string
}

export interface CreateExtensionSourcePayload {
  name: string
  gitUrl: string
  ref: string
  authToken: string
}

export interface UpdateExtensionSourcePayload {
  name?: string
  gitUrl?: string
  ref?: string
  authToken?: string
  clearAuthToken?: boolean
}

export interface ExtensionSyncItem {
  extId: string
  name: string
  path: string
  valid: boolean
  validationErrors?: string[]
  manifest?: ExtensionManifest
  filesDigest?: string
  installed: boolean
  installedId?: number
  installedVersion?: string
  installedCommitSha?: string
  installedDigest?: string
  conflictWithOtherSource?: boolean
  hasUpdate: boolean
  addedFiles?: string[]
  changedFiles?: string[]
  removedFiles?: string[]
}

export interface ExtensionSyncResult {
  source: ExtensionSourceRecord
  commitSha: string
  namespace: string
  extensions: ExtensionSyncItem[]
}

export interface ExtensionCatalogItem extends ExtensionSyncItem {
  sourceId: number
  sourceName: string
  sourceTrust?: ExtensionTrust
  commitSha: string
  namespace: string
  lockfile?: ExtensionLockfile
}

export interface ExtensionCatalogResponse {
  sources: ExtensionSourceRecord[]
  items: ExtensionCatalogItem[]
  updatableCount: number
  checkedSources: number
}

export interface ExtensionRecord {
  id: number
  sourceId: number
  sourceTrust?: ExtensionTrust
  extId: string
  namespace: string
  name: string
  kind: ExtensionKind
  version: string
  isolation: ExtensionIsolation
  commitSha: string
  filesDigest: string
  manifest: ExtensionManifest
  lockfile: ExtensionLockfile
  enabled: boolean
  previousVersion: string
  previousCommitSha: string
  previousFilesDigest: string
  hasPreviousVersion: boolean
  assetBase: string
  installedAt: string
  updatedAt: string
}

export type ExtensionDetailTarget =
  | {
      mode: 'installed'
      extension: ExtensionRecord
      sourceName?: string
      updateItem?: ExtensionCatalogItem | null
    }
  | {
      mode: 'catalog'
      item: ExtensionCatalogItem
    }

export interface InstallExtensionPayload {
  sourceId: number
  name: string
  commitSha: string
}

export interface UpgradeExtensionPayload {
  commitSha: string
}

export interface ToggleExtensionEnabledPayload {
  enabled: boolean
}
