import type {
  ContentPresentation,
  ExtensionParamDefinition,
  PresentationEffect,
} from '@shared/extensions'

export const MAX_CONTENT_PAGE_EFFECTS = 3

export const INLINE_JS_STARTER_TEMPLATE = `export default {
  mount({ contentRoot, theme, reducedMotion, signal }) {
    // 在这里操作 contentRoot（正文容器）
    // 记得返回清理函数，离开页面时会自动执行
    return () => {}
  },
}
`

export function clonePresentation(
  value: ContentPresentation | null | undefined,
): ContentPresentation {
  if (!value) return { effects: [], inline: { css: '', js: '' } }
  return {
    effects: Array.isArray(value.effects)
      ? value.effects.map((eff) => ({
          use: eff.use,
          params: eff.params ? { ...eff.params } : {},
        }))
      : [],
    inline: {
      css: value.inline?.css ?? '',
      js: value.inline?.js ?? '',
    },
  }
}

export function normalizePresentation(
  value: ContentPresentation | null | undefined,
): ContentPresentation | null {
  if (!value) return null

  const seen = new Set<string>()
  const effects: PresentationEffect[] = []
  for (const eff of value.effects ?? []) {
    const use = eff.use?.trim() ?? ''
    if (!use || seen.has(use)) continue
    seen.add(use)
    const cleanParams: Record<string, string> = {}
    for (const [k, v] of Object.entries(eff.params ?? {})) {
      const key = k.trim()
      if (!key) continue
      if (v !== undefined && v !== null && String(v) !== '') {
        cleanParams[key] = String(v)
      }
    }
    effects.push(Object.keys(cleanParams).length > 0 ? { use, params: cleanParams } : { use })
    if (effects.length >= MAX_CONTENT_PAGE_EFFECTS) break
  }

  const css = value.inline?.css?.trim() ?? ''
  const js = value.inline?.js?.trim() ?? ''
  const inline = css || js ? { ...(css ? { css } : {}), ...(js ? { js } : {}) } : undefined

  if (effects.length === 0 && !inline) return null
  return {
    ...(effects.length > 0 ? { effects } : {}),
    ...(inline ? { inline } : {}),
  }
}

export function countPresentationItems(value: ContentPresentation | null | undefined): number {
  if (!value) return 0
  let count = Array.isArray(value.effects) ? value.effects.length : 0
  if (value.inline?.css?.trim()) count += 1
  if (value.inline?.js?.trim()) count += 1
  return count
}

export function addPageEffect(
  current: ContentPresentation | null | undefined,
  extId: string,
  paramDefs: ExtensionParamDefinition[] = [],
): ContentPresentation {
  const next = clonePresentation(current)
  const use = extId.trim()
  if (!use) return next
  const list = next.effects ?? []
  if (list.length >= MAX_CONTENT_PAGE_EFFECTS || list.some((item) => item.use === use)) {
    return next
  }
  const params: Record<string, string> = {}
  for (const def of paramDefs) {
    if (def.defaultValue !== undefined && def.defaultValue !== '') {
      params[def.key] = def.defaultValue
    }
  }
  list.push({ use, params })
  next.effects = list
  return next
}

export function removePageEffect(
  current: ContentPresentation | null | undefined,
  index: number,
): ContentPresentation {
  const next = clonePresentation(current)
  const list = next.effects ?? []
  if (index >= 0 && index < list.length) {
    list.splice(index, 1)
  }
  next.effects = list
  return next
}

export function movePageEffect(
  current: ContentPresentation | null | undefined,
  index: number,
  direction: -1 | 1,
): ContentPresentation {
  const next = clonePresentation(current)
  const list = next.effects ?? []
  const target = index + direction
  if (index < 0 || index >= list.length || target < 0 || target >= list.length) {
    return next
  }
  const [moved] = list.splice(index, 1)
  if (moved) {
    list.splice(target, 0, moved)
  }
  next.effects = list
  return next
}

export function updatePageEffectParam(
  current: ContentPresentation | null | undefined,
  index: number,
  key: string,
  value: string,
): ContentPresentation {
  const next = clonePresentation(current)
  const item = next.effects?.[index]
  if (!item) return next
  item.params = { ...(item.params ?? {}), [key]: value }
  return next
}

export function clearInlineJs(
  current: ContentPresentation | null | undefined,
): ContentPresentation {
  const next = clonePresentation(current)
  next.inline = { css: next.inline?.css ?? '', js: '' }
  return next
}
