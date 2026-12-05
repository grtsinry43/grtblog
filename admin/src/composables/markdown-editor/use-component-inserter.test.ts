import { EditorState } from '@codemirror/state'
import { EditorView } from '@codemirror/view'
import { afterEach, describe, expect, it } from 'vitest'
import { shallowRef } from 'vue'

import { useComponentInserter } from './use-component-inserter'

import type { ExtensionRecord } from '@/features/extensions/model/types'

const mountedViews: EditorView[] = []

function createEditor(doc: string) {
  const host = document.createElement('div')
  document.body.appendChild(host)
  const view = new EditorView({
    state: EditorState.create({ doc }),
    parent: host,
  })
  mountedViews.push(view)
  return view
}

function makeExtension(overrides: Partial<ExtensionRecord> = {}): ExtensionRecord {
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
      engine: { sdk: 1 },
      entry: 'dist/entry.js',
      block: {
        label: 'Svelte 计数器',
        attrs: [
          { key: 'initial', label: '初始值', defaultValue: '0', inputType: 'number' },
          { key: 'step', label: '步长', defaultValue: '1', inputType: 'number' },
        ],
        body: { label: '说明文本', placeholder: '可选' },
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

afterEach(() => {
  while (mountedViews.length > 0) {
    mountedViews.pop()?.destroy()
  }
  document.body.innerHTML = ''
})

describe('useComponentInserter with ::: ext blocks', () => {
  it('resolves manifest.block schema, updates attrs, and preserves use as first attribute', () => {
    const initialDoc = '::: ext use="grtblog-demo/svelte-counter" initial="10"\n原始正文\n:::'
    const view = createEditor(initialDoc)
    const viewRef = shallowRef<EditorView | undefined>(view)
    const inserter = useComponentInserter(viewRef, {
      getExtensions: () => [makeExtension()],
    })

    inserter.open({
      name: 'ext',
      attrs: { use: 'grtblog-demo/svelte-counter', initial: '10' },
      rawAttrs: 'use="grtblog-demo/svelte-counter" initial="10"',
      blockFrom: 0,
      blockTo: initialDoc.length,
      headerFrom: 0,
      headerTo: initialDoc.indexOf('\n'),
      body: '原始正文',
      hasClosingFence: true,
      isComponentSyntax: false,
    })

    expect(inserter.extensionContext.value?.status).toBe('enabled')
    expect(inserter.componentMeta.value?.attrs.map((a) => a.key)).toEqual(['initial', 'step'])

    inserter.updateAttr('step', '2')
    inserter.updateBody('更新后的说明')

    expect(view.state.doc.toString()).toBe(
      '::: ext use="grtblog-demo/svelte-counter" initial="10" step="2"\n更新后的说明\n:::',
    )
  })

  it('preserves use and extra attrs when editing a disabled or missing extension', () => {
    const initialDoc = '::: ext use="unknown/widget" theme="dark"\n说明\n:::'
    const view = createEditor(initialDoc)
    const viewRef = shallowRef<EditorView | undefined>(view)
    const inserter = useComponentInserter(viewRef, {
      getExtensions: () => [makeExtension({ enabled: false })],
    })

    inserter.open({
      name: 'ext',
      attrs: { use: 'unknown/widget', theme: 'dark' },
      rawAttrs: 'use="unknown/widget" theme="dark"',
      blockFrom: 0,
      blockTo: initialDoc.length,
      headerFrom: 0,
      headerTo: initialDoc.indexOf('\n'),
      body: '说明',
      hasClosingFence: true,
      isComponentSyntax: false,
    })

    expect(inserter.extensionContext.value?.status).toBe('missing')
    expect(inserter.extensionContext.value?.extraAttrKeys).toEqual(['theme'])

    inserter.updateAttr('theme', 'light')
    expect(view.state.doc.toString()).toBe('::: ext use="unknown/widget" theme="light"\n说明\n:::')
  })
})
