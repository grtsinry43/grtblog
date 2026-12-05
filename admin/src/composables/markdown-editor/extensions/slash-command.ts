import { syntaxTree } from '@codemirror/language'
import {
  Prec,
  StateEffect,
  StateField,
  type EditorState,
  type Extension,
  type Transaction,
} from '@codemirror/state'
import {
  EditorView,
  keymap,
  showTooltip,
  type Tooltip,
  type TooltipView,
  type ViewUpdate,
} from '@codemirror/view'

import { markdownComponents } from '@/composables/markdown/shared/components'
import { buildExtensionSlashItems } from '@/features/extensions/model/editor-adapter'

import type { ExtensionRecord } from '@/features/extensions/model/types'

export type SlashCommandCategory = 'formatting' | 'builtin' | 'federation' | 'ai' | 'extension'

export interface SlashCategoryMeta {
  id: SlashCommandCategory
  label: string
  fullLabel: string
}

export const SLASH_CATEGORIES: readonly SlashCategoryMeta[] = [
  { id: 'formatting', label: '排版', fullLabel: '排版样式' },
  { id: 'builtin', label: '组件', fullLabel: '内置组件' },
  { id: 'federation', label: '联合', fullLabel: '跨站联合' },
  { id: 'ai', label: 'AI', fullLabel: 'AI 操作' },
  { id: 'extension', label: '扩展', fullLabel: '扩展组件' },
]

const CATEGORY_META_MAP = new Map<SlashCommandCategory, SlashCategoryMeta>(
  SLASH_CATEGORIES.map((category) => [category.id, category]),
)

export interface SlashCommandItem {
  id: string
  category: SlashCommandCategory
  label: string
  detail: string
  searchText: string
  apply: string | ((view: EditorView, from: number, to: number) => void)
}

interface SlashMenuMatch {
  from: number
  to: number
  query: string
}

interface SlashMenuState {
  from: number
  to: number
  query: string
  activeCategory: SlashCommandCategory
  selectedIndex: number
  tooltip: Tooltip | null
}

export const setSlashCategoryEffect = StateEffect.define<SlashCommandCategory>()
export const setSlashSelectionEffect = StateEffect.define<number>()
export const closeSlashMenuEffect = StateEffect.define<null>()

const SLASH_TRIGGER_RE = /(?:^|\s)\/([\w\u4e00-\u9fff@-]*)$/

const FORMATTING_ITEMS: readonly SlashCommandItem[] = [
  {
    id: 'fmt:heading-1',
    category: 'formatting',
    label: 'Heading 1',
    detail: '一级标题',
    searchText: 'heading 1 h1 一级标题 标题 排版 排版样式',
    apply: '# ',
  },
  {
    id: 'fmt:heading-2',
    category: 'formatting',
    label: 'Heading 2',
    detail: '二级标题',
    searchText: 'heading 2 h2 二级标题 标题 排版 排版样式',
    apply: '## ',
  },
  {
    id: 'fmt:code-block',
    category: 'formatting',
    label: 'Code Block',
    detail: '代码块',
    searchText: 'code block 代码块 code 排版 排版样式',
    apply: '```\n\n```',
  },
  {
    id: 'fmt:quote',
    category: 'formatting',
    label: 'Quote',
    detail: '引用',
    searchText: 'quote blockquote 引用 排版 排版样式',
    apply: '> ',
  },
  {
    id: 'fmt:pangu',
    category: 'formatting',
    label: 'Pangu 盘古格式化',
    detail: '全文中英文间自动加空格',
    searchText: 'pangu 盘古格式化 空格 排版 排版样式',
    apply: (view, from, to) => {
      view.dispatch({
        changes: { from, to, insert: '' },
        effects: closeSlashMenuEffect.of(null),
      })
      view.dom.dispatchEvent(new CustomEvent('pangu-format-trigger', { bubbles: true }))
    },
  },
]

const FEDERATION_ITEMS: readonly SlashCommandItem[] = [
  {
    id: 'fed:mention',
    category: 'federation',
    label: '@mention',
    detail: '联合提及',
    searchText: '@mention mention 联合提及 跨站联合 联合',
    apply: (view, from, to) => {
      view.dispatch({
        changes: { from, to, insert: '' },
        effects: closeSlashMenuEffect.of(null),
      })
      view.dom.dispatchEvent(new CustomEvent('federation-mention-trigger', { bubbles: true }))
    },
  },
  {
    id: 'fed:citation',
    category: 'federation',
    label: 'Citation',
    detail: '联合引用',
    searchText: 'citation 联合引用 引用 跨站联合 联合',
    apply: (view, from, to) => {
      view.dispatch({
        changes: { from, to, insert: '' },
        effects: closeSlashMenuEffect.of(null),
      })
      view.dom.dispatchEvent(new CustomEvent('federation-citation-trigger', { bubbles: true }))
    },
  },
]

const AI_ITEMS: readonly SlashCommandItem[] = [
  {
    id: 'ai:rewrite',
    category: 'ai',
    label: 'AI 改写',
    detail: 'AI 改写/扩写内容',
    searchText: 'ai rewrite 改写 扩写 ai操作',
    apply: (view, from, to) => {
      view.dispatch({
        changes: { from, to, insert: '' },
        effects: closeSlashMenuEffect.of(null),
      })
      view.dom.dispatchEvent(new CustomEvent('ai-rewrite-trigger', { bubbles: true }))
    },
  },
]

const BUILTIN_ITEMS: readonly SlashCommandItem[] = markdownComponents
  .filter((component) => component.showInSlashMenu !== false && component.insertTemplate.trim())
  .map((component) => {
    const detail = component.description || component.name
    return {
      id: `builtin:${component.name}`,
      category: 'builtin' as const,
      label: component.label,
      detail,
      searchText: [component.label, component.name, detail, '组件', '内置组件']
        .join(' ')
        .toLowerCase(),
      apply: component.insertTemplate,
    }
  })

export function getSlashCommandItems(
  extensions: readonly ExtensionRecord[] = [],
): SlashCommandItem[] {
  const extItems: SlashCommandItem[] = buildExtensionSlashItems(extensions).map((item) => ({
    id: `ext:${item.extId}`,
    category: 'extension',
    label: item.label,
    detail: item.detail,
    searchText: `${item.searchText} 扩展 扩展组件`.toLowerCase(),
    apply: item.insertTemplate,
  }))

  return [...FORMATTING_ITEMS, ...BUILTIN_ITEMS, ...FEDERATION_ITEMS, ...AI_ITEMS, ...extItems]
}

export function filterSlashCommandItems(
  items: readonly SlashCommandItem[],
  activeCategory: SlashCommandCategory,
  query: string,
): SlashCommandItem[] {
  const normalized = query.trim().toLowerCase()
  if (!normalized) {
    return items.filter((item) => item.category === activeCategory)
  }
  return items.filter((item) => item.searchText.includes(normalized))
}

function matchSlashAtCursor(state: EditorState, pos: number): SlashMenuMatch | null {
  const selection = state.selection.main
  if (!selection.empty) return null

  const line = state.doc.lineAt(pos)
  const offset = pos - line.from
  const textBefore = line.text.slice(0, offset)
  const match = SLASH_TRIGGER_RE.exec(textBefore)
  if (!match) return null

  const tree = syntaxTree(state)
  const node = tree.resolveInner(pos, -1)
  if (node.name.includes('Code') || node.name.includes('Comment')) {
    return null
  }

  const slashFrom = line.from + match.index + (match[0].startsWith(' ') ? 1 : 0)
  return {
    from: slashFrom,
    to: pos,
    query: match[1] ?? '',
  }
}

function clampSelectionIndex(index: number, count: number): number {
  if (count <= 0) return 0
  return Math.max(0, Math.min(index, count - 1))
}

function applySlashItem(view: EditorView, item: SlashCommandItem, from: number, to: number) {
  if (typeof item.apply === 'string') {
    view.dispatch({
      changes: { from, to, insert: item.apply },
      selection: { anchor: from + item.apply.length },
      effects: closeSlashMenuEffect.of(null),
    })
    return
  }
  item.apply(view, from, to)
}

function cycleCategory(current: SlashCommandCategory, delta: 1 | -1): SlashCommandCategory {
  const idx = SLASH_CATEGORIES.findIndex((c) => c.id === current)
  const baseIdx = idx === -1 ? 0 : idx
  const nextIdx = (baseIdx + delta + SLASH_CATEGORIES.length) % SLASH_CATEGORIES.length
  return SLASH_CATEGORIES[nextIdx]!.id
}

export function createSlashCommandExtension(
  getExtensions?: () => readonly ExtensionRecord[],
): Extension {
  const resolveItems = () => getSlashCommandItems(getExtensions?.() ?? [])

  const createTooltipView = (
    initialView: EditorView,
    getField: () => StateField<SlashMenuState | null>,
  ): TooltipView => {
    const dom = document.createElement('div')
    dom.className = 'cm-slash-menu'
    dom.setAttribute('role', 'dialog')
    dom.setAttribute('aria-label', '快捷命令菜单')

    // 阻止 mousedown 夺取编辑器焦点
    dom.addEventListener('mousedown', (event) => {
      event.preventDefault()
    })

    const render = (view: EditorView) => {
      const menu = view.state.field(getField(), false)
      if (!menu) return

      const visibleItems = filterSlashCommandItems(resolveItems(), menu.activeCategory, menu.query)
      const isSearching = menu.query.trim().length > 0

      dom.replaceChildren()

      if (isSearching) {
        const searchHeader = document.createElement('div')
        searchHeader.className = 'cm-slash-search-header'

        const searchLabel = document.createElement('span')
        searchLabel.className = 'cm-slash-search-label'
        searchLabel.textContent = `搜索 “${menu.query}” · 全部分类`

        const countLabel = document.createElement('span')
        countLabel.className = 'cm-slash-search-count'
        countLabel.textContent = `${visibleItems.length} 项`

        searchHeader.append(searchLabel, countLabel)
        dom.appendChild(searchHeader)
      } else {
        const tablist = document.createElement('div')
        tablist.className = 'cm-slash-tabs'
        tablist.setAttribute('role', 'tablist')

        for (const cat of SLASH_CATEGORIES) {
          const tabBtn = document.createElement('button')
          tabBtn.type = 'button'
          tabBtn.className = 'cm-slash-tab'
          tabBtn.setAttribute('role', 'tab')
          tabBtn.title = cat.fullLabel
          tabBtn.setAttribute('aria-label', cat.fullLabel)
          tabBtn.textContent = cat.label

          const isActive = cat.id === menu.activeCategory
          if (isActive) {
            tabBtn.classList.add('is-active')
          }
          tabBtn.setAttribute('aria-selected', isActive ? 'true' : 'false')
          tabBtn.addEventListener('click', () => {
            view.dispatch({ effects: setSlashCategoryEffect.of(cat.id) })
          })
          tablist.appendChild(tabBtn)
        }

        dom.appendChild(tablist)
      }

      const listEl = document.createElement('div')
      listEl.className = 'cm-slash-list'
      listEl.setAttribute('role', 'listbox')

      if (visibleItems.length === 0) {
        const emptyEl = document.createElement('div')
        emptyEl.className = 'cm-slash-empty'
        emptyEl.textContent =
          menu.activeCategory === 'extension' ? '暂无已启用的扩展组件' : '当前分类暂无可用项'
        listEl.appendChild(emptyEl)
      } else {
        let selectedEl: HTMLButtonElement | null = null
        for (const [index, item] of visibleItems.entries()) {
          const btn = document.createElement('button')
          btn.type = 'button'
          btn.className = 'cm-slash-item'
          btn.setAttribute('role', 'option')

          const isSelected = index === menu.selectedIndex
          if (isSelected) {
            btn.classList.add('is-selected')
            selectedEl = btn
          }
          btn.setAttribute('aria-selected', isSelected ? 'true' : 'false')

          const main = document.createElement('span')
          main.className = 'cm-slash-item-main'

          const labelEl = document.createElement('span')
          labelEl.className = 'cm-slash-item-label'
          labelEl.textContent = item.label
          main.appendChild(labelEl)

          if (isSearching) {
            const catMeta = CATEGORY_META_MAP.get(item.category)
            if (catMeta) {
              const catBadge = document.createElement('span')
              catBadge.className = 'cm-slash-item-cat'
              catBadge.textContent = catMeta.label
              main.appendChild(catBadge)
            }
          }

          const detailEl = document.createElement('span')
          detailEl.className = 'cm-slash-item-detail'
          detailEl.textContent = item.detail

          btn.append(main, detailEl)

          btn.addEventListener('mouseenter', () => {
            const current = view.state.field(getField(), false)
            if (current && current.selectedIndex !== index) {
              view.dispatch({ effects: setSlashSelectionEffect.of(index) })
            }
          })

          btn.addEventListener('click', () => {
            const current = view.state.field(getField(), false)
            if (!current) return
            applySlashItem(view, item, current.from, current.to)
          })

          listEl.appendChild(btn)
        }

        selectedEl?.scrollIntoView?.({ block: 'nearest' })
      }

      dom.appendChild(listEl)

      const footer = document.createElement('div')
      footer.className = 'cm-slash-footer'

      const leftHint = document.createElement('span')
      leftHint.textContent = isSearching ? '跨全部分类匹配' : 'Tab / ← → 切换分类'

      const rightHint = document.createElement('span')
      rightHint.textContent = '↑ ↓ 选择 · Enter 插入'

      footer.append(leftHint, rightHint)
      dom.appendChild(footer)
    }

    render(initialView)

    return {
      dom,
      update(update: ViewUpdate) {
        const field = getField()
        if (update.state.field(field, false) !== update.startState.field(field, false)) {
          render(update.view)
        }
      },
    }
  }

  const createTooltipSpec = (pos: number): Tooltip => ({
    pos,
    above: false,
    strictSide: false,
    create: (view) => createTooltipView(view, () => menuField),
  })

  const menuField: StateField<SlashMenuState | null> = StateField.define<SlashMenuState | null>({
    create(): SlashMenuState | null {
      return null
    },
    update(prev: SlashMenuState | null, tr: Transaction): SlashMenuState | null {
      let next: SlashMenuState | null = prev

      for (const effect of tr.effects) {
        if (effect.is(closeSlashMenuEffect)) {
          return null
        }
      }

      if (tr.docChanged || tr.selection) {
        const match = matchSlashAtCursor(tr.state, tr.state.selection.main.head)
        if (!match) {
          return null
        }
        if (!prev && !tr.docChanged) {
          return null
        }

        const activeCategory = prev?.activeCategory ?? 'formatting'
        const visibleItems = filterSlashCommandItems(resolveItems(), activeCategory, match.query)
        const isSearching = match.query.trim().length > 0
        const shouldShowTooltip = !isSearching || visibleItems.length > 0
        const queryChanged = prev?.query !== match.query

        const tooltip = shouldShowTooltip
          ? prev?.tooltip && prev.from === match.from
            ? prev.tooltip
            : createTooltipSpec(match.from)
          : null

        next = {
          from: match.from,
          to: match.to,
          query: match.query,
          activeCategory,
          selectedIndex: queryChanged
            ? 0
            : clampSelectionIndex(prev?.selectedIndex ?? 0, visibleItems.length),
          tooltip,
        }
      }

      if (!next) return null

      for (const effect of tr.effects) {
        if (effect.is(setSlashCategoryEffect)) {
          const current: SlashMenuState = next
          const activeCategory = effect.value
          const isSearching: boolean = current.query.trim().length > 0
          const visibleItems = filterSlashCommandItems(
            resolveItems(),
            activeCategory,
            current.query,
          )
          const shouldShowTooltip: boolean = !isSearching || visibleItems.length > 0

          next = {
            ...current,
            activeCategory,
            selectedIndex: 0,
            tooltip: shouldShowTooltip
              ? (current.tooltip ?? createTooltipSpec(current.from))
              : null,
          }
        } else if (effect.is(setSlashSelectionEffect)) {
          const current: SlashMenuState = next
          const visibleItems = filterSlashCommandItems(
            resolveItems(),
            current.activeCategory,
            current.query,
          )
          next = {
            ...current,
            selectedIndex: clampSelectionIndex(effect.value, visibleItems.length),
          }
        }
      }

      return next
    },
    provide: (field) => showTooltip.from(field, (state) => state?.tooltip ?? null),
  })

  const slashKeymap = Prec.high(
    keymap.of([
      {
        key: 'ArrowDown',
        run(view) {
          if (view.composing) return false
          const menu = view.state.field(menuField, false)
          if (!menu?.tooltip) return false
          const items = filterSlashCommandItems(resolveItems(), menu.activeCategory, menu.query)
          if (items.length === 0) return false
          const nextIdx = (menu.selectedIndex + 1) % items.length
          view.dispatch({ effects: setSlashSelectionEffect.of(nextIdx) })
          return true
        },
      },
      {
        key: 'ArrowUp',
        run(view) {
          if (view.composing) return false
          const menu = view.state.field(menuField, false)
          if (!menu?.tooltip) return false
          const items = filterSlashCommandItems(resolveItems(), menu.activeCategory, menu.query)
          if (items.length === 0) return false
          const nextIdx = (menu.selectedIndex - 1 + items.length) % items.length
          view.dispatch({ effects: setSlashSelectionEffect.of(nextIdx) })
          return true
        },
      },
      {
        key: 'Enter',
        run(view) {
          if (view.composing) return false
          const menu = view.state.field(menuField, false)
          if (!menu?.tooltip) return false
          const items = filterSlashCommandItems(resolveItems(), menu.activeCategory, menu.query)
          const selected = items[menu.selectedIndex]
          if (!selected) {
            view.dispatch({ effects: closeSlashMenuEffect.of(null) })
            return false
          }
          applySlashItem(view, selected, menu.from, menu.to)
          return true
        },
      },
      {
        key: 'Escape',
        run(view) {
          if (view.composing) return false
          const menu = view.state.field(menuField, false)
          if (!menu?.tooltip) return false
          view.dispatch({ effects: closeSlashMenuEffect.of(null) })
          return true
        },
      },
      {
        key: 'Tab',
        run(view) {
          if (view.composing) return false
          const menu = view.state.field(menuField, false)
          if (!menu?.tooltip) return false
          if (menu.query.trim() === '') {
            view.dispatch({
              effects: setSlashCategoryEffect.of(cycleCategory(menu.activeCategory, 1)),
            })
            return true
          }
          const items = filterSlashCommandItems(resolveItems(), menu.activeCategory, menu.query)
          const selected = items[menu.selectedIndex]
          if (!selected) return false
          applySlashItem(view, selected, menu.from, menu.to)
          return true
        },
      },
      {
        key: 'Shift-Tab',
        run(view) {
          if (view.composing) return false
          const menu = view.state.field(menuField, false)
          if (!menu?.tooltip || menu.query.trim() !== '') return false
          view.dispatch({
            effects: setSlashCategoryEffect.of(cycleCategory(menu.activeCategory, -1)),
          })
          return true
        },
      },
      {
        key: 'ArrowRight',
        run(view) {
          if (view.composing) return false
          const menu = view.state.field(menuField, false)
          if (!menu?.tooltip || menu.query.trim() !== '') return false
          view.dispatch({
            effects: setSlashCategoryEffect.of(cycleCategory(menu.activeCategory, 1)),
          })
          return true
        },
      },
      {
        key: 'ArrowLeft',
        run(view) {
          if (view.composing) return false
          const menu = view.state.field(menuField, false)
          if (!menu?.tooltip || menu.query.trim() !== '') return false
          view.dispatch({
            effects: setSlashCategoryEffect.of(cycleCategory(menu.activeCategory, -1)),
          })
          return true
        },
      },
    ]),
  )

  const blurCloser = EditorView.domEventHandlers({
    blur: (_event, view) => {
      if (view.state.field(menuField, false)) {
        view.dispatch({ effects: closeSlashMenuEffect.of(null) })
      }
    },
  })

  return [menuField, slashKeymap, blurCloser]
}
