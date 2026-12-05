import { beforeEach, describe, expect, it } from 'vitest'

import {
  deriveDevAssetBase,
  isValidLocalDevUrl,
  resetExtensionDevOverridesForTest,
  useExtensionDevOverrides,
} from './use-extension-dev-overrides'

describe('extension dev overrides store', () => {
  beforeEach(() => {
    resetExtensionDevOverridesForTest()
  })

  it('validates localhost / loopback dev URLs and rejects remote URLs or credentials', () => {
    expect(isValidLocalDevUrl('http://localhost:5174/dist/entry.js')).toBe(true)
    expect(isValidLocalDevUrl('https://127.0.0.1:4173/entry.js')).toBe(true)
    expect(isValidLocalDevUrl('http://[::1]:5174/entry.js')).toBe(true)
    expect(isValidLocalDevUrl('https://example.com/entry.js')).toBe(false)
    expect(isValidLocalDevUrl('http://user:pass@localhost:5174/entry.js')).toBe(false)
    expect(isValidLocalDevUrl('not-a-url')).toBe(false)

    expect(deriveDevAssetBase('http://localhost:5174/dist/entry.js')).toBe(
      'http://localhost:5174/dist',
    )
  })

  it('upserts, toggles, converts to ExtensionResolvedRef, and bumps reload nonce', () => {
    const store = useExtensionDevOverrides()

    store.upsertOverride({
      extId: 'grtblog-demo/svelte-counter',
      entryUrl: 'http://localhost:5174/dist/entry.js',
      styleUrl: 'http://localhost:5174/dist/style.css',
      isolation: 'shadow',
    })

    expect(store.overrides.value).toHaveLength(1)
    expect(store.devReloadNonce.value).toBe(1)

    const refs = store.getActiveDevOverrideRefs()
    expect(refs).toEqual([
      {
        id: 'grtblog-demo/svelte-counter',
        version: '0.0.0-dev',
        kind: 'block',
        isolation: 'shadow',
        entry: 'http://localhost:5174/dist/entry.js',
        style: 'http://localhost:5174/dist/style.css',
        assetBase: 'http://localhost:5174/dist',
        digest: 'dev',
      },
    ])

    store.toggleOverride('grtblog-demo/svelte-counter', false)
    expect(store.getActiveDevOverrideRefs()).toEqual([])
    expect(store.devReloadNonce.value).toBe(2)

    store.removeOverride('grtblog-demo/svelte-counter')
    expect(store.overrides.value).toHaveLength(0)
  })

  it('rejects invalid extension ids or non-localhost URLs', () => {
    const store = useExtensionDevOverrides()

    expect(() =>
      store.upsertOverride({
        extId: 'Invalid/ID',
        entryUrl: 'http://localhost:5174/entry.js',
      }),
    ).toThrow()

    expect(() =>
      store.upsertOverride({
        extId: 'grtblog-demo/svelte-counter',
        entryUrl: 'https://cdn.example.com/entry.js',
      }),
    ).toThrow()
  })
})
