<script lang="ts">
	import { onDestroy } from 'svelte';
	import {
		imageExtInfoCtx,
		resolveImageExtInfo
	} from '#lib/shared/markdown/image-ext-info.ts';
	import {
		bindImageInteractions,
		observeNearViewport
	} from '#lib/shared/dom/image-interactions.ts';
	import { getPaintedImageRect } from '#lib/shared/dom/flip-rect.ts';
	import {
		MAX_UPLOAD_CHALLENGE_RETRIES,
		buildUploadRetryUrl,
		handleUploadImageError
	} from '#lib/shared/media/upload-challenge.ts';
	import ImagePreview from './ImagePreview.svelte';

	const {
		src = '',
		alt = '',
		title = '',
		loading = 'lazy',
		decoding = 'async',
		contained = false,
		class: className = ''
	} = $props<{
		src?: string;
		alt?: string;
		title?: string;
		loading?: 'lazy' | 'eager';
		decoding?: 'async' | 'sync' | 'auto';
		contained?: boolean;
		class?: string;
	}>();

	const hasScheme = (value: string) => /^[a-zA-Z][a-zA-Z\d+\-.]*:/.test(value);
	const isAllowedImageSrc = (value: string) => {
		const raw = value.trim();
		if (!raw) return false;
		if (raw.startsWith('//')) return true;
		if (hasScheme(raw)) {
			return /^https?:/i.test(raw);
		}
		return true;
	};
	const safeSrc = $derived.by(() => (isAllowedImageSrc(src) ? src.trim() : ''));

	const extInfoStore = imageExtInfoCtx.selectModelData((data) => data);

	let frameEl = $state<HTMLSpanElement | null>(null);
	let imgEl = $state<HTMLImageElement | null>(null);
	let shouldLoad = $state(false);
	let originalLoaded = $state(false);
	let transitionSettled = $state(false);
	let thumbLoaded = $state(false);
	let thumbFailed = $state(false);
	let originalRetry = $state(0);
	let thumbRetry = $state(0);
	let handlingOriginalChallenge = false;
	let handlingThumbChallenge = false;
	let zoomSrc = $state('');
	let zoomPlaceholderSrc = $state<string | undefined>(undefined);
	let zoomAlt = $state('');
	let zoomOriginRect = $state<DOMRect | null>(null);
	let zoomOpen = $state(false);

	const imageInfo = $derived.by(() => resolveImageExtInfo($extInfoStore, safeSrc));

	const thumbSrc = $derived.by(() => {
		const raw = imageInfo?.thumbnail?.trim() ?? '';
		if (!raw || raw === safeSrc || !isAllowedImageSrc(raw)) return '';
		return raw;
	});
	const effectiveOriginalSrc = $derived(
		originalRetry > 0 ? buildUploadRetryUrl(safeSrc, originalRetry) : safeSrc
	);
	const effectiveThumbSrc = $derived(
		thumbSrc ? (thumbRetry > 0 ? buildUploadRetryUrl(thumbSrc, thumbRetry) : thumbSrc) : ''
	);

	const hasDimensions = $derived(Boolean(imageInfo?.width && imageInfo?.height));
	const imageAspect = $derived(
		imageInfo?.width && imageInfo?.height ? imageInfo.width / imageInfo.height : undefined
	);
	const activeLoad = $derived(Boolean(safeSrc) && (loading === 'eager' || shouldLoad));
	// 原图过渡动画完成（transitionSettled）前保持模糊缩略图垫底，避免原图淡入期间闪回纯色
	const showThumbBackdrop = $derived(
		activeLoad && Boolean(thumbSrc) && !thumbFailed && !transitionSettled
	);

	// SSR + 视口外阶段仅展示主色调占位框（保持 aspect-ratio，避免 CLS，且不触发图片网络请求）
	const frameStyle = $derived.by(() => {
		const styles: string[] = [];
		if (contained) {
			if (imageAspect) {
				styles.push(`width: min(100cqw, calc(100cqh * ${imageAspect}))`);
				styles.push(`height: min(100cqh, calc(100cqw / ${imageAspect}))`);
			} else {
				styles.push('width: 100%');
				styles.push('height: 100%');
			}
		} else if (imageInfo?.width && imageInfo?.height) {
			styles.push(`aspect-ratio: ${imageInfo.width} / ${imageInfo.height}`);
		} else if (!originalLoaded) {
			styles.push('min-height: 120px');
		}
		if (imageInfo?.blur) {
			styles.push(`--md-img-blur: ${imageInfo.blur}`);
		}
		if (!transitionSettled && (!contained || imageAspect)) {
			if (imageInfo?.color) {
				styles.push(`background-color: ${imageInfo.color}`);
			} else {
				styles.push('background-color: rgba(128, 128, 128, 0.12)');
			}
		}
		return styles.length ? styles.join('; ') : undefined;
	});

	const measureOriginRect = () => {
		if (imgEl) {
			return getPaintedImageRect(imgEl, imageAspect);
		}
		return frameEl?.getBoundingClientRect() ?? null;
	};

	const openZoom = () => {
		const rect = measureOriginRect();
		if (!rect || !safeSrc) return;
		zoomSrc = safeSrc;
		// 原图已加载完时直接以原图做 FLIP 补间动画；仅在原图未下完时用缩略图垫底过渡
		zoomPlaceholderSrc = !originalLoaded && thumbSrc && !thumbFailed ? thumbSrc : undefined;
		zoomAlt = imgEl?.alt || alt || '';
		zoomOriginRect = rect;
		zoomOpen = true;
	};

	const closeZoom = () => {
		zoomOpen = false;
		zoomOriginRect = null;
		zoomPlaceholderSrc = undefined;
	};

	let cleanupInteractions: (() => void) | null = null;
	let cleanupObserver: (() => void) | null = null;
	let settleTimer: ReturnType<typeof setTimeout> | null = null;

	const clearSettleTimer = () => {
		if (settleTimer !== null) {
			clearTimeout(settleTimer);
			settleTimer = null;
		}
	};

	const markOriginalLoaded = () => {
		if (originalLoaded) return;
		originalLoaded = true;
		clearSettleTimer();
		if (typeof window !== 'undefined') {
			settleTimer = setTimeout(() => {
				transitionSettled = true;
				settleTimer = null;
			}, 440);
		} else {
			transitionSettled = true;
		}
	};

	const handleThumbError = async () => {
		const targetSrc = effectiveThumbSrc;
		const baseSrc = safeSrc;
		if (!targetSrc || thumbRetry >= MAX_UPLOAD_CHALLENGE_RETRIES || handlingThumbChallenge) {
			thumbFailed = true;
			return;
		}
		handlingThumbChallenge = true;
		try {
			const recovered = await handleUploadImageError(targetSrc);
			if (recovered && safeSrc === baseSrc) {
				thumbRetry += 1;
				return;
			}
			thumbFailed = true;
		} finally {
			handlingThumbChallenge = false;
		}
	};

	const handleOriginalError = async () => {
		const targetSrc = effectiveOriginalSrc;
		const baseSrc = safeSrc;
		if (!targetSrc || originalRetry >= MAX_UPLOAD_CHALLENGE_RETRIES || handlingOriginalChallenge) {
			markOriginalLoaded();
			return;
		}
		handlingOriginalChallenge = true;
		try {
			const recovered = await handleUploadImageError(targetSrc);
			if (recovered && safeSrc === baseSrc) {
				originalRetry += 1;
				return;
			}
			markOriginalLoaded();
		} finally {
			handlingOriginalChallenge = false;
		}
	};

	$effect(() => {
		// src 切换时重置加载状态，默认仅展示主色占位，等待进入视口/临近视口 50% 再触发加载
		const currentSrc = safeSrc;
		const eager = loading === 'eager';
		clearSettleTimer();
		thumbLoaded = false;
		thumbFailed = false;
		originalRetry = 0;
		thumbRetry = 0;
		handlingOriginalChallenge = false;
		handlingThumbChallenge = false;
		shouldLoad = false;
		if (eager && imgEl && currentSrc && imgEl.complete && imgEl.naturalWidth > 0) {
			originalLoaded = true;
			transitionSettled = true;
		} else {
			originalLoaded = false;
			transitionSettled = false;
		}
	});

	$effect(() => {
		cleanupObserver?.();
		cleanupObserver = null;
		if (!frameEl || !safeSrc || activeLoad) return;
		cleanupObserver = observeNearViewport(
			frameEl,
			() => {
				shouldLoad = true;
			},
			contained ? '50% 100%' : '50% 0px'
		);
		return () => {
			cleanupObserver?.();
			cleanupObserver = null;
		};
	});

	$effect(() => {
		cleanupInteractions?.();
		cleanupInteractions = null;
		if (!imgEl || !activeLoad) return;
		if (imgEl.complete && imgEl.naturalWidth > 0) {
			markOriginalLoaded();
		}
		cleanupInteractions = bindImageInteractions(imgEl, {
			onClick: openZoom,
			onLoad: markOriginalLoaded
		});
		return () => {
			cleanupInteractions?.();
			cleanupInteractions = null;
		};
	});

	onDestroy(() => {
		clearSettleTimer();
		cleanupObserver?.();
		cleanupInteractions?.();
	});

	const glowColor = $derived(imageInfo?.color ?? null);
</script>

{#if zoomOpen}
	<ImagePreview
		src={zoomSrc}
		placeholderSrc={zoomPlaceholderSrc}
		alt={zoomAlt}
		originRect={zoomOriginRect}
		getOriginRect={measureOriginRect}
		{glowColor}
		onClose={closeZoom}
	/>
{/if}

<span
	class={contained
		? 'md-figure m-0 flex h-full w-full items-center justify-center overflow-hidden'
		: 'md-figure my-6 block overflow-hidden'}
>
	{#if safeSrc}
		<span
			bind:this={frameEl}
			class={contained
				? 'md-img-frame relative block overflow-hidden transition-colors duration-300'
				: 'md-img-frame relative block w-full overflow-hidden rounded-sm transition-colors duration-300'}
			style={frameStyle}
			data-loading-state={originalLoaded ? 'loaded' : activeLoad ? 'loading' : 'idle'}
			data-has-dimensions={hasDimensions ? 'true' : 'false'}
		>
			{#if showThumbBackdrop}
				<img
					class={contained
						? 'md-img-thumb pointer-events-none absolute inset-0 block h-full w-full object-contain'
						: 'md-img-thumb pointer-events-none absolute inset-0 block h-full w-full object-cover'}
					src={effectiveThumbSrc}
					alt=""
					aria-hidden="true"
					decoding="async"
					data-upload-guard="managed"
					data-thumb-loaded={thumbLoaded ? 'true' : 'false'}
					onload={() => {
						thumbLoaded = true;
					}}
					onerror={() => {
						void handleThumbError();
					}}
				/>
			{/if}
			{#if activeLoad}
				<img
					bind:this={imgEl}
					class={contained
						? `md-img relative z-[1] block h-full w-full cursor-zoom-in object-contain transition-[filter,transform,opacity] duration-[400ms] ease-in-out ${className}`.trim()
						: `md-img relative z-[1] block w-full cursor-zoom-in rounded-sm transition-[filter,transform,opacity] duration-[400ms] ease-in-out ${className}`.trim()}
					src={effectiveOriginalSrc}
					{alt}
					width={imageInfo?.width}
					height={imageInfo?.height}
					{decoding}
					title={title || undefined}
					data-upload-guard="managed"
					data-loaded={originalLoaded ? 'true' : 'false'}
					data-has-thumb={thumbSrc && !thumbFailed ? 'true' : 'false'}
					onerror={() => {
						void handleOriginalError();
					}}
				/>
			{/if}
			<noscript>
				<img
					class={contained
						? `block h-full w-full object-contain ${className}`.trim()
						: `block w-full rounded-sm ${className}`.trim()}
					src={safeSrc}
					{alt}
					width={imageInfo?.width}
					height={imageInfo?.height}
					title={title || undefined}
				/>
			</noscript>
		</span>
	{:else}
		<span
			class="md-caption block rounded-sm border border-ink-200/80 bg-ink-100/60 px-3 py-2 text-xs text-ink-600 dark:border-ink-700/70 dark:bg-ink-800/40 dark:text-ink-300"
		>
			图片地址不受支持，已拦截显示
		</span>
	{/if}
	{#if title}
		<span class="md-caption mt-2 block text-sm opacity-70">{title}</span>
	{/if}
</span>

<style lang="postcss">
	:global(.md-img-thumb) {
		filter: blur(var(--md-img-blur, 18px));
		transform: scale(1.04);
		opacity: 0;
		transition:
			opacity 380ms ease-in-out,
			filter 380ms ease-in-out,
			transform 380ms ease-in-out;
	}

	:global(.md-img-thumb[data-thumb-loaded='true']) {
		filter: blur(8px);
		transform: scale(1.02);
		opacity: 1;
	}

	:global(.md-img) {
		filter: blur(var(--md-img-blur, 18px));
		transform: scale(1.01);
		opacity: 0;
	}

	:global(.md-img[data-loaded='true']) {
		filter: blur(0);
		transform: scale(1);
		opacity: 1;
	}
</style>
