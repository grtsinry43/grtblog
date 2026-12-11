import { describe, expect, it } from 'vitest'

import {
  MAX_CONTENT_PAGE_EFFECTS,
  addPageEffect,
  clearInlineJs,
  countPresentationItems,
  movePageEffect,
  normalizePresentation,
  removePageEffect,
  updatePageEffectParam,
} from './presentation'

describe('presentation model helpers', () => {
  it('normalizes empty presentation to null and strips empty params/whitespace', () => {
    expect(normalizePresentation(null)).toBeNull()
    expect(normalizePresentation({ effects: [], inline: { css: '   ', js: '' } })).toBeNull()

    expect(
      normalizePresentation({
        effects: [
          { use: ' grtblog/drop-cap ', params: { variant: 'jade', empty: '' } },
          { use: 'grtblog/drop-cap' },
        ],
        inline: { css: '  :post p { line-height: 2; }  ', js: '   ' },
      }),
    ).toEqual({
      effects: [{ use: 'grtblog/drop-cap', params: { variant: 'jade' } }],
      inline: { css: ':post p { line-height: 2; }' },
    })
  })

  it('adds page effects with default params, deduplicates, and caps at 3', () => {
    let state = addPageEffect(null, 'grtblog/drop-cap', [
      { key: 'variant', label: '样式', defaultValue: 'jade' },
    ])
    expect(state.effects).toEqual([{ use: 'grtblog/drop-cap', params: { variant: 'jade' } }])

    // Duplicate ignored
    state = addPageEffect(state, 'grtblog/drop-cap')
    expect(state.effects?.length).toBe(1)

    state = addPageEffect(state, 'grtblog/letter')
    state = addPageEffect(state, 'grtblog/reveal')
    state = addPageEffect(state, 'grtblog/vertical-text')
    expect(state.effects?.length).toBe(MAX_CONTENT_PAGE_EFFECTS)
  })

  it('reorders, updates params, removes effects, and clears inline JS cleanly', () => {
    let state = addPageEffect(null, 'grtblog/drop-cap')
    state = addPageEffect(state, 'grtblog/letter')
    state = movePageEffect(state, 1, -1)
    expect(state.effects?.map((e) => e.use)).toEqual(['grtblog/letter', 'grtblog/drop-cap'])

    state = updatePageEffectParam(state, 0, 'paper', 'grid')
    expect(state.effects?.[0]?.params?.paper).toBe('grid')

    state = removePageEffect(state, 1)
    expect(state.effects?.map((e) => e.use)).toEqual(['grtblog/letter'])

    state.inline = { css: 'p { color: red; }', js: 'export default { mount() {} }' }
    expect(countPresentationItems(state)).toBe(3)

    const cleared = clearInlineJs(state)
    expect(cleared.inline?.js).toBe('')
    expect(cleared.inline?.css).toBe('p { color: red; }')
    expect(countPresentationItems(cleared)).toBe(2)
  })
})
