import { parseMarkdown } from 'svmarkdown';
import { describe, expect, it, vi } from 'vitest';
import type { ExtensionTheme } from '$shared/extensions';
import {
	markdownComponents,
	markdownParseOptions,
	safeMarkdownComponents,
	safeMarkdownParseOptions
} from '#lib/shared/markdown/svmarkdown.ts';
import { validateBlockModule } from './loader';
import {
	appendCacheBust,
	createHostSDKv1,
	isAllowedDevExtensionUrl,
	isSafeExtensionAssetUrl,
	isSafeExtensionUrl,
	resolveExtensionAssetUrl
} from './sdk';

describe('svmarkdown ::: ext parsing and UGC comment isolation', () => {
	it('parses ::: ext blocks with markdownParseOptions and maps to ExtensionBlock', () => {
		const md = [
			'Intro',
			'',
			'::: ext use="grtblog-demo/svelte-counter" initial="10" step="2"',
			'Body note',
			':::'
		].join('\n');

		const ast = parseMarkdown(md, markdownParseOptions);
		const comp = ast.children.find((n) => n.kind === 'component' && n.name === 'ext');
		expect(comp).toBeDefined();
		if (comp && comp.kind === 'component') {
			expect(comp.props.use).toBe('grtblog-demo/svelte-counter');
			// svmarkdown's defaultParseProps coerces numeric literals to numbers;
			// ExtensionBlock normalizes all attrs to strings per HostSDK contract.
			expect(String(comp.props.initial)).toBe('10');
			expect(String(comp.props.step)).toBe('2');
		}
		expect(markdownComponents.ext).toBeDefined();
	});

	it('isolates SafeMarkdownView (comments) from registering or rendering ext blocks', () => {
		const md = '::: ext use="grtblog-demo/svelte-counter"\nhello\n:::';
		const ast = parseMarkdown(md, safeMarkdownParseOptions);
		const comp = ast.children.find((n) => n.kind === 'component');
		expect(comp).toBeUndefined();
		expect(safeMarkdownComponents.ext).toBeUndefined();
	});
});

describe('extension URL safety and HostSDKv1', () => {
	it.each([
		['/ext/grtblog-demo/svelte-counter@' + 'a'.repeat(64) + '/entry.js', true],
		['/ext/grtblog-demo/svelte-counter@' + 'a'.repeat(64), true],
		['https://evil.example/entry.js', false],
		['//evil.example/ext/a/b/entry.js', false],
		['/uploads/entry.js', false],
		['/ext/../secret.js', false],
		['/ext/ns/pkg\\entry.js', false],
		['/ext/ns/pkg/entry.js\0', false]
	])('isSafeExtensionAssetUrl(%j) -> %s', (url, expected) => {
		expect(isSafeExtensionAssetUrl(url)).toBe(expected);
	});

	it('resolveExtensionAssetUrl joins dist-relative paths safely and blocks escapes', () => {
		const base = '/ext/grtblog-demo/svelte-counter@' + 'a'.repeat(64);
		expect(resolveExtensionAssetUrl(base, 'assets/icon.svg')).toBe(`${base}/assets/icon.svg`);
		expect(resolveExtensionAssetUrl(base, 'dist/assets/icon.svg')).toBe(`${base}/assets/icon.svg`);
		expect(() => resolveExtensionAssetUrl(base, '../secret.js')).toThrow();
		expect(() => resolveExtensionAssetUrl('https://evil.example/ext/a', 'entry.js')).toThrow();
	});

	it('allows localhost dev URLs only when allowDevOverride is enabled', () => {
		const localEntry = 'http://localhost:5174/dist/entry.js';
		const loopbackEntry = 'http://127.0.0.1:4173/dist/entry.js';
		const evilEntry = 'https://evil.example/dist/entry.js';
		const credLocal = 'http://user:pass@localhost:5174/dist/entry.js';

		expect(isAllowedDevExtensionUrl(localEntry)).toBe(true);
		expect(isAllowedDevExtensionUrl(loopbackEntry)).toBe(true);
		expect(isAllowedDevExtensionUrl(evilEntry)).toBe(false);
		expect(isAllowedDevExtensionUrl(credLocal)).toBe(false);

		expect(isSafeExtensionUrl(localEntry, false)).toBe(false);
		expect(isSafeExtensionUrl(localEntry, true)).toBe(true);
		expect(isSafeExtensionUrl(evilEntry, true)).toBe(false);

		expect(resolveExtensionAssetUrl('http://localhost:5174/dist', 'assets/icon.svg', true)).toBe(
			'http://localhost:5174/dist/assets/icon.svg'
		);
		expect(() =>
			resolveExtensionAssetUrl('http://localhost:5174/dist', '../secret.js', true)
		).toThrow();
		expect(appendCacheBust(localEntry, 3)).toBe('http://localhost:5174/dist/entry.js?_grt_dev=3');
	});

	it('createHostSDKv1 handles theme subscription, AbortSignal cleanup, and toast', () => {
		const controller = new AbortController();
		let currentTheme: ExtensionTheme = 'light';
		const listeners = new Set<(theme: ExtensionTheme) => void>();
		const toastSpy = vi.fn();

		const sdk = createHostSDKv1({
			extensionId: 'grtblog-demo/svelte-counter',
			assetBase: '/ext/grtblog-demo/svelte-counter@' + 'a'.repeat(64),
			signal: controller.signal,
			context: { contentType: 'article', contentId: 42, slug: 'hello', locale: 'zh-CN' },
			getTheme: () => currentTheme,
			subscribeTheme: (cb) => {
				listeners.add(cb);
				return () => listeners.delete(cb);
			},
			notifyToast: toastSpy
		});

		expect(sdk.apiVersion).toBe(1);
		expect(sdk.theme).toBe('light');
		expect(sdk.context.contentId).toBe(42);

		const themeUpdates: ExtensionTheme[] = [];
		sdk.onThemeChange((next) => themeUpdates.push(next));

		currentTheme = 'dark';
		for (const cb of listeners) cb('dark');
		expect(sdk.theme).toBe('dark');
		expect(themeUpdates).toEqual(['dark']);

		sdk.ui.toast('已更新', 'success');
		expect(toastSpy).toHaveBeenCalledWith('已更新', 'success');

		// Aborting signal unsubscribes theme listener automatically
		controller.abort();
		expect(listeners.size).toBe(0);
		expect(sdk.signal.aborted).toBe(true);
	});
});

describe('validateBlockModule runtime contract guard', () => {
	it('accepts valid v1 block module and rejects invalid exports', () => {
		const valid = validateBlockModule({
			default: {
				apiVersion: 1,
				kind: 'block',
				mount: () => {}
			}
		});
		expect(valid.kind).toBe('block');

		expect(() => validateBlockModule(null)).toThrow();
		expect(() =>
			validateBlockModule({ default: { apiVersion: 2, kind: 'block', mount: () => {} } })
		).toThrow();
		expect(() =>
			validateBlockModule({ default: { apiVersion: 1, kind: 'page-effect', mount: () => {} } })
		).toThrow();
		expect(() => validateBlockModule({ default: { apiVersion: 1, kind: 'block' } })).toThrow();
	});
});
