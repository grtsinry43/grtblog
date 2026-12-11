import { describe, expect, it, beforeEach } from 'vitest';
import { get } from 'svelte/store';
import type { ExtensionResolvedRef, PublicSiteEffectsResponse } from '$shared/extensions';
import {
	initSiteEffectMuteState,
	isWithinSchedule,
	matchesRoute,
	resolveActiveSiteEffect,
	setSiteEffectEligible,
	setSiteEffectsMuted,
	SITE_EFFECTS_MUTE_STORAGE_KEY,
	siteEffectState,
	toggleSiteEffectsMuted
} from './site-effect-matcher';

const festiveRef: ExtensionResolvedRef = {
	id: 'grtblog/festive',
	version: '1.0.0',
	kind: 'site-effect',
	isolation: 'light',
	entry: '/ext/grtblog/festive@sha256-aaa/entry.js',
	assetBase: '/ext/grtblog/festive@sha256-aaa',
	digest: 'sha256-aaa'
};

const mourningRef: ExtensionResolvedRef = {
	id: 'grtblog/mourning',
	version: '1.0.0',
	kind: 'site-effect',
	isolation: 'light',
	entry: '/ext/grtblog/mourning@sha256-bbb/entry.js',
	assetBase: '/ext/grtblog/mourning@sha256-bbb',
	digest: 'sha256-bbb'
};

const pageEffectRef: ExtensionResolvedRef = {
	id: 'grtblog/drop-cap',
	version: '1.0.0',
	kind: 'page-effect',
	isolation: 'light',
	entry: '/ext/grtblog/drop-cap@sha256-ccc/entry.js',
	assetBase: '/ext/grtblog/drop-cap@sha256-ccc',
	digest: 'sha256-ccc'
};

describe('isWithinSchedule', () => {
	it('returns true for undefined or always', () => {
		expect(isWithinSchedule(undefined, new Date(2026, 5, 15))).toBe(true);
		expect(isWithinSchedule({ type: 'always' }, new Date(2026, 5, 15))).toBe(true);
	});

	it('handles YYYY-MM-DD ranges inclusively', () => {
		const sched = { type: 'range' as const, start: '2026-12-20', end: '2026-12-26' };
		expect(isWithinSchedule(sched, new Date(2026, 11, 19))).toBe(false);
		expect(isWithinSchedule(sched, new Date(2026, 11, 20))).toBe(true);
		expect(isWithinSchedule(sched, new Date(2026, 11, 25))).toBe(true);
		expect(isWithinSchedule(sched, new Date(2026, 11, 26))).toBe(true);
		expect(isWithinSchedule(sched, new Date(2026, 11, 27))).toBe(false);
	});

	it('handles MM-DD same-year ranges', () => {
		const sched = { type: 'range' as const, start: '04-04', end: '04-06' };
		expect(isWithinSchedule(sched, new Date(2026, 3, 3))).toBe(false);
		expect(isWithinSchedule(sched, new Date(2026, 3, 4))).toBe(true);
		expect(isWithinSchedule(sched, new Date(2026, 3, 6))).toBe(true);
		expect(isWithinSchedule(sched, new Date(2026, 3, 7))).toBe(false);
	});

	it('handles MM-DD cross-year ranges (e.g. 12-20 to 01-15)', () => {
		const sched = { type: 'range' as const, start: '12-20', end: '01-15' };
		expect(isWithinSchedule(sched, new Date(2026, 11, 19))).toBe(false);
		expect(isWithinSchedule(sched, new Date(2026, 11, 20))).toBe(true);
		expect(isWithinSchedule(sched, new Date(2026, 11, 31))).toBe(true);
		expect(isWithinSchedule(sched, new Date(2027, 0, 1))).toBe(true);
		expect(isWithinSchedule(sched, new Date(2027, 0, 15))).toBe(true);
		expect(isWithinSchedule(sched, new Date(2027, 0, 16))).toBe(false);
		expect(isWithinSchedule(sched, new Date(2026, 6, 1))).toBe(false);
	});

	it('returns false on missing or mismatched range formats', () => {
		expect(isWithinSchedule({ type: 'range', start: '', end: '12-25' })).toBe(false);
		expect(isWithinSchedule({ type: 'range', start: '2026-12-20', end: '12-25' })).toBe(false);
	});
});

describe('matchesRoute', () => {
	it('matches wildcard and empty routes', () => {
		expect(matchesRoute(undefined, '/posts/hello')).toBe(true);
		expect(matchesRoute([], '/posts/hello')).toBe(true);
		expect(matchesRoute(['*'], '/anything/here')).toBe(true);
		expect(matchesRoute(['/*'], '/anything/here')).toBe(true);
	});

	it('matches exact routes with trailing slash normalization', () => {
		expect(matchesRoute(['/'], '/')).toBe(true);
		expect(matchesRoute(['/'], '/posts')).toBe(false);
		expect(matchesRoute(['/about'], '/about/')).toBe(true);
		expect(matchesRoute(['/about'], '/about?ref=nav')).toBe(true);
	});

	it('matches prefix wildcards without false prefix collisions', () => {
		expect(matchesRoute(['/posts/*'], '/posts')).toBe(true);
		expect(matchesRoute(['/posts/*'], '/posts/hello-world')).toBe(true);
		expect(matchesRoute(['/posts/*'], '/posts-archive')).toBe(false);
		expect(matchesRoute(['/moments/*', '/about'], '/about')).toBe(true);
	});
});

describe('resolveActiveSiteEffect', () => {
	it('returns null when disabled or empty', () => {
		expect(resolveActiveSiteEffect(null, '/')).toBeNull();
		expect(
			resolveActiveSiteEffect({ enabled: false, rules: [], extensions: [festiveRef] }, '/')
		).toBeNull();
	});

	it('returns first matching enabled site-effect rule by priority', () => {
		const resp: PublicSiteEffectsResponse = {
			enabled: true,
			rules: [
				{
					use: 'grtblog/mourning',
					enabled: true,
					schedule: { type: 'range', start: '04-04', end: '04-04' },
					routes: ['*']
				},
				{
					use: 'grtblog/festive',
					enabled: true,
					params: { mode: 'snow' },
					schedule: { type: 'always' },
					routes: ['/', '/posts/*']
				}
			],
			extensions: [festiveRef, mourningRef, pageEffectRef]
		};

		// On Apr 4, mourning wins over festive
		const onApr4 = resolveActiveSiteEffect(resp, '/', new Date(2026, 3, 4));
		expect(onApr4?.ref.id).toBe('grtblog/mourning');

		// On Dec 25 at /posts/hi, festive wins
		const onDec25 = resolveActiveSiteEffect(resp, '/posts/hi', new Date(2026, 11, 25));
		expect(onDec25?.ref.id).toBe('grtblog/festive');
		expect(onDec25?.rule.params?.mode).toBe('snow');

		// On Dec 25 at /moments, neither matches
		const onMoments = resolveActiveSiteEffect(resp, '/moments', new Date(2026, 11, 25));
		expect(onMoments).toBeNull();
	});

	it('ignores disabled rules and non-site-effect extensions', () => {
		const resp: PublicSiteEffectsResponse = {
			enabled: true,
			rules: [
				{ use: 'grtblog/drop-cap', enabled: true, routes: ['*'] },
				{ use: 'grtblog/festive', enabled: false, routes: ['*'] }
			],
			extensions: [pageEffectRef, festiveRef]
		};
		expect(resolveActiveSiteEffect(resp, '/')).toBeNull();
	});
});

describe('siteEffectState mute toggle', () => {
	const storeMap = new Map<string, string>();
	const mockStorage = {
		getItem: (key: string) => storeMap.get(key) ?? null,
		setItem: (key: string, val: string) => {
			storeMap.set(key, val);
		},
		removeItem: (key: string) => {
			storeMap.delete(key);
		}
	};

	beforeEach(() => {
		storeMap.clear();
		Object.defineProperty(globalThis, 'window', {
			value: { localStorage: mockStorage },
			configurable: true,
			writable: true
		});
		setSiteEffectsMuted(false);
		setSiteEffectEligible(false);
	});

	it('persists mute state in localStorage and toggles reactively', () => {
		setSiteEffectEligible(true);
		expect(get(siteEffectState)).toEqual({ hasEligibleEffect: true, muted: false });

		toggleSiteEffectsMuted();
		expect(get(siteEffectState).muted).toBe(true);
		expect(storeMap.get(SITE_EFFECTS_MUTE_STORAGE_KEY)).toBe('1');

		// Re-initializing from storage preserves mute
		siteEffectState.set({ hasEligibleEffect: false, muted: false });
		initSiteEffectMuteState();
		expect(get(siteEffectState).muted).toBe(true);

		toggleSiteEffectsMuted();
		expect(get(siteEffectState).muted).toBe(false);
		expect(storeMap.has(SITE_EFFECTS_MUTE_STORAGE_KEY)).toBe(false);
	});
});
