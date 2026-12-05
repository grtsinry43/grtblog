import {
  serializeComponentAttributes,
  type MarkdownComponentDefinition,
} from '@shared/markdown/components'

import type { ExtensionRecord } from './types'

export interface ExtensionBlockSlashItem {
  extId: string
  label: string
  detail: string
  searchText: string
  insertTemplate: string
}

export type ExtensionBlockStatus = 'enabled' | 'disabled' | 'missing'

export interface ResolvedExtensionBlockContext {
  extId: string
  status: ExtensionBlockStatus
  extension: ExtensionRecord | null
  meta: MarkdownComponentDefinition
  extraAttrKeys: string[]
}

export function getEnabledBlockExtensions(
  extensions: readonly ExtensionRecord[],
): ExtensionRecord[] {
  return extensions.filter((ext) => ext.enabled && ext.kind === 'block')
}

export function buildExtensionInsertTemplate(ext: ExtensionRecord): string {
  const explicitTemplate = ext.manifest?.block?.insertTemplate?.trim()
  if (explicitTemplate) {
    return explicitTemplate
  }

  const definedAttrs = (ext.manifest?.block?.attrs ?? []).filter((attr) => attr.key !== 'use')
  const attrsByKey: Record<string, string> = { use: ext.extId }
  const keyOrder = ['use']

  for (const attr of definedAttrs) {
    attrsByKey[attr.key] = attr.defaultValue ?? ''
    keyOrder.push(attr.key)
  }

  const attrsText = serializeComponentAttributes(attrsByKey, keyOrder)
  const defaultBody = ext.manifest?.block?.body?.defaultValue?.trim() ?? ''
  if (defaultBody) {
    return `::: ext ${attrsText}\n${defaultBody}\n:::`
  }
  return `::: ext ${attrsText}\n\n:::`
}

export function buildExtensionSlashItems(
  extensions: readonly ExtensionRecord[],
): ExtensionBlockSlashItem[] {
  return getEnabledBlockExtensions(extensions).map((ext) => {
    const label = ext.manifest?.block?.label?.trim() || ext.manifest?.displayName || ext.name
    const desc = ext.manifest?.description?.trim() ?? ''
    const detail = desc ? `扩展 · ${desc}` : '扩展组件'
    const searchText = [label, ext.manifest?.displayName ?? '', ext.extId, ext.name, desc]
      .join(' ')
      .toLowerCase()

    return {
      extId: ext.extId,
      label,
      detail,
      searchText,
      insertTemplate: buildExtensionInsertTemplate(ext),
    }
  })
}

export function resolveExtensionBlockContext(
  extId: string,
  extensions: readonly ExtensionRecord[],
  currentAttrs?: Record<string, string>,
): ResolvedExtensionBlockContext {
  const normalizedExtId = extId.trim()
  const extension = normalizedExtId
    ? (extensions.find((ext) => ext.extId === normalizedExtId) ?? null)
    : null

  const status: ExtensionBlockStatus = !extension
    ? 'missing'
    : extension.enabled
      ? 'enabled'
      : 'disabled'

  const attrs = extension
    ? (extension.manifest?.block?.attrs ?? []).filter((attr) => attr.key !== 'use')
    : []
  const definedKeys = new Set(attrs.map((attr) => attr.key))
  const extraAttrKeys = Object.keys(currentAttrs ?? {}).filter(
    (key) => key !== 'use' && !definedKeys.has(key),
  )

  const label =
    extension?.manifest?.block?.label?.trim() ||
    extension?.manifest?.displayName ||
    normalizedExtId ||
    '扩展组件'

  const meta: MarkdownComponentDefinition = {
    name: 'ext',
    label,
    description: extension?.manifest?.description,
    attrs,
    body: extension
      ? extension.manifest?.block?.body
      : {
          label: '内容',
          placeholder: '扩展块正文内容（可选）',
        },
    insertTemplate: extension ? buildExtensionInsertTemplate(extension) : '',
  }

  return {
    extId: normalizedExtId,
    status,
    extension,
    meta,
    extraAttrKeys,
  }
}
