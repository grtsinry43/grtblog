import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
	buildScopedInlineCss,
	EFFECT_CIRCUIT_BREAKER_THRESHOLD,
	getFailureCount,
	hasPresentation,
	isCircuitBroken,
	isEffectsDisabledByUrl,
	recordEffectFailure,
	recordEffectSuccess,
	withTimeout
} from './effect-runtime';
import { validatePageEffectModule, validateSiteEffectModule } from './loader';

describe('effect-runtime', () => {
	const store = new Map<string, string>();

	beforeEach(() => {
		store.clear();
		vi.stubGlobal('window', {
			location: { search: '' },
			sessionStorage: {
				getItem: (k: string) => store.get(k) ?? null,
				setItem: (k: string, v: string) => {
					store.set(k, v);
				},
				removeItem: (k: string) => {
					store.delete(k);
				}
			}
		});
	});

	it('detects non-empty content presentations accurately', () => {
		expect(hasPresentation(null)).toBe(false);
		expect(hasPresentation({})).toBe(false);
		expect(hasPresentation({ effects: [], inline: { css: '   ', js: '' } })).toBe(false);
		expect(hasPresentation({ effects: [{ use: 'grtblog/drop-cap' }] })).toBe(true);
		expect(hasPresentation({ inline: { css: 'p { color: red; }' } })).toBe(true);
		expect(hasPresentation({ inline: { js: 'export default { mount() {} }' } })).toBe(true);
	});

	it('honors ?ext=off emergency kill switch', () => {
		expect(isEffectsDisabledByUrl('')).toBe(false);
		expect(isEffectsDisabledByUrl('?foo=1')).toBe(false);
		expect(isEffectsDisabledByUrl('?ext=off')).toBe(true);
		expect(isEffectsDisabledByUrl('?foo=1&ext=0')).toBe(true);
		expect(isEffectsDisabledByUrl('?ext=false')).toBe(true);
	});

	it('trips and resets session circuit breaker after consecutive failures', () => {
		const id = 'grtblog/broken-effect';
		expect(isCircuitBroken(id)).toBe(false);
		expect(getFailureCount(id)).toBe(0);

		for (let i = 1; i < EFFECT_CIRCUIT_BREAKER_THRESHOLD; i++) {
			recordEffectFailure(id);
			expect(isCircuitBroken(id)).toBe(false);
		}
		recordEffectFailure(id);
		expect(isCircuitBroken(id)).toBe(true);

		recordEffectSuccess(id);
		expect(isCircuitBroken(id)).toBe(false);
		expect(getFailureCount(id)).toBe(0);
	});

	it('rejects promises that exceed timeout', async () => {
		const never = new Promise<string>(() => {});
		await expect(withTimeout(never, 20, 'slow-effect')).rejects.toThrow(
			'slow-effect timed out after 20ms'
		);
		await expect(withTimeout(Promise.resolve('ok'), 50)).resolves.toBe('ok');
	});

	it('wraps inline CSS in native @scope and normalizes :post alias', () => {
		expect(buildScopedInlineCss('   ', 'post-1')).toBe('');
		const out = buildScopedInlineCss(':post p { line-height: 2; }', 'post-42');
		expect(out).toBe('@scope ([data-content-scope="post-42"]) {\n:scope p { line-height: 2; }\n}');
	});

	it('validates page-effect and site-effect module contracts strictly', () => {
		const pageMod = validatePageEffectModule({
			default: { apiVersion: 1, kind: 'page-effect', mount: () => {} }
		});
		expect(pageMod.kind).toBe('page-effect');

		const siteMod = validateSiteEffectModule({
			apiVersion: 1,
			kind: 'site-effect',
			mount: () => {}
		});
		expect(siteMod.kind).toBe('site-effect');

		expect(() =>
			validatePageEffectModule({ apiVersion: 1, kind: 'block', mount: () => {} })
		).toThrow('Unexpected extension kind');
	});
});
