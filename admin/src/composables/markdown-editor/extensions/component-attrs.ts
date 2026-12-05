import {
  type Completion,
  type CompletionContext,
  type CompletionResult,
} from '@codemirror/autocomplete'

import {
  getMarkdownComponent,
  parseComponentAttributes,
  parseComponentInfo,
} from '@/composables/markdown/shared/components'
import {
  getEnabledBlockExtensions,
  resolveExtensionBlockContext,
} from '@/features/extensions/model/editor-adapter'

import type { ExtensionRecord } from '@/features/extensions/model/types'

const COMPONENT_HEADER_RE = /^\s*:::\s*(.+)$/

export function createComponentAttributeSource(getExtensions?: () => readonly ExtensionRecord[]) {
  return (context: CompletionContext): CompletionResult | null => {
    const { state, pos } = context
    const line = state.doc.lineAt(pos)
    const offset = pos - line.from
    const textBefore = line.text.slice(0, offset)

    const headerMatch = COMPONENT_HEADER_RE.exec(textBefore)
    if (!headerMatch) return null

    const headerInfo = headerMatch[1] ?? ''
    const parsed = parseComponentInfo(headerInfo)
    if (!parsed.rawAttrs && !/\s$/.test(headerInfo)) return null

    const hasTrailingSpace = /\s$/.test(headerInfo)
    const attrTextBefore = parsed.rawAttrs
    if (attrTextBefore.includes('{') || attrTextBefore.includes('}')) return null

    const tokenStart = hasTrailingSpace
      ? attrTextBefore.length
      : Math.max(attrTextBefore.lastIndexOf(' ') + 1, 0)
    const currentToken = hasTrailingSpace ? '' : attrTextBefore.slice(tokenStart)
    if (currentToken.includes('=')) return null

    const existingPart = hasTrailingSpace ? attrTextBefore : attrTextBefore.slice(0, tokenStart)
    const existingAttrs = parseComponentAttributes(existingPart)
    const existingKeys = new Set(Object.keys(existingAttrs))
    const query = currentToken
    const replacementFrom = pos - query.length
    const beforeFrom =
      replacementFrom > 0 ? state.sliceDoc(replacementFrom - 1, replacementFrom) : ''
    const insertPrefix =
      replacementFrom > line.from && beforeFrom && !/\s/.test(beforeFrom) ? ' ' : ''
    const queryLower = query.toLowerCase()

    if (parsed.name === 'ext') {
      const extensions = getExtensions?.() ?? []
      if (!existingKeys.has('use')) {
        const enabledBlocks = getEnabledBlockExtensions(extensions)
        const useOptions: Completion[] = enabledBlocks
          .filter((ext) => {
            if (!queryLower) return true
            const label = ext.manifest?.block?.label ?? ext.manifest?.displayName ?? ext.name
            return (
              'use'.includes(queryLower) ||
              ext.extId.toLowerCase().includes(queryLower) ||
              label.toLowerCase().includes(queryLower)
            )
          })
          .map((ext) => ({
            label: `use="${ext.extId}"`,
            type: 'property',
            detail: ext.manifest?.block?.label || ext.manifest?.displayName || ext.name,
            apply: `${insertPrefix}use="${ext.extId}"`,
          }))

        if (useOptions.length > 0) {
          return {
            from: replacementFrom,
            to: pos,
            options: useOptions,
            filter: false,
          }
        }

        if (enabledBlocks.length === 0 && (!queryLower || 'use'.includes(queryLower))) {
          return {
            from: replacementFrom,
            to: pos,
            options: [
              {
                label: 'use',
                type: 'property',
                detail: '扩展 ID (namespace/name)',
                apply: `${insertPrefix}use=""`,
              },
            ],
            filter: false,
          }
        }

        return null
      }

      const extCtx = resolveExtensionBlockContext(
        existingAttrs.use ?? '',
        extensions,
        existingAttrs,
      )
      if (extCtx.meta.attrs.length === 0) return null

      const attrOptions = extCtx.meta.attrs
        .filter((attr) => !existingKeys.has(attr.key))
        .filter((attr) => (queryLower ? attr.key.toLowerCase().includes(queryLower) : true))
        .map((attr) => ({
          label: attr.key,
          type: 'property',
          detail: attr.label,
          apply: `${insertPrefix}${attr.key}=""`,
        }))

      if (!attrOptions.length) return null

      return {
        from: replacementFrom,
        to: pos,
        options: attrOptions,
        filter: false,
      }
    }

    const component = getMarkdownComponent(parsed.name)
    if (!component || component.attrs.length === 0) return null

    const options = component.attrs
      .filter((attr) => !existingKeys.has(attr.key))
      .filter((attr) => (queryLower ? attr.key.toLowerCase().includes(queryLower) : true))
      .map((attr) => ({
        label: attr.key,
        type: 'property',
        detail: attr.label,
        apply: `${insertPrefix}${attr.key}=""`,
      }))

    if (!options.length) return null

    return {
      from: replacementFrom,
      to: pos,
      options,
      filter: false,
    }
  }
}

export const componentAttributeSource = createComponentAttributeSource()
