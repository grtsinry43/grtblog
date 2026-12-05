import { createHash } from 'node:crypto';
import {
	mkdirSync,
	mkdtempSync,
	readdirSync,
	readFileSync,
	rmSync,
	statSync,
	writeFileSync
} from 'node:fs';
import { tmpdir } from 'node:os';
import { join, relative } from 'node:path';
import { describe, expect, it } from 'vitest';
import {
	defineBlock,
	definePageEffect,
	defineSiteEffect,
	EXTENSION_LIMITS,
	formatExtensionId,
	isAllowedAssetFile,
	isSafeRelativePosixPath,
	validateExtensionManifest,
	validateExtensionPackage,
	validateLockfile,
	validateRepoManifest,
	type ActualFileStat,
	type ExtensionRepoManifest
} from '$shared/extensions';

const VALID_SHA256 = 'a'.repeat(64);
const ALT_SHA256 = 'b'.repeat(64);

const makeValidRepo = () => ({
	schemaVersion: 1,
	namespace: 'grtblog-demo',
	repository: 'https://github.com/grtsinry43/grtblog',
	extensions: [{ name: 'fancy-chart', path: 'packages/fancy-chart' }]
});

const makeValidBlockManifest = () => ({
	schemaVersion: 1,
	name: 'fancy-chart',
	version: '1.2.0',
	kind: 'block',
	displayName: 'Fancy Chart',
	description: 'Interactive chart block',
	author: 'grtsinry43',
	license: 'MIT',
	engine: { grtblog: '>=2.4.0', sdk: 1 },
	entry: 'dist/entry.js',
	style: 'dist/style.css',
	isolation: 'shadow',
	permissions: ['network'],
	block: {
		label: 'Fancy Chart',
		attrs: [{ key: 'height', label: '高度', defaultValue: '320px', inputType: 'text' }],
		body: { label: 'JSON 数据', placeholder: '{}' },
		insertTemplate: '::: ext use="grtblog-demo/fancy-chart" height="320px"\n{}\n:::',
		reserveHeight: '320px',
		fallbackText: '[Chart]'
	}
});

const makeValidLockfile = () => ({
	schemaVersion: 1,
	algorithm: 'sha256',
	files: {
		'dist/entry.js': { sha256: VALID_SHA256, size: 1024 },
		'dist/style.css': { sha256: ALT_SHA256, size: 256 }
	}
});

describe('path and asset safety helpers', () => {
	it.each([
		['dist/entry.js', 'dist/', true],
		['dist/assets/logo.svg', 'dist/', true],
		['packages/svelte-counter', undefined, true],
		['', undefined, false],
		['/etc/passwd', undefined, false],
		['dist/', 'dist/', false],
		['dist', 'dist/', false],
		['dist/../secret.js', 'dist/', false],
		['../escape.js', undefined, false],
		['dist/./entry.js', 'dist/', false],
		['dist//entry.js', 'dist/', false],
		['dist\\entry.js', 'dist/', false],
		['dist/entry.js\0', 'dist/', false],
		['src/entry.js', 'dist/', false]
	])('isSafeRelativePosixPath(%j, %j) -> %s', (input, prefix, expected) => {
		expect(isSafeRelativePosixPath(input, prefix ? { mustStartWith: prefix } : undefined)).toBe(
			expected
		);
	});

	it.each([
		['dist/entry.js', true],
		['dist/chunk.mjs', true],
		['dist/style.css', true],
		['dist/data.json', true],
		['dist/icon.svg', true],
		['dist/font.woff2', true],
		['dist/core.wasm', true],
		['dist/index.html', false],
		['dist/page.htm', false],
		['dist/install.sh', false],
		['dist/source.ts', false],
		['dist/../evil.js', false]
	])('isAllowedAssetFile(%j) -> %s', (input, expected) => {
		expect(isAllowedAssetFile(input)).toBe(expected);
	});

	it('formats namespaced extension id', () => {
		expect(formatExtensionId('grtblog-demo', 'svelte-counter')).toBe('grtblog-demo/svelte-counter');
	});
});

describe('validateRepoManifest', () => {
	it('accepts a valid repository manifest', () => {
		const res = validateRepoManifest(makeValidRepo());
		expect(res.ok).toBe(true);
	});

	it.each([
		['wrong schemaVersion', { ...makeValidRepo(), schemaVersion: 2 }, 'invalid_schema_version'],
		['uppercase namespace', { ...makeValidRepo(), namespace: 'GrtBlog' }, 'invalid_namespace'],
		['short namespace', { ...makeValidRepo(), namespace: 'a' }, 'invalid_namespace'],
		['oversized namespace', { ...makeValidRepo(), namespace: 'a'.repeat(33) }, 'invalid_namespace'],
		['empty extensions', { ...makeValidRepo(), extensions: [] }, 'invalid_extensions'],
		[
			'duplicate extension name',
			{
				...makeValidRepo(),
				extensions: [
					{ name: 'same-ext', path: 'packages/a' },
					{ name: 'same-ext', path: 'packages/b' }
				]
			},
			'duplicate_name'
		],
		[
			'duplicate extension path',
			{
				...makeValidRepo(),
				extensions: [
					{ name: 'ext-a', path: 'packages/same' },
					{ name: 'ext-b', path: 'packages/same' }
				]
			},
			'duplicate_path'
		],
		[
			'path traversal in extension path',
			{
				...makeValidRepo(),
				extensions: [{ name: 'ext-a', path: '../outside' }]
			},
			'unsafe_path'
		]
	])('rejects %s', (_label, payload, expectedCode) => {
		const res = validateRepoManifest(payload);
		expect(res.ok).toBe(false);
		if (!res.ok) {
			expect(res.errors.some((err) => err.code === expectedCode)).toBe(true);
		}
	});
});

describe('validateExtensionManifest', () => {
	it('accepts valid manifests across all three kinds', () => {
		expect(validateExtensionManifest(makeValidBlockManifest(), 'fancy-chart').ok).toBe(true);

		const pageEffect = {
			schemaVersion: 1,
			name: 'paper-texture',
			version: '0.2.0-beta.1',
			kind: 'page-effect',
			displayName: 'Paper Texture',
			engine: { sdk: 1 },
			entry: 'dist/entry.mjs',
			isolation: 'light',
			params: [{ key: 'intensity', label: '强度', defaultValue: '0.5', inputType: 'number' }]
		};
		expect(validateExtensionManifest(pageEffect, 'paper-texture').ok).toBe(true);

		const siteEffect = {
			schemaVersion: 1,
			name: 'winter-snow',
			version: '1.0.0',
			kind: 'site-effect',
			displayName: 'Winter Snow',
			engine: { sdk: 1 },
			entry: 'dist/entry.js',
			style: 'dist/style.css'
		};
		expect(validateExtensionManifest(siteEffect, 'winter-snow').ok).toBe(true);
	});

	it.each([
		['name mismatch', makeValidBlockManifest(), 'other-name', 'name_mismatch'],
		[
			'invalid semver',
			{ ...makeValidBlockManifest(), version: 'v1.0' },
			undefined,
			'invalid_version'
		],
		['unknown kind', { ...makeValidBlockManifest(), kind: 'theme' }, undefined, 'invalid_kind'],
		[
			'unsupported sdk',
			{ ...makeValidBlockManifest(), engine: { sdk: 2 } },
			undefined,
			'unsupported_sdk'
		],
		[
			'entry outside dist/',
			{ ...makeValidBlockManifest(), entry: 'src/index.js' },
			undefined,
			'invalid_entry'
		],
		[
			'entry with wrong extension',
			{ ...makeValidBlockManifest(), entry: 'dist/entry.html' },
			undefined,
			'invalid_entry'
		],
		[
			'style with wrong extension',
			{ ...makeValidBlockManifest(), style: 'dist/style.js' },
			undefined,
			'invalid_style'
		],
		[
			'page-effect requesting shadow isolation',
			{
				schemaVersion: 1,
				name: 'paper-texture',
				version: '1.0.0',
				kind: 'page-effect',
				displayName: 'Paper',
				engine: { sdk: 1 },
				entry: 'dist/entry.js',
				isolation: 'shadow'
			},
			undefined,
			'invalid_isolation_for_kind'
		],
		[
			'unknown permission',
			{ ...makeValidBlockManifest(), permissions: ['filesystem'] },
			undefined,
			'invalid_permission'
		],
		[
			'duplicate permission',
			{ ...makeValidBlockManifest(), permissions: ['network', 'network'] },
			undefined,
			'duplicate_permission'
		],
		[
			'missing block metadata for block kind',
			{ ...makeValidBlockManifest(), block: undefined },
			undefined,
			'missing_block_meta'
		],
		[
			'unexpected block metadata for site-effect',
			{
				schemaVersion: 1,
				name: 'winter-snow',
				version: '1.0.0',
				kind: 'site-effect',
				displayName: 'Snow',
				engine: { sdk: 1 },
				entry: 'dist/entry.js',
				block: makeValidBlockManifest().block
			},
			undefined,
			'unexpected_block_meta'
		],
		[
			'invalid attr inputType',
			{
				...makeValidBlockManifest(),
				block: {
					...makeValidBlockManifest().block,
					attrs: [{ key: 'mode', label: '模式', inputType: 'select' }]
				}
			},
			undefined,
			'invalid_enum'
		]
	])('rejects %s', (_label, manifest, expectedName, expectedCode) => {
		const res = validateExtensionManifest(manifest, expectedName);
		expect(res.ok).toBe(false);
		if (!res.ok) {
			expect(res.errors.some((err) => err.code === expectedCode)).toBe(true);
		}
	});
});

describe('validateLockfile', () => {
	it('accepts a valid lockfile', () => {
		expect(validateLockfile(makeValidLockfile()).ok).toBe(true);
	});

	it('rejects empty files map', () => {
		const res = validateLockfile({ schemaVersion: 1, algorithm: 'sha256', files: {} });
		expect(res.ok).toBe(false);
		if (!res.ok) {
			expect(res.errors.some((err) => err.code === 'empty_files')).toBe(true);
		}
	});

	it('rejects disallowed file extensions and unsafe paths', () => {
		const res = validateLockfile({
			schemaVersion: 1,
			algorithm: 'sha256',
			files: {
				'dist/evil.html': { sha256: VALID_SHA256, size: 10 },
				'dist/../escape.js': { sha256: VALID_SHA256, size: 10 }
			}
		});
		expect(res.ok).toBe(false);
		if (!res.ok) {
			const codes = res.errors.map((err) => err.code);
			expect(codes).toContain('disallowed_extension');
			expect(codes).toContain('unsafe_path');
		}
	});

	it('rejects file counts and sizes exceeding safety limits', () => {
		const tooMany: Record<string, { sha256: string; size: number }> = {};
		for (let i = 0; i <= EXTENSION_LIMITS.maxFileCount; i++) {
			tooMany[`dist/f${i}.js`] = { sha256: VALID_SHA256, size: 1 };
		}
		const countRes = validateLockfile({ schemaVersion: 1, algorithm: 'sha256', files: tooMany });
		expect(countRes.ok).toBe(false);
		if (!countRes.ok) {
			expect(countRes.errors.some((err) => err.code === 'too_many_files')).toBe(true);
		}

		const singleTooBig = validateLockfile({
			schemaVersion: 1,
			algorithm: 'sha256',
			files: {
				'dist/huge.js': { sha256: VALID_SHA256, size: EXTENSION_LIMITS.maxSingleFileBytes + 1 }
			}
		});
		expect(singleTooBig.ok).toBe(false);
		if (!singleTooBig.ok) {
			expect(singleTooBig.errors.some((err) => err.code === 'file_too_large')).toBe(true);
		}

		const totalTooBig = validateLockfile({
			schemaVersion: 1,
			algorithm: 'sha256',
			files: {
				'dist/a.js': { sha256: VALID_SHA256, size: EXTENSION_LIMITS.maxSingleFileBytes },
				'dist/b.js': { sha256: VALID_SHA256, size: EXTENSION_LIMITS.maxSingleFileBytes },
				'dist/c.js': { sha256: VALID_SHA256, size: 1 }
			}
		});
		expect(totalTooBig.ok).toBe(false);
		if (!totalTooBig.ok) {
			expect(totalTooBig.errors.some((err) => err.code === 'extension_too_large')).toBe(true);
		}
	});
});

describe('validateExtensionPackage cross-checks', () => {
	const actualFiles: Record<string, ActualFileStat> = {
		'dist/entry.js': { sha256: VALID_SHA256, size: 1024 },
		'dist/style.css': { sha256: ALT_SHA256, size: 256 }
	};

	it('accepts consistent repo, manifest, lockfile, and actual files', () => {
		const res = validateExtensionPackage({
			repoManifest: makeValidRepo(),
			extensionName: 'fancy-chart',
			extensionManifest: makeValidBlockManifest(),
			lockfile: makeValidLockfile(),
			actualFiles
		});
		expect(res.ok).toBe(true);
	});

	it('rejects tampered sha256, mismatched size, missing file, and unrecorded extra file', () => {
		const tamperedRes = validateExtensionPackage({
			repoManifest: makeValidRepo(),
			extensionName: 'fancy-chart',
			extensionManifest: makeValidBlockManifest(),
			lockfile: makeValidLockfile(),
			actualFiles: {
				'dist/entry.js': { sha256: 'c'.repeat(64), size: 999 },
				'dist/extra.js': { sha256: VALID_SHA256, size: 12 }
			}
		});
		expect(tamperedRes.ok).toBe(false);
		if (!tamperedRes.ok) {
			const codes = tamperedRes.errors.map((err) => err.code);
			expect(codes).toContain('sha256_mismatch');
			expect(codes).toContain('size_mismatch');
			expect(codes).toContain('missing_actual_file');
			expect(codes).toContain('unrecorded_file');
		}
	});

	it('rejects when entry or style is missing from lockfile', () => {
		const res = validateExtensionPackage({
			repoManifest: makeValidRepo(),
			extensionName: 'fancy-chart',
			extensionManifest: makeValidBlockManifest(),
			lockfile: {
				schemaVersion: 1,
				algorithm: 'sha256',
				files: { 'dist/other.js': { sha256: VALID_SHA256, size: 10 } }
			}
		});
		expect(res.ok).toBe(false);
		if (!res.ok) {
			const codes = res.errors.map((err) => err.code);
			expect(codes).toContain('entry_missing_from_lockfile');
			expect(codes).toContain('style_missing_from_lockfile');
		}
	});
});

describe('runtime definition helpers', () => {
	it('attaches apiVersion and kind tags cleanly', () => {
		const block = defineBlock({ mount: () => {} });
		const pageEffect = definePageEffect({ mount: () => {} });
		const siteEffect = defineSiteEffect({ mount: () => {} });
		expect(block.apiVersion).toBe(1);
		expect(block.kind).toBe('block');
		expect(pageEffect.kind).toBe('page-effect');
		expect(siteEffect.kind).toBe('site-effect');
	});
});

describe('temp multi-package extension fixture integration verification', () => {
	const collectActualDistFiles = (pkgDir: string): Record<string, ActualFileStat> => {
		const distDir = join(pkgDir, 'dist');
		const out: Record<string, ActualFileStat> = {};
		const walk = (dir: string) => {
			for (const entry of readdirSync(dir, { withFileTypes: true })) {
				const fullPath = join(dir, entry.name);
				if (entry.isDirectory()) {
					walk(fullPath);
				} else if (entry.isFile()) {
					const relPosix = relative(pkgDir, fullPath).split('\\').join('/');
					const buf = readFileSync(fullPath);
					const st = statSync(fullPath);
					out[relPosix] = {
						sha256: createHash('sha256').update(buf).digest('hex'),
						size: st.size
					};
				}
			}
		};
		walk(distDir);
		return out;
	};

	it('validates built packages in a temp repository against disk artifacts', () => {
		const repoRoot = mkdtempSync(join(tmpdir(), 'grtblog-ext-fixture-'));
		try {
			const repoRaw = {
				schemaVersion: 1,
				namespace: 'grtblog-demo',
				repository: 'https://github.com/grtsinry43/grtblog-extensions-demo',
				extensions: [{ name: 'svelte-counter', path: 'packages/svelte-counter' }]
			};
			writeFileSync(join(repoRoot, 'grtblog-extensions.json'), JSON.stringify(repoRaw, null, 2));

			const pkgDir = join(repoRoot, 'packages/svelte-counter');
			const distDir = join(pkgDir, 'dist');
			mkdirSync(distDir, { recursive: true });

			const manifestRaw = {
				schemaVersion: 1,
				name: 'svelte-counter',
				version: '0.1.0',
				kind: 'block',
				displayName: 'Svelte Interactive Counter',
				description: 'Self-contained counter block widget',
				engine: { sdk: 1 },
				entry: 'dist/entry.js',
				style: 'dist/style.css',
				isolation: 'shadow',
				block: {
					label: 'Svelte 计数器',
					attrs: [{ key: 'initial', label: '初始值', defaultValue: '0', inputType: 'number' }],
					insertTemplate: '::: ext use="grtblog-demo/svelte-counter" initial="0"\n\n:::'
				}
			};
			writeFileSync(join(pkgDir, 'extension.json'), JSON.stringify(manifestRaw, null, 2));

			const entryContent =
				'const mod = { apiVersion: 1, kind: "block", mount(target) { target.textContent = "ok"; return () => {}; } };\nexport { mod as default };\n';
			const styleContent = '.counter { display: inline-flex; }\n';
			writeFileSync(join(distDir, 'entry.js'), entryContent);
			writeFileSync(join(distDir, 'style.css'), styleContent);

			const lockFiles: Record<string, { sha256: string; size: number }> = {
				'dist/entry.js': {
					sha256: createHash('sha256').update(entryContent).digest('hex'),
					size: Buffer.byteLength(entryContent)
				},
				'dist/style.css': {
					sha256: createHash('sha256').update(styleContent).digest('hex'),
					size: Buffer.byteLength(styleContent)
				}
			};
			const lockRaw = {
				schemaVersion: 1,
				algorithm: 'sha256',
				files: lockFiles
			};
			writeFileSync(join(pkgDir, 'manifest.lock.json'), JSON.stringify(lockRaw, null, 2));

			const repoCheck = validateRepoManifest(repoRaw);
			expect(repoCheck.ok).toBe(true);
			const repo = (repoCheck as { ok: true; data: ExtensionRepoManifest }).data;

			for (const extEntry of repo.extensions) {
				const currentPkgDir = join(repoRoot, extEntry.path);
				const currentManifest = JSON.parse(
					readFileSync(join(currentPkgDir, 'extension.json'), 'utf8')
				);
				const currentLock = JSON.parse(
					readFileSync(join(currentPkgDir, 'manifest.lock.json'), 'utf8')
				);
				const actualFiles = collectActualDistFiles(currentPkgDir);

				const result = validateExtensionPackage({
					repoManifest: repoRaw,
					extensionName: extEntry.name,
					extensionManifest: currentManifest,
					lockfile: currentLock,
					actualFiles
				});

				expect(result.ok).toBe(true);

				const entryCode = readFileSync(join(currentPkgDir, currentManifest.entry), 'utf8');
				expect(entryCode).toMatch(/export\s*\{/);
				expect(entryCode).not.toMatch(/(?:^|\n)\s*import\s+[^'"]*['"][^./]/);
			}
		} finally {
			rmSync(repoRoot, { recursive: true, force: true });
		}
	});
});
