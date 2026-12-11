<script lang="ts">
	import { browser } from '$app/environment';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import type {
		ContentPresentation,
		ExtensionResolvedRef,
		ExtensionTheme,
		ExtensionToastVariant
	} from '$shared/extensions';
	import {
		getReducedMotionPreference,
		subscribeReducedMotionPreference,
		subscribeSystemDarkPreference
	} from '$lib/shared/dom/media-preferences';
	import { resolveTheme, themeManager } from '$lib/shared/theme/theme.svelte';
	import { extensionRefsCtx, resolveExtensionByIdClient } from './context';
	import {
		buildScopedInlineCss,
		EFFECT_LOAD_TIMEOUT_MS,
		isCircuitBroken,
		isEffectsDisabledByUrl,
		recordEffectFailure,
		recordEffectSuccess,
		scheduleIdle,
		withTimeout
	} from './effect-runtime';
	import { loadPageEffectExtension } from './loader';
	import { appendCacheBust, createHostSDKv1, createSubscriberHub, isSafeExtensionUrl } from './sdk';
	import { acquireLightStylesheet } from './style-registry';

	interface Props {
		presentation: ContentPresentation | null | undefined;
		articleEl: HTMLElement | null;
		scopeId: string;
	}

	let { presentation, articleEl, scopeId }: Props = $props();

	const extCtxStore = extensionRefsCtx.selectModelData((data) => data);
	let systemDark = $state(false);
	let effectContainer = $state<HTMLDivElement | null>(null);

	$effect(() => {
		if (!browser) return;
		systemDark = resolveTheme('system') === 'dark';
		return subscribeSystemDarkPreference((isDark) => {
			systemDark = isDark;
		});
	});

	const resolvedTheme = $derived.by<ExtensionTheme>(() => {
		if (themeManager.current === 'dark') return 'dark';
		if (themeManager.current === 'light') return 'light';
		return systemDark ? 'dark' : 'light';
	});

	const themeHub = createSubscriberHub<ExtensionTheme>();
	$effect(() => {
		themeHub.notify(resolvedTheme);
	});

	function notifyToast(message: string, variant: ExtensionToastVariant = 'info') {
		if (!browser) return;
		if (variant === 'success') toast.success(message);
		else if (variant === 'warning') toast.warning(message);
		else if (variant === 'error') toast.error(message);
		else toast.info(message);
	}

	function loadDevStylesheet(
		href: string,
		cacheBust: number
	): { ready: Promise<void>; remove: () => void } {
		if (!isSafeExtensionUrl(href, true)) {
			return { ready: Promise.resolve(), remove: () => {} };
		}
		const link = document.createElement('link');
		link.rel = 'stylesheet';
		link.href = appendCacheBust(href, cacheBust);
		const ready = new Promise<void>((resolve) => {
			link.addEventListener('load', () => resolve(), { once: true });
			link.addEventListener('error', () => resolve(), { once: true });
		});
		document.head.appendChild(link);
		return { ready, remove: () => link.remove() };
	}

	function extractInlineMount(mod: unknown): ((ctx: Record<string, unknown>) => unknown) | null {
		if (typeof mod !== 'object' || mod === null) return null;
		const rec = mod as Record<string, unknown>;
		if (typeof rec.mount === 'function') {
			return rec.mount as (ctx: Record<string, unknown>) => unknown;
		}
		if (typeof rec.default === 'function') {
			return rec.default as (ctx: Record<string, unknown>) => unknown;
		}
		if (typeof rec.default === 'object' && rec.default !== null) {
			const def = rec.default as Record<string, unknown>;
			if (typeof def.mount === 'function') {
				return def.mount as (ctx: Record<string, unknown>) => unknown;
			}
		}
		return null;
	}

	$effect(() => {
		if (!browser || !articleEl || !presentation || isEffectsDisabledByUrl()) {
			return;
		}

		const currentPresentation = presentation;
		const currentArticle = articleEl;
		const currentScope = scopeId;
		const ctxData = $extCtxStore;
		const devEnabled = Boolean(ctxData?.allowDevOverride);
		const reloadNonce = ctxData?.devReloadNonce ?? 0;
		const targetHost = effectContainer;

		let disposed = false;
		const abortController = new AbortController();
		const cleanups: Array<() => void> = [];

		// 1. Scoped inline CSS (applied immediately on mount, removed on cleanup)
		const rawCss = currentPresentation.inline?.css?.trim() ?? '';
		if (rawCss) {
			const scopedCss = buildScopedInlineCss(rawCss, currentScope);
			if (scopedCss) {
				const styleEl = document.createElement('style');
				styleEl.dataset.grtInlineCss = currentScope;
				styleEl.textContent = scopedCss;
				document.head.appendChild(styleEl);
				cleanups.push(() => styleEl.remove());
			}
		}

		// 2. Defer page-effect extensions and inline JS until after hydration is idle
		const cancelIdle = scheduleIdle(() => {
			if (disposed) return;

			const contentRoot =
				currentArticle.querySelector<HTMLElement>('.markdown-preview') ?? currentArticle;

			// 2a. Mount configured page-effect extensions (max 3)
			const effects = Array.isArray(currentPresentation.effects)
				? currentPresentation.effects.slice(0, 3)
				: [];

			for (const eff of effects) {
				const extId = (eff?.use ?? '').trim();
				if (!extId) continue;
				if (!devEnabled && isCircuitBroken(extId)) continue;

				(async () => {
					try {
						let ref: ExtensionResolvedRef | null =
							(devEnabled ? ctxData?.devOverrides?.[extId] : undefined) ??
							ctxData?.extensions?.find((item) => item.id === extId) ??
							null;

						if (!ref && ctxData?.allowClientResolve) {
							ref = await resolveExtensionByIdClient(extId);
						}
						if (disposed || !ref || ref.kind !== 'page-effect') return;

						let styleReady: Promise<void> = Promise.resolve();
						if (ref.style) {
							if (devEnabled) {
								const sheet = loadDevStylesheet(ref.style, reloadNonce);
								cleanups.push(sheet.remove);
								styleReady = sheet.ready;
							} else {
								const sheet = acquireLightStylesheet(ref.style);
								cleanups.push(sheet.release);
								styleReady = sheet.ready;
							}
						}

						const [mod] = await Promise.all([
							withTimeout(
								loadPageEffectExtension(ref.entry, {
									allowDevOverride: devEnabled,
									cacheBust: devEnabled ? reloadNonce : undefined
								}),
								EFFECT_LOAD_TIMEOUT_MS,
								`page-effect ${extId}`
							),
							styleReady
						]);
						if (disposed) return;

						const slot = document.createElement('div');
						slot.dataset.grtPageEffect = extId;
						(targetHost ?? currentArticle).appendChild(slot);
						cleanups.push(() => slot.remove());

						const sdk = createHostSDKv1({
							extensionId: ref.id,
							assetBase: ref.assetBase,
							allowDevOverride: devEnabled,
							signal: abortController.signal,
							context: {
								contentType: ctxData?.contentType ?? 'article',
								contentId: ctxData?.contentId,
								slug: ctxData?.slug,
								title: ctxData?.title,
								locale: ctxData?.locale ?? 'zh-CN'
							},
							getTheme: () => resolvedTheme,
							subscribeTheme: themeHub.subscribe,
							getReducedMotion: getReducedMotionPreference,
							subscribeReducedMotion: subscribeReducedMotionPreference,
							notifyToast
						});

						const result = await mod.mount(
							slot,
							{
								params: eff.params ?? {},
								contentRoot
							},
							sdk
						);

						if (disposed) {
							if (typeof result === 'function') result();
							return;
						}
						if (typeof result === 'function') {
							cleanups.push(result);
						}
						recordEffectSuccess(extId);
					} catch (err) {
						if (disposed) return;
						if (!devEnabled) {
							recordEffectFailure(extId);
						}
						console.error(
							`[renderer][client-error] side=client code=page_effect_mount_failed path=${page.url.pathname} ext=${extId}`,
							err
						);
					}
				})();
			}

			// 2b. Optional inline JS (Blob ESM module exporting mount(ctx) => cleanup)
			const rawJs = currentPresentation.inline?.js?.trim() ?? '';
			if (rawJs) {
				(async () => {
					const blob = new Blob([rawJs], { type: 'text/javascript' });
					const blobUrl = URL.createObjectURL(blob);
					try {
						const mod: unknown = await withTimeout(
							import(/* @vite-ignore */ blobUrl),
							EFFECT_LOAD_TIMEOUT_MS,
							'inline js'
						);
						if (disposed) return;
						const mountFn = extractInlineMount(mod);
						if (!mountFn) return;
						const result = await mountFn({
							contentRoot,
							articleEl: currentArticle,
							get theme() {
								return resolvedTheme;
							},
							onThemeChange: themeHub.subscribe,
							get reducedMotion() {
								return getReducedMotionPreference();
							},
							onReducedMotionChange: subscribeReducedMotionPreference,
							signal: abortController.signal
						});
						if (disposed) {
							if (typeof result === 'function') result();
							return;
						}
						if (typeof result === 'function') {
							cleanups.push(result as () => void);
						}
					} catch (err) {
						if (disposed) return;
						console.error(
							`[renderer][client-error] side=client code=inline_js_failed path=${page.url.pathname}`,
							err
						);
					} finally {
						URL.revokeObjectURL(blobUrl);
					}
				})();
			}
		});

		return () => {
			disposed = true;
			cancelIdle();
			abortController.abort();
			while (cleanups.length > 0) {
				const fn = cleanups.pop();
				try {
					fn?.();
				} catch {
					// never allow cleanup error to break navigation
				}
			}
		};
	});
</script>

<div bind:this={effectContainer} class="contents" aria-hidden="true"></div>
