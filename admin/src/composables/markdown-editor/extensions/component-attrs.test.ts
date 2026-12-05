import { CompletionContext } from '@codemirror/autocomplete'
import { markdown } from '@codemirror/lang-markdown'
import { EditorState } from '@codemirror/state'
import { describe, expect, it } from 'vitest'

import { createComponentAttributeSource } from './component-attrs'

import type { ExtensionRecord } from '@/features/extensions/model/types'

const extensions: ExtensionRecord[] = [
  {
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
  },
]

function complete(doc: string, list: readonly ExtensionRecord[] = extensions) {
  const state = EditorState.create({ doc, extensions: [markdown()] })
  const source = createComponentAttributeSource(() => list)
  return source(new CompletionContext(state, doc.length, true))
}

describe('component attribute completion for ::: ext', () => {
  it('suggests use="<extId>" for enabled block extensions before use is provided', () => {
    const res = complete('::: ext ')
    expect(res?.options.map((opt) => opt.label)).toEqual(['use="grtblog-demo/svelte-counter"'])
  })

  it('suggests remaining manifest.block.attrs after use is provided', () => {
    const res = complete('::: ext use="grtblog-demo/svelte-counter" initial="10" ')
    expect(res?.options.map((opt) => opt.label)).toEqual(['step'])
  })
})
