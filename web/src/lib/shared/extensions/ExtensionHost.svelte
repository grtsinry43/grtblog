<script lang="ts">
	import { onMount } from 'svelte';
	import { browser } from '$app/env';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import type {
		ExtensionHostContext,
		ExtensionResolvedRef,
		ExtensionTheme,
		ExtensionToastVariant
	} from '$shared/extensions';
	import { intersect } from '#lib/shared/actions/intersect.ts';
	import {
		getReducedMotionPreference,
		subscribeReducedMotionPreference,
		subscribeSystemDarkPreference
	} from '#lib/shared/dom/media-preferences.ts';
	import { resolveTheme, themeManager } from '#lib/shared/theme/theme.svelte.ts';
	import { loadBlockExtension } from './loader';
	import { appendCacheBust, createHostSDKv1, createSubscriberHub, isSafeExtensionUrl } from './sdk';
	import { acquireLightStylesheet } from './style-registry';

	interface ExtensionLifecycleInfo {
		phase: 'loading' | 'mounted' | 'error';
		durationMs?: number;
		error?: string;
	}

	interface Props {
		extId: string;
		resolvedRef: ExtensionResolvedRef | null;
		attrs: Record<string, string>;
		body: string;
		context: ExtensionHostContext;
		allowDevOverride?: boolean;
		reloadNonce?: number;
		themeOverride?: ExtensionTheme | null;
		eager?: boolean;
		onLifecycle?: (info: ExtensionLifecycleInfo) => void;
		onToast?: (message: string, variant: ExtensionToastVariant) => void;
	}

	let {
		extId,
		resolvedRef,
		attrs,
		body,
		context,
		allowDevOverride = false,
		reloadNonce = 0,
		themeOverride = null,
		eager = false,
		onLifecycle,
		onToast
	}: Props = $props();

	let mountHost = $state<HTMLDivElement | null>(null);
	let inView = $state(false);
	let phase = $state<'fallback' | 'loading' | 'mounted' | 'error'>('fallback');
	let systemDark = $state(false);

	onMount(() => {
		document.documentElement.dataset.js = '1';
	});

	$effect(() => {
		if (!browser) return;
		systemDark = resolveTheme('system') === 'dark';
		return subscribeSystemDarkPreference((isDark) => {
			systemDark = isDark;
		});
	});

	const resolvedTheme = $derived.by<ExtensionTheme>(() => {
		if (themeOverride === 'light' || themeOverride === 'dark') return themeOverride;
		if (themeManager.current === 'dark') return 'dark';
		if (themeManager.current === 'light') return 'light';
		return systemDark ? 'dark' : 'light';
	});

	const themeHub = createSubscriberHub<ExtensionTheme>();

	$effect(() => {
		if (!mountHost) return;
		mountHost.dataset.theme = resolvedTheme;
		themeHub.notify(resolvedTheme, (err) => {
			console.error(
				`[renderer][client-error] side=client code=extension_theme_cb path=${page.url.pathname} ext=${extId}`,
				err
			);
		});
	});

	const loadingTitle = $derived.by(() => {
		const label = attrs.label?.trim();
		return label ? `正在加载 · ${label}` : '正在加载互动组件';
	});

	const noJsFallbackText = $derived.by(() => {
		if (resolvedRef?.fallbackText?.trim()) return resolvedRef.fallbackText.trim();
		if (attrs.fallback?.trim()) return attrs.fallback.trim();
		if (body.trim()) return body.trim();
		if (attrs.label?.trim()) return `${attrs.label.trim()}需要启用 JavaScript 才能正常交互。`;
		return '当前环境未启用 JavaScript，此互动组件暂无法呈现。';
	});

	const unavailableFallbackText = $derived.by(() => {
		if (resolvedRef?.fallbackText?.trim()) return resolvedRef.fallbackText.trim();
		if (attrs.fallback?.trim()) return attrs.fallback.trim();
		if (body.trim()) return body.trim();
		if (attrs.label?.trim()) return `${attrs.label.trim()}当前暂不可用。`;
		return '该互动组件当前暂不可用。';
	});

	const notifyToast = (message: string, variant: ExtensionToastVariant = 'info') => {
		onToast?.(message, variant);
		switch (variant) {
			case 'success':
				toast.success(message);
				break;
			case 'warning':
				toast.warning(message);
				break;
			case 'error':
				toast.error(message);
				break;
			default:
				toast.info(message);
		}
	};

	const loadStylesheetInto = (
		target: ShadowRoot | HTMLElement,
		href: string,
		allowDev: boolean,
		cacheBust?: number
	): { ready: Promise<void>; remove: () => void } => {
		if (!isSafeExtensionUrl(href, allowDev)) {
			return { ready: Promise.resolve(), remove: () => {} };
		}
		const link = document.createElement('link');
		link.rel = 'stylesheet';
		link.href = allowDev && cacheBust !== undefined ? appendCacheBust(href, cacheBust) : href;
		const ready = new Promise<void>((resolve) => {
			link.addEventListener('load', () => resolve(), { once: true });
			link.addEventListener('error', () => resolve(), { once: true });
		});
		target.appendChild(link);
		return {
			ready,
			remove: () => link.remove()
		};
	};

	$effect(() => {
		const readyToMount = eager || inView;
		const currentNonce = reloadNonce;
		const devEnabled = allowDevOverride;

		if (!browser || !readyToMount || !mountHost || !resolvedRef) {
			return;
		}

		const ref = resolvedRef;
		const hostEl = mountHost;
		const currentAttrs = { ...attrs };
		const currentBody = body;
		const currentContext = { ...context };

		if (!isSafeExtensionUrl(ref.entry, devEnabled)) {
			phase = 'error';
			const message = `Unsafe extension entry URL: ${ref.entry}`;
			onLifecycle?.({ phase: 'error', error: message });
			console.error(
				`[renderer][client-error] side=client code=extension_unsafe_url path=${page.url.pathname} ext=${extId} entry=${ref.entry}`
			);
			return;
		}

		let disposed = false;
		const abortController = new AbortController();
		let cleanupMount: (() => void) | undefined;
		let releaseLightStyle: (() => void) | undefined;
		let shadowRootRef: ShadowRoot | null = null;
		let lightContainer: HTMLDivElement | null = null;
		const startedAt = typeof performance !== 'undefined' ? performance.now() : Date.now();

		phase = 'loading';
		onLifecycle?.({ phase: 'loading' });

		(async () => {
			try {
				let targetEl: HTMLElement;
				let styleReady: Promise<void> = Promise.resolve();

				if (ref.isolation === 'light') {
					hostEl.replaceChildren();
					lightContainer = document.createElement('div');
					lightContainer.dataset.grtExtRoot = extId;
					hostEl.appendChild(lightContainer);
					targetEl = lightContainer;
					if (ref.style) {
						if (devEnabled) {
							const sheet = loadStylesheetInto(document.head, ref.style, true, currentNonce);
							releaseLightStyle = sheet.remove;
							styleReady = sheet.ready;
						} else {
							const sheet = acquireLightStylesheet(ref.style);
							releaseLightStyle = sheet.release;
							styleReady = sheet.ready;
						}
					}
				} else {
					const shadow = hostEl.shadowRoot ?? hostEl.attachShadow({ mode: 'open' });
					shadow.replaceChildren();
					shadowRootRef = shadow;
					if (ref.style) {
						styleReady = loadStylesheetInto(
							shadow,
							ref.style,
							devEnabled,
							devEnabled ? currentNonce : undefined
						).ready;
					}
					const root = document.createElement('div');
					root.dataset.grtExtRoot = extId;
					shadow.appendChild(root);
					targetEl = root;
				}

				const [mod] = await Promise.all([
					loadBlockExtension(ref.entry, {
						allowDevOverride: devEnabled,
						cacheBust: devEnabled ? currentNonce : undefined
					}),
					styleReady
				]);
				if (disposed) return;

				const sdk = createHostSDKv1({
					extensionId: ref.id,
					assetBase: ref.assetBase,
					allowDevOverride: devEnabled,
					signal: abortController.signal,
					context: currentContext,
					getTheme: () => resolvedTheme,
					subscribeTheme: themeHub.subscribe,
					getReducedMotion: getReducedMotionPreference,
					subscribeReducedMotion: subscribeReducedMotionPreference,
					notifyToast
				});

				const result = await mod.mount(
					targetEl,
					{
						attrs: currentAttrs,
						body: currentBody,
						fallbackText: ref.fallbackText
					},
					sdk
				);

				if (disposed) {
					if (typeof result === 'function') {
						result();
					}
					return;
				}

				if (typeof result === 'function') {
					cleanupMount = result;
				}
				phase = 'mounted';
				const durationMs = Math.round(
					(typeof performance !== 'undefined' ? performance.now() : Date.now()) - startedAt
				);
				onLifecycle?.({ phase: 'mounted', durationMs });
			} catch (err) {
				if (disposed) return;
				phase = 'error';
				const durationMs = Math.round(
					(typeof performance !== 'undefined' ? performance.now() : Date.now()) - startedAt
				);
				onLifecycle?.({
					phase: 'error',
					durationMs,
					error: err instanceof Error ? err.message : String(err)
				});
				console.error(
					`[renderer][client-error] side=client code=extension_mount_failed path=${page.url.pathname} ext=${extId}`,
					err
				);
			}
		})();

		return () => {
			disposed = true;
			abortController.abort();
			themeHub.clear();
			if (cleanupMount) {
				try {
					cleanupMount();
				} catch (err) {
					console.error(
						`[renderer][client-error] side=client code=extension_cleanup_failed path=${page.url.pathname} ext=${extId}`,
						err
					);
				}
			}
			releaseLightStyle?.();
			shadowRootRef?.replaceChildren();
			lightContainer?.remove();
			phase = 'fallback';
		};
	});
</script>

<div
	class="my-6 w-full"
	data-grt-ext-id={extId}
	data-grt-ext-state={phase}
	style:min-height={resolvedRef?.reserveHeight || undefined}
	use:intersect={{
		once: true,
		rootMargin: '200px',
		onEnter: () => {
			inView = true;
		}
	}}
>
	<div
		bind:this={mountHost}
		hidden={phase !== 'mounted'}
		class="w-full"
		class:ext-mounted-enter={phase === 'mounted'}
	></div>

	{#if phase !== 'mounted'}
		{#if resolvedRef && (phase === 'fallback' || phase === 'loading')}
			<div
				class="not-prose ext-state-loading relative min-h-[84px] flex-col justify-center gap-3 overflow-hidden rounded-default border border-ink-200/60 bg-white/45 px-4 py-3.5 transition-colors duration-300 dark:border-ink-800/60 dark:bg-ink-900/30"
				style:min-height={resolvedRef.reserveHeight || undefined}
				role="status"
				aria-live="polite"
				aria-busy="true"
			>
				<div
					class="absolute inset-y-0 left-0 w-0.5 bg-jade-500/65 dark:bg-jade-400/55"
					aria-hidden="true"
				></div>
				<div
					class="ext-shimmer-sheen pointer-events-none absolute inset-0"
					aria-hidden="true"
				></div>
				<div class="relative flex items-center gap-2">
					<span
						class="h-1.5 w-1.5 shrink-0 rounded-full bg-jade-500/80 animate-pulse motion-reduce:animate-none"
						aria-hidden="true"
					></span>
					<span class="text-[11px] font-medium tracking-wider text-ink-400 dark:text-ink-500">
						{loadingTitle}
					</span>
				</div>
				<div class="relative space-y-2" aria-hidden="true">
					<div
						class="h-3 w-2/5 max-w-[180px] rounded-[2px] bg-ink-200/55 dark:bg-ink-800/75 animate-pulse motion-reduce:animate-none"
					></div>
					<div
						class="h-2.5 w-3/4 max-w-[320px] rounded-[2px] bg-ink-200/55 dark:bg-ink-800/75 animate-pulse motion-reduce:animate-none"
					></div>
				</div>
			</div>

			<div
				class="not-prose ext-state-nojs relative items-start gap-3 overflow-hidden rounded-default border border-ink-200/60 bg-ink-50/45 p-3.5 transition-colors duration-300 dark:border-ink-800/60 dark:bg-ink-900/25"
				style:min-height={resolvedRef.reserveHeight || undefined}
			>
				<div
					class="absolute inset-y-0 left-0 w-0.5 bg-ink-300 dark:bg-ink-700"
					aria-hidden="true"
				></div>
				<div class="mt-0.5 shrink-0 text-ink-400 dark:text-ink-500" aria-hidden="true">
					<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor">
						<path
							d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
						></path>
					</svg>
				</div>
				<div class="min-w-0 flex-1 space-y-0.5">
					<div class="text-[12px] font-medium tracking-wide text-ink-500 dark:text-ink-400">
						互动内容 · 需启用 JavaScript
					</div>
					<p
						class="mt-0.5 whitespace-pre-wrap break-words text-[13.5px] leading-relaxed text-ink-600 dark:text-ink-300"
					>
						{noJsFallbackText}
					</p>
				</div>
			</div>
		{:else if phase === 'error'}
			<div
				class="not-prose relative flex items-start gap-3 overflow-hidden rounded-default border border-cinnabar-200/60 bg-cinnabar-50/35 p-3.5 transition-colors duration-300 dark:border-cinnabar-800/40 dark:bg-cinnabar-950/20"
			>
				<div class="absolute inset-y-0 left-0 w-0.5 bg-cinnabar-500/70" aria-hidden="true"></div>
				<div class="mt-0.5 shrink-0 text-cinnabar-500" aria-hidden="true">
					<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor">
						<path
							d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
						></path>
					</svg>
				</div>
				<div class="min-w-0 flex-1 space-y-0.5">
					<div
						class="text-[12px] font-medium tracking-wide text-cinnabar-600 dark:text-cinnabar-400"
					>
						互动组件加载失败
					</div>
					<p
						class="mt-0.5 whitespace-pre-wrap break-words text-[13.5px] leading-relaxed text-ink-600 dark:text-ink-300"
					>
						{unavailableFallbackText}
					</p>
				</div>
			</div>
		{:else}
			<div
				class="not-prose relative flex items-start gap-3 overflow-hidden rounded-default border border-ink-200/60 bg-ink-50/45 p-3.5 transition-colors duration-300 dark:border-ink-800/60 dark:bg-ink-900/25"
			>
				<div
					class="absolute inset-y-0 left-0 w-0.5 bg-ink-300 dark:bg-ink-700"
					aria-hidden="true"
				></div>
				<div class="mt-0.5 shrink-0 text-ink-400 dark:text-ink-500" aria-hidden="true">
					<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor">
						<path
							d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
						></path>
					</svg>
				</div>
				<div class="min-w-0 flex-1 space-y-0.5">
					<div class="text-[12px] font-medium tracking-wide text-ink-500 dark:text-ink-400">
						互动内容暂不可用
					</div>
					<p
						class="mt-0.5 whitespace-pre-wrap break-words text-[13.5px] leading-relaxed text-ink-600 dark:text-ink-300"
					>
						{unavailableFallbackText}
					</p>
				</div>
			</div>
		{/if}
	{/if}
</div>

<style>
	.ext-state-loading {
		display: none;
	}

	.ext-state-nojs {
		display: flex;
	}

	:global(html[data-js='1']) .ext-state-loading {
		display: flex;
	}

	:global(html[data-js='1']) .ext-state-nojs {
		display: none;
	}

	.ext-shimmer-sheen {
		background: linear-gradient(
			110deg,
			transparent 25%,
			rgba(20, 184, 166, 0.045) 48%,
			transparent 70%
		);
		background-size: 220% 100%;
		animation: ext-shimmer 2.2s ease-in-out infinite;
	}

	:global(.dark) .ext-shimmer-sheen {
		background: linear-gradient(
			110deg,
			transparent 25%,
			rgba(45, 212, 191, 0.06) 48%,
			transparent 70%
		);
		background-size: 220% 100%;
	}

	.ext-mounted-enter {
		animation: ext-mounted-in 220ms var(--ease-out-soft, cubic-bezier(0.16, 1, 0.3, 1)) both;
	}

	@keyframes ext-shimmer {
		0% {
			background-position: 180% 0;
		}
		100% {
			background-position: -80% 0;
		}
	}

	@keyframes ext-mounted-in {
		from {
			opacity: 0;
			transform: translateY(3px);
		}
		to {
			opacity: 1;
			transform: translateY(0);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.ext-shimmer-sheen,
		.ext-mounted-enter {
			animation: none;
		}
	}
</style>
