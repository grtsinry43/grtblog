<script lang="ts">
	import { onMount } from 'svelte';
	import { browser } from '$app/env';
	import { page } from '$app/state';
	import {
		EXTENSION_ID_REGEX,
		type ExtensionHostContext,
		type ExtensionIsolation,
		type ExtensionResolvedRef,
		type ExtensionTheme,
		type ExtensionToastVariant
	} from '$shared/extensions';
	import { windowMessage } from '#lib/shared/actions/window-message.ts';
	import ExtensionHost from '#lib/shared/extensions/ExtensionHost.svelte';
	import { resolveExtensionByIdClient } from '#lib/shared/extensions/context.ts';
	import { isAllowedDevExtensionUrl, isSafeExtensionAssetUrl } from '#lib/shared/extensions/sdk.ts';

	interface ExtensionPreviewPayload {
		extId?: string;
		entry?: string;
		style?: string;
		isolation?: ExtensionIsolation;
		attrs?: Record<string, string>;
		body?: string;
		fallbackText?: string;
		reserveHeight?: string;
		theme?: ExtensionTheme | 'auto';
		showSampleContext?: boolean;
		reloadNonce?: number;
		allowDevOverride?: boolean;
	}

	let isEmbedded = $state(false);
	let extId = $state('dev/preview-block');
	let entryUrl = $state('');
	let styleUrl = $state('');
	let isolation = $state<ExtensionIsolation>('shadow');
	let attrs = $state<Record<string, string>>({});
	let body = $state('');
	let fallbackText = $state('');
	let reserveHeight = $state('');
	let themeChoice = $state<ExtensionTheme | 'auto'>('auto');
	let showSampleContext = $state(true);
	let reloadNonce = $state(0);
	let allowDevFlag = $state(true);

	let installedRef = $state<ExtensionResolvedRef | null>(null);
	let lifecycleState = $state<{
		phase: 'idle' | 'loading' | 'mounted' | 'error';
		durationMs?: number;
		error?: string;
	}>({ phase: 'idle' });
	let standaloneReady = $state(false);

	function deriveAssetBase(rawEntry: string): string {
		const trimmed = rawEntry.trim();
		const lastSlash = trimmed.lastIndexOf('/');
		return lastSlash > 0 ? trimmed.slice(0, lastSlash) : trimmed;
	}

	function parseAttrsJson(raw: string | null): Record<string, string> {
		if (!raw) return {};
		try {
			const parsed: unknown = JSON.parse(raw);
			if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return {};
			const out: Record<string, string> = {};
			for (const [k, v] of Object.entries(parsed)) {
				if (k !== 'use' && v !== undefined && v !== null) {
					out[k] = typeof v === 'string' ? v : String(v);
				}
			}
			return out;
		} catch {
			return {};
		}
	}

	const applyPayload = (payload: ExtensionPreviewPayload) => {
		if (typeof payload.extId === 'string' && payload.extId.trim()) {
			extId = payload.extId.trim();
		}
		entryUrl = typeof payload.entry === 'string' ? payload.entry.trim() : '';
		styleUrl = typeof payload.style === 'string' ? payload.style.trim() : '';
		isolation = payload.isolation === 'light' ? 'light' : 'shadow';
		attrs = payload.attrs && typeof payload.attrs === 'object' ? { ...payload.attrs } : {};
		body = typeof payload.body === 'string' ? payload.body : '';
		fallbackText = typeof payload.fallbackText === 'string' ? payload.fallbackText : '';
		reserveHeight = typeof payload.reserveHeight === 'string' ? payload.reserveHeight : '';
		themeChoice = payload.theme === 'light' || payload.theme === 'dark' ? payload.theme : 'auto';
		showSampleContext = payload.showSampleContext !== false;
		reloadNonce = typeof payload.reloadNonce === 'number' ? payload.reloadNonce : 0;
		allowDevFlag = payload.allowDevOverride !== false;
	};

	onMount(() => {
		if (!browser) return;
		isEmbedded = window.parent !== window;

		const params = page.url.searchParams;
		if (params.size > 0) {
			applyPayload({
				extId: params.get('extId') ?? 'dev/preview-block',
				entry: params.get('entry') ?? '',
				style: params.get('style') ?? '',
				isolation: params.get('isolation') === 'light' ? 'light' : 'shadow',
				attrs: parseAttrsJson(params.get('attrs')),
				body: params.get('body') ?? '',
				fallbackText: params.get('fallbackText') ?? '',
				reserveHeight: params.get('reserveHeight') ?? '',
				theme:
					params.get('theme') === 'light' || params.get('theme') === 'dark'
						? (params.get('theme') as ExtensionTheme)
						: 'auto',
				showSampleContext: params.get('context') !== '0',
				allowDevOverride: params.get('dev') !== '0'
			});
		}

		standaloneReady = true;
		if (isEmbedded) {
			window.parent.postMessage({ type: 'grtblog-preview:extension:ready' }, '*');
		}
	});

	$effect(() => {
		if (!browser || !standaloneReady) return;
		if (entryUrl || !EXTENSION_ID_REGEX.test(extId)) {
			installedRef = null;
			return;
		}
		let cancelled = false;
		void resolveExtensionByIdClient(extId).then((res) => {
			if (!cancelled) {
				installedRef = res;
			}
		});
		return () => {
			cancelled = true;
		};
	});

	const manualResolvedRef = $derived.by<ExtensionResolvedRef | null>(() => {
		if (!entryUrl) return null;
		return {
			id: extId || 'dev/preview-block',
			version: '0.0.0-dev',
			kind: 'block',
			isolation,
			entry: entryUrl,
			style: styleUrl || undefined,
			assetBase: deriveAssetBase(entryUrl),
			digest: 'dev',
			reserveHeight: reserveHeight || undefined,
			fallbackText: fallbackText || undefined
		};
	});

	const effectiveRef = $derived(manualResolvedRef ?? installedRef);
	const isLocalDevEntry = $derived.by(() => {
		if (!effectiveRef) return false;
		if (isSafeExtensionAssetUrl(effectiveRef.entry)) return false;
		return allowDevFlag && isAllowedDevExtensionUrl(effectiveRef.entry);
	});

	const hostContext = $derived<ExtensionHostContext>({
		contentType: 'preview',
		slug: 'extension-playground',
		title: '扩展实时渲染调试沙盒',
		locale: 'zh-CN'
	});

	const handleMessage = (event: MessageEvent) => {
		if (!browser) return;
		if (event.source !== window.parent) return;
		const data = event.data as { type?: string; payload?: ExtensionPreviewPayload } | null;
		if (!data || data.type !== 'grtblog-preview:extension') return;
		applyPayload(data.payload ?? {});
	};

	const handleLifecycle = (info: {
		phase: 'loading' | 'mounted' | 'error';
		durationMs?: number;
		error?: string;
	}) => {
		lifecycleState = info;
		if (browser && isEmbedded) {
			window.parent.postMessage(
				{
					type: 'grtblog-preview:extension:status',
					payload: info
				},
				'*'
			);
		}
	};

	const handleToast = (message: string, variant: ExtensionToastVariant) => {
		if (browser && isEmbedded) {
			window.parent.postMessage(
				{
					type: 'grtblog-preview:extension:toast',
					payload: { message, variant, at: Date.now() }
				},
				'*'
			);
		}
	};

	const themeOverride = $derived<ExtensionTheme | null>(
		themeChoice === 'light' || themeChoice === 'dark' ? themeChoice : null
	);
</script>

<div
	class="min-h-screen transition-colors duration-200 {themeChoice === 'dark'
		? 'dark bg-ink-950 text-ink-100'
		: 'bg-paper text-ink-900 dark:bg-ink-950 dark:text-ink-100'}"
	use:windowMessage={{ handler: handleMessage }}
>
	{#if !isEmbedded}
		<div
			class="sticky top-0 z-20 flex flex-wrap items-center justify-between gap-3 border-b border-ink-200/70 bg-paper/90 px-6 py-3 backdrop-blur-md dark:border-ink-800/70 dark:bg-ink-950/90"
		>
			<div class="flex items-center gap-3 text-xs">
				<span class="font-medium tracking-wide text-ink-700 dark:text-ink-200"
					>GrtBlog 扩展实时沙盒</span
				>

				<span
					class="rounded-default bg-ink-100 px-2 py-0.5 font-mono text-[11px] text-ink-600 dark:bg-ink-800 dark:text-ink-300"
				>
					{extId}
				</span>
				{#if lifecycleState.phase === 'mounted'}
					<span class="text-jade-600 dark:text-jade-400">
						已挂载{lifecycleState.durationMs !== undefined
							? ` · ${lifecycleState.durationMs}ms`
							: ''}
					</span>
				{:else if lifecycleState.phase === 'error'}
					<span class="text-cinnabar-500">加载失败</span>
				{:else if lifecycleState.phase === 'loading'}
					<span class="text-ink-400">加载中…</span>
				{/if}
			</div>

			<div class="flex items-center gap-2 text-xs">
				<button
					type="button"
					class="cursor-pointer rounded-default border border-ink-200/80 px-2.5 py-1 text-ink-600 transition-colors hover:border-jade-500/60 hover:text-jade-600 dark:border-ink-700 dark:text-ink-300"
					onclick={() => {
						themeChoice = themeChoice === 'dark' ? 'light' : 'dark';
					}}
				>
					{themeChoice === 'dark' ? '切换浅色' : '切换深色'}
				</button>
				<button
					type="button"
					class="cursor-pointer rounded-default border border-ink-200/80 px-2.5 py-1 text-ink-600 transition-colors hover:border-jade-500/60 hover:text-jade-600 dark:border-ink-700 dark:text-ink-300"
					onclick={() => {
						reloadNonce += 1;
					}}
				>
					重新挂载
				</button>
			</div>
		</div>
	{/if}

	<main class="mx-auto max-w-[780px] px-5 py-8 sm:px-8">
		{#if !effectiveRef}
			<div
				class="rounded-default border border-dashed border-ink-200/80 bg-white/40 px-5 py-10 text-center text-sm text-ink-500 dark:border-ink-800 dark:bg-ink-900/30 dark:text-ink-400"
			>
				请填写本地扩展入口 URL（如 <code class="font-mono text-xs"
					>http://localhost:5174/dist/entry.js</code
				>）或选择已安装扩展开始实时渲染。
			</div>
		{:else}
			<div
				class="markdown-body reading-body max-w-none text-[15px] leading-[1.8] font-normal text-ink-800 md:text-base dark:text-ink-200"
			>
				{#if showSampleContext}
					<p class="text-ink-500 dark:text-ink-400">
						以下为文章正文排版上下文模拟，用于验证扩展组件在全站真实字体、行距与明暗主题下的融合表现：
					</p>
				{/if}

				<ExtensionHost
					{extId}
					resolvedRef={effectiveRef}
					{attrs}
					{body}
					context={hostContext}
					allowDevOverride={isLocalDevEntry}
					{reloadNonce}
					{themeOverride}
					eager
					onLifecycle={handleLifecycle}
					onToast={handleToast}
				/>

				{#if showSampleContext}
					<p class="text-ink-500 dark:text-ink-400">
						正文继续延展。若扩展设置了 <code class="font-mono text-xs">reserveHeight</code> 或依赖
						<code class="font-mono text-xs">sdk.onThemeChange</code
						>，可切换明暗主题或修改参数观察响应。
					</p>
				{/if}
			</div>
		{/if}
	</main>
</div>
