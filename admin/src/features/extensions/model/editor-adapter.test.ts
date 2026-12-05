import { describe, expect, it } from 'vitest'

import {
  buildExtensionInsertTemplate,
  buildExtensionSlashItems,
  getEnabledBlockExtensions,
  resolveExtensionBlockContext,
} from './editor-adapter'

import type { ExtensionRecord } from './types'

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
    commitSha: 'abc1234567890',
    filesDigest: 'sha256:1111',
    manifest: {
      schemaVersion: 1,
      name: 'svelte-counter',
      version: '0.1.0',
      kind: 'block',
      displayName: 'Svelte Interactive Counter',
      description: 'Interactive counter widget',
      engine: { sdk: 1 },
      entry: 'dist/entry.js',
      style: 'dist/style.css',
      isolation: 'shadow',
      block: {
        label: 'Svelte 计数器',
        attrs: [
          { key: 'initial', label: '初始值', defaultValue: '0', inputType: 'number' },
          { key: 'label', label: '标题', defaultValue: '互动计数器' },
        ],
        body: { label: '说明文本', placeholder: '可选说明' },
        insertTemplate: '::: ext use="grtblog-demo/svelte-counter" initial="0"\n点击计数。\n:::',
      },
    },
    lockfile: {
      schemaVersion: 1,
      algorithm: 'sha256',
      files: {},
    },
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

describe('extension editor adapter', () => {
  it('filters only enabled block extensions', () => {
    const items = [
      makeExtension({ id: 1, enabled: true, kind: 'block' }),
      makeExtension({ id: 2, extId: 'demo/disabled', enabled: false, kind: 'block' }),
      makeExtension({ id: 3, extId: 'demo/effect', enabled: true, kind: 'page-effect' }),
    ]

    const result = getEnabledBlockExtensions(items)
    expect(result).toHaveLength(1)
    expect(result[0]?.extId).toBe('grtblog-demo/svelte-counter')
  })

  it('uses explicit insertTemplate or synthesizes fallback template with use and defaults', () => {
    const withTemplate = makeExtension()
    expect(buildExtensionInsertTemplate(withTemplate)).toBe(
      '::: ext use="grtblog-demo/svelte-counter" initial="0"\n点击计数。\n:::',
    )

    const withoutTemplate = makeExtension({
      manifest: {
        ...withTemplate.manifest,
        block: {
          label: '无模板扩展',
          attrs: [
            { key: 'use', label: '冗余字段', defaultValue: 'should-ignore' },
            { key: 'title', label: '标题', defaultValue: 'Hello' },
          ],
          insertTemplate: '   ',
        },
      },
    })
    expect(buildExtensionInsertTemplate(withoutTemplate)).toBe(
      '::: ext use="grtblog-demo/svelte-counter" title="Hello"\n\n:::',
    )
  })

  it('builds searchable slash items for enabled block extensions', () => {
    const items = buildExtensionSlashItems([makeExtension()])
    expect(items).toEqual([
      {
        extId: 'grtblog-demo/svelte-counter',
        label: 'Svelte 计数器',
        detail: '扩展 · Interactive counter widget',
        searchText:
          'svelte 计数器 svelte interactive counter grtblog-demo/svelte-counter svelte-counter interactive counter widget',
        insertTemplate: '::: ext use="grtblog-demo/svelte-counter" initial="0"\n点击计数。\n:::',
      },
    ])

    const withoutDesc = makeExtension({
      manifest: {
        ...makeExtension().manifest,
        description: undefined,
      },
    })
    expect(buildExtensionSlashItems([withoutDesc])[0]?.detail).toBe('扩展组件')
  })

  it('resolves enabled, disabled, and missing extension contexts without exposing use in extraAttrKeys', () => {
    const enabled = makeExtension()
    const ctxEnabled = resolveExtensionBlockContext('grtblog-demo/svelte-counter', [enabled], {
      use: 'grtblog-demo/svelte-counter',
      initial: '5',
      customFlag: 'yes',
    })
    expect(ctxEnabled.status).toBe('enabled')
    expect(ctxEnabled.meta.attrs.map((a) => a.key)).toEqual(['initial', 'label'])
    expect(ctxEnabled.extraAttrKeys).toEqual(['customFlag'])

    const disabled = makeExtension({ enabled: false })
    const ctxDisabled = resolveExtensionBlockContext('grtblog-demo/svelte-counter', [disabled], {
      use: 'grtblog-demo/svelte-counter',
    })
    expect(ctxDisabled.status).toBe('disabled')
    expect(ctxDisabled.extension?.id).toBe(1)

    const ctxMissing = resolveExtensionBlockContext('missing/ext', [enabled], {
      use: 'missing/ext',
      foo: 'bar',
    })
    expect(ctxMissing.status).toBe('missing')
    expect(ctxMissing.extension).toBeNull()
    expect(ctxMissing.meta.label).toBe('missing/ext')
    expect(ctxMissing.extraAttrKeys).toEqual(['foo'])
    expect(ctxMissing.meta.body?.label).toBe('内容')
  })
})
