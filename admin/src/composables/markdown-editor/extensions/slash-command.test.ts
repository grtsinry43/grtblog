import { markdown } from '@codemirror/lang-markdown'
import { EditorState } from '@codemirror/state'
import { EditorView } from '@codemirror/view'
import { afterEach, describe, expect, it } from 'vitest'

import {
  SLASH_CATEGORIES,
  createSlashCommandExtension,
  filterSlashCommandItems,
  getSlashCommandItems,
} from './slash-command'

import type { ExtensionRecord } from '@/features/extensions/model/types'

function makeBlockExtension(overrides: Partial<ExtensionRecord> = {}): ExtensionRecord {
  return {
    id: 1,
    sourceId: 1,
    extId: 'grtblog-demo/svelte-counter',
    namespace: 'grtblog-demo',
    name: 'svelte-counter',
    kind: 'block',
    version: '0.1.0',
    isolation: 'shadow',
    commitSha: 'abc1234',
    filesDigest: 'sha256:1111',
    manifest: {
      schemaVersion: 1,
      name: 'svelte-counter',
      version: '0.1.0',
      kind: 'block',
      displayName: 'Svelte Counter',
      description: 'Counter widget',
      engine: { sdk: 1 },
      entry: 'dist/entry.js',
      block: {
        label: 'Svelte 计数器',
        attrs: [],
        insertTemplate: '::: ext use="grtblog-demo/svelte-counter"\n\n:::',
      },
    },
    lockfile: { schemaVersion: 1, algorithm: 'sha256', files: {} },
    enabled: true,
    previousVersion: '',
    previousCommitSha: '',
    previousFilesDigest: '',
    hasPreviousVersion: false,
    assetBase: '/ext/grtblog-demo/svelte-counter@1111',
    installedAt: '2026-12-06T00:00:00Z',
    updatedAt: '2026-12-06T00:00:00Z',
    ...overrides,
  }
}

const activeViews: EditorView[] = []

function createEditor(extensions: ExtensionRecord[] = [], doc = ''): EditorView {
  const host = document.createElement('div')
  document.body.appendChild(host)
  const view = new EditorView({
    parent: host,
    state: EditorState.create({
      doc,
      extensions: [markdown(), createSlashCommandExtension(() => extensions)],
    }),
  })
  activeViews.push(view)
  return view
}

afterEach(() => {
  while (activeViews.length) {
    const view = activeViews.pop()
    const host = view?.dom.parentElement
    view?.destroy()
    host?.remove()
  }
})

describe('tabbed slash command menu', () => {
  it('defines five compact categories without an All tab and categorizes commands cleanly', () => {
    expect(SLASH_CATEGORIES.map((c) => c.id)).toEqual([
      'formatting',
      'builtin',
      'federation',
      'ai',
      'extension',
    ])
    expect(SLASH_CATEGORIES.map((c) => c.label)).toEqual(['排版', '组件', '联合', 'AI', '扩展'])

    const extList = [
      makeBlockExtension({ id: 1, enabled: true, kind: 'block' }),
      makeBlockExtension({
        id: 2,
        extId: 'grtblog-demo/disabled-note',
        name: 'disabled-note',
        enabled: false,
        manifest: {
          schemaVersion: 1,
          name: 'disabled-note',
          version: '0.1.0',
          kind: 'block',
          displayName: 'Disabled Note',
          engine: { sdk: 1 },
          entry: 'dist/entry.js',
          block: {
            label: '停用组件',
            attrs: [],
            insertTemplate: '::: ext use="grtblog-demo/disabled-note"\n\n:::',
          },
        },
      }),
      makeBlockExtension({
        id: 3,
        extId: 'grtblog-demo/snow',
        name: 'snow',
        kind: 'page-effect',
        enabled: true,
      }),
    ]

    const items = getSlashCommandItems(extList)

    expect(filterSlashCommandItems(items, 'formatting', '').map((i) => i.label)).toEqual([
      'Heading 1',
      'Heading 2',
      'Code Block',
      'Quote',
      'Pangu 盘古格式化',
    ])

    const builtinLabels = filterSlashCommandItems(items, 'builtin', '').map((i) => i.label)
    expect(builtinLabels).toContain('Callout')
    expect(builtinLabels).toContain('Link Card')
    expect(builtinLabels).not.toContain('Federation Mention')
    expect(builtinLabels).not.toContain('Federation Citation')

    expect(filterSlashCommandItems(items, 'federation', '').map((i) => i.label)).toEqual([
      '@mention',
      'Citation',
    ])

    expect(filterSlashCommandItems(items, 'ai', '').map((i) => i.label)).toEqual(['AI 改写'])

    expect(filterSlashCommandItems(items, 'extension', '').map((i) => i.label)).toEqual([
      'Svelte 计数器',
    ])
  })

  it('searches across all categories regardless of active tab when query is non-empty', () => {
    const items = getSlashCommandItems([makeBlockExtension()])

    expect(
      filterSlashCommandItems(items, 'formatting', 'svelte-counter').map((i) => i.label),
    ).toEqual(['Svelte 计数器'])
    expect(filterSlashCommandItems(items, 'extension', '提示').map((i) => i.label)).toContain(
      'Callout',
    )
    expect(filterSlashCommandItems(items, 'builtin', '@mention').map((i) => i.label)).toEqual([
      '@mention',
    ])
    expect(filterSlashCommandItems(items, 'formatting', 'fed')).toEqual([])
  })

  it('renders interactive category tabs, switches tabs without losing focus, and inserts cross-category search matches', () => {
    const view = createEditor([makeBlockExtension()])

    view.dispatch({
      changes: { from: 0, to: 0, insert: '/' },
      selection: { anchor: 1 },
    })

    const menu = document.body.querySelector('.cm-slash-menu') as HTMLElement | null
    expect(menu).not.toBeNull()

    const tabs = Array.from(menu!.querySelectorAll<HTMLButtonElement>('.cm-slash-tab'))
    expect(tabs.map((tab) => tab.textContent)).toEqual(['排版', '组件', '联合', 'AI', '扩展'])
    expect(tabs[0]?.classList.contains('is-active')).toBe(true)

    const initialLabels = Array.from(
      menu!.querySelectorAll<HTMLElement>('.cm-slash-item-label'),
    ).map((el) => el.textContent)
    expect(initialLabels).toContain('Heading 1')
    expect(initialLabels).not.toContain('Svelte 计数器')

    // 切换到「扩展」tab
    tabs[4]?.click()
    expect(menu!.querySelectorAll('.cm-slash-tab')[4]?.classList.contains('is-active')).toBe(true)
    const extLabels = Array.from(menu!.querySelectorAll<HTMLElement>('.cm-slash-item-label')).map(
      (el) => el.textContent,
    )
    expect(extLabels).toEqual(['Svelte 计数器'])

    // 切回「排版」，再继续输入关键词跨全部分类搜索扩展
    menu!.querySelectorAll<HTMLButtonElement>('.cm-slash-tab')[0]?.click()
    view.dispatch({
      changes: { from: 1, to: 1, insert: 'svelte-counter' },
      selection: { anchor: 15 },
    })

    expect(menu!.querySelector('.cm-slash-search-header')).not.toBeNull()
    expect(menu!.querySelector('.cm-slash-item-cat')?.textContent).toBe('扩展')
    const matchedItem = menu!.querySelector<HTMLButtonElement>('.cm-slash-item')
    expect(matchedItem?.querySelector('.cm-slash-item-label')?.textContent).toBe('Svelte 计数器')

    matchedItem?.click()
    expect(view.state.doc.toString()).toBe('::: ext use="grtblog-demo/svelte-counter"\n\n:::')
    expect(document.body.querySelector('.cm-slash-menu')).toBeNull()
  })

  it('hides menu when query has no matches and stays closed inside fenced code blocks', () => {
    const view = createEditor([makeBlockExtension()])

    view.dispatch({
      changes: { from: 0, to: 0, insert: '/nonexistent-xyz' },
      selection: { anchor: 16 },
    })
    expect(document.body.querySelector('.cm-slash-menu')).toBeNull()

    const codeView = createEditor([], '```ts\n\n```')
    codeView.dispatch({
      changes: { from: 6, to: 6, insert: '/' },
      selection: { anchor: 7 },
    })
    expect(document.body.querySelector('.cm-slash-menu')).toBeNull()
  })
})
