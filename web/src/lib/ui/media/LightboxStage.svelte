<script lang="ts">
	import { onDestroy } from 'svelte';
	import { browser } from '$app/env';
	import { gestureZoom } from '#lib/shared/actions/gesture-zoom.ts';
	import { keymap } from '#lib/shared/actions/keymap.ts';
	import { elementSize } from '#lib/shared/actions/element-size.ts';
	import {
		ChevronLeft,
		ChevronRight,
		Maximize2,
		RotateCw,
		X,
		ZoomIn,
		ZoomOut
	} from 'lucide-svelte';
	import { getMediaThumbSrc, hasDedicatedThumb, type MediaItem } from './types.ts';
	import { HighResLoader } from './use-highres.svelte.ts';

	type Props = {
		item: MediaItem;
		index: number;
		total: number;
		hasPrev: boolean;
		hasNext: boolean;
		onPrev: () => void;
		onNext: () => void;
		onClose: () => void;
		transitionName?: string;
	};

	let {
		item,
		index,
		total,
		hasPrev,
		hasNext,
		onPrev,
		onNext,
		onClose,
		transitionName = ''
	}: Props = $props();

	const MIN_SCALE = 1;
	const MAX_SCALE = 8;
	const STEP = 1.25;

	const highres = new HighResLoader();

	let scale = $state(1);
	let tx = $state(0);
	let ty = $state(0);
	let rotation = $state(0);
	let dragging = $state(false);
	let thumbReady = $state(false);
	let thumbEl = $state<HTMLImageElement | null>(null);

	const aspect = $derived(item.aspect && item.aspect > 0 ? item.aspect : 1.5);
	const zoomPercent = $derived(Math.round(scale * 100));
	const upgrading = $derived(hasDedicatedThumb(item) && highres.loading && !highres.rendered);
	const progressWidth = $derived(highres.totalBytes > 0 ? Math.max(highres.progress, 6) : 38);
	const progressLabel = $derived(highres.totalBytes > 0 ? highres.progress + '%' : '···');
	const backdropStyle = $derived(
		'background: radial-gradient(circle at 50% 26%, color-mix(in srgb, ' +
			(item.placeholderColor || '#1c1917') +
			' 74%, white 26%) 0%, transparent 58%), linear-gradient(180deg, color-mix(in srgb, ' +
			(item.placeholderColor || '#1c1917') +
			' 88%, white 12%) 0%, ' +
			(item.placeholderColor || '#1c1917') +
			' 100%);'
	);
	const frameStyle = $derived(
		'--ratio: ' +
			aspect +
			';' +
			(transitionName ? ' view-transition-name: ' + transitionName + ';' : '')
	);

	const getTransform = () => ({ scale, tx, ty });
	const setTransform = (next: { scale: number; tx: number; ty: number }) => {
		scale = next.scale;
		tx = next.tx;
		ty = next.ty;
	};

	function resetView() {
		scale = 1;
		tx = 0;
		ty = 0;
		rotation = 0;
	}

	function zoomIn() {
		scale = Math.min(scale * STEP, MAX_SCALE);
	}

	function zoomOut() {
		const next = Math.max(scale / STEP, MIN_SCALE);
		setTransform({ scale: next, tx, ty });
	}

	function rotateCW() {
		rotation = (rotation + 90) % 360;
	}

	function onThumbLoad() {
		thumbReady = true;
	}

	function onOriginalLoad() {
		highres.markRendered();
	}

	// Reset the view and restart the thumb -> original upgrade when the item changes.
	let currentId: string | number | null = null;
	$effect(() => {
		const id = item.id;
		if (id === currentId) return;
		currentId = id;

		scale = 1;
		tx = 0;
		ty = 0;
		rotation = 0;
		thumbReady = false;
		highres.reset();

		if (hasDedicatedThumb(item)) {
			void highres.load({ id: item.id, src: item.src });
		}

		if (!browser) return;
		requestAnimationFrame(() => {
			if (thumbEl?.complete && thumbEl.naturalWidth > 0) onThumbLoad();
		});
	});

	onDestroy(() => highres.reset());

	const zoomBindings = $derived({
		'+': zoomIn,
		'=': zoomIn,
		'-': zoomOut,
		0: resetView,
		r: rotateCW
	});
</script>

<div
	class="relative flex min-h-0 flex-1 items-center justify-center overflow-hidden px-2.5 pb-16 pt-14 touch-none sm:px-4 lg:pb-20 lg:pt-16"
	class:cursor-grab={scale > MIN_SCALE && !dragging}
	class:cursor-grabbing={dragging}
	use:gestureZoom={{
		getTransform,
		setTransform,
		minScale: MIN_SCALE,
		maxScale: MAX_SCALE,
		step: STEP,
		onSwipe: (direction) => (direction === 'prev' ? onPrev() : onNext()),
		onBackgroundTap: onClose,
		onDragChange: (value) => (dragging = value)
	}}
	use:elementSize={{ prefix: 'stage' }}
	use:keymap={{ bindings: zoomBindings }}
>
	<button
		type="button"
		aria-label="关闭"
		title="关闭 (Esc)"
		class="absolute left-3 top-3 z-20 flex h-8 w-8 items-center justify-center rounded-full border border-white/10 bg-ink-900/80 text-white/65 backdrop-blur-xl transition-colors hover:text-white sm:left-4 sm:top-4 sm:rounded-[3px]"
		onclick={onClose}
	>
		<X size={15} />
	</button>

	{#if hasPrev}
		<button
			type="button"
			aria-label="上一张"
			title="上一张 (←)"
			class="absolute left-2 top-1/2 z-10 -translate-y-1/2 rounded-full border border-white/12 bg-ink-950/80 p-2 text-white/70 backdrop-blur-md transition-all hover:border-jade-400/35 hover:bg-jade-500/14 hover:text-jade-200 sm:left-3 sm:p-2.5"
			onclick={onPrev}
		>
			<ChevronLeft size={18} />
		</button>
	{/if}

	{#if hasNext}
		<button
			type="button"
			aria-label="下一张"
			title="下一张 (→)"
			class="absolute right-2 top-1/2 z-10 -translate-y-1/2 rounded-full border border-white/12 bg-ink-950/80 p-2 text-white/70 backdrop-blur-md transition-all hover:border-jade-400/35 hover:bg-jade-500/14 hover:text-jade-200 sm:right-3 sm:p-2.5"
			onclick={onNext}
		>
			<ChevronRight size={18} />
		</button>
	{/if}

	<div
		class="media-transform"
		style="transform: translate({tx}px, {ty}px) rotate({rotation}deg) scale({scale}); transition: transform {dragging
			? 0
			: 180}ms cubic-bezier(0.4, 0, 0.2, 1);"
	>
		<div
			class="media-frame"
			data-thumb-ready={thumbReady ? 'true' : 'false'}
			data-original-ready={(hasDedicatedThumb(item) ? highres.rendered : thumbReady)
				? 'true'
				: 'false'}
			style={frameStyle}
		>
			<div class="media-backdrop" style={backdropStyle}></div>
			<img
				bind:this={thumbEl}
				src={getMediaThumbSrc(item)}
				alt={item.alt ?? ''}
				class="media-layer media-thumb"
				class:media-layer-ready={thumbReady}
				class:media-layer-hidden={highres.rendered}
				draggable={false}
				loading="eager"
				decoding="sync"
				fetchpriority="high"
				onload={onThumbLoad}
			/>
			{#if highres.blobUrl}
				<img
					src={highres.blobUrl}
					alt={item.alt ?? ''}
					class="media-layer media-original"
					class:media-layer-ready={highres.rendered}
					draggable={false}
					decoding="async"
					onload={onOriginalLoad}
				/>
			{/if}
		</div>
	</div>

	{#if upgrading}
		<div class="absolute inset-x-0 bottom-0 z-20 h-[2px] bg-white/8" aria-hidden="true">
			<div
				class="h-full bg-jade-400 transition-[width] duration-200 ease-out"
				class:animate-pulse={highres.totalBytes <= 0}
				style="width: {progressWidth}%"
			></div>
		</div>
		<span
			class="absolute bottom-3 left-3 z-20 font-mono text-[10px] tracking-widest text-white/35 sm:left-4"
		>
			{progressLabel}
		</span>
	{/if}

	<div
		class="absolute bottom-4 left-1/2 z-10 flex w-[calc(100%-1.25rem)] max-w-max -translate-x-1/2 items-center justify-center gap-0.5 rounded-full border border-white/8 bg-ink-900/80 px-2 py-1.5 backdrop-blur-xl sm:w-auto sm:rounded-[3px] sm:px-2.5 sm:py-1"
	>
		<button
			type="button"
			class="rounded-[3px] p-1.5 text-white/40 transition-colors hover:bg-jade-500/12 hover:text-jade-300"
			onclick={zoomOut}
			title="缩小 (-)"
			aria-label="缩小"
		>
			<ZoomOut size={14} />
		</button>
		<button
			type="button"
			class="min-w-[40px] px-1 text-center font-mono text-[11px] font-semibold text-white/50 transition-colors hover:text-white"
			onclick={resetView}
			title="重置 (0)"
		>
			{zoomPercent}%
		</button>
		<button
			type="button"
			class="rounded-[3px] p-1.5 text-white/40 transition-colors hover:bg-jade-500/12 hover:text-jade-300"
			onclick={zoomIn}
			title="放大 (+)"
			aria-label="放大"
		>
			<ZoomIn size={14} />
		</button>
		<div class="mx-1 h-4 w-px bg-white/10"></div>
		<button
			type="button"
			class="rounded-[3px] p-1.5 text-white/40 transition-colors hover:bg-jade-500/12 hover:text-jade-300"
			onclick={rotateCW}
			title="旋转 (R)"
			aria-label="旋转"
		>
			<RotateCw size={14} />
		</button>
		<button
			type="button"
			class="rounded-[3px] p-1.5 text-white/40 transition-colors hover:bg-jade-500/12 hover:text-jade-300"
			onclick={resetView}
			title="适合大小"
			aria-label="适合大小"
		>
			<Maximize2 size={14} />
		</button>
		<div class="mx-1 h-4 w-px bg-white/10"></div>
		<span class="px-1.5 font-mono text-[10px] tracking-widest text-white/25">
			{index + 1} / {total}
		</span>
	</div>
</div>

<style>
	.media-transform {
		will-change: transform;
	}
	/*
	 * The frame always fills the stage content box along one axis: either the
	 * full width, or the full height scaled by the image ratio. The stage
	 * padding already reserves the room for the close button and the toolbar,
	 * so nothing is subtracted twice here. Before hydration the viewport units
	 * act as the fallback, which keeps a server-rendered lightbox usable.
	 */
	.media-frame {
		position: relative;
		display: grid;
		place-items: center;
		isolation: isolate;
		overflow: hidden;
		border-radius: 3px;
		aspect-ratio: var(--ratio, 1.5);
		width: min(
			var(--stage-w, calc(100vw - 1.25rem)),
			calc(var(--stage-h, calc(100svh - 9rem)) * var(--ratio, 1.5))
		);
	}
	.media-backdrop {
		grid-area: 1 / 1;
		width: 100%;
		height: 100%;
		pointer-events: none;
		transition:
			opacity 0.55s cubic-bezier(0.4, 0, 0.2, 1),
			transform 0.8s cubic-bezier(0.23, 1, 0.32, 1);
	}
	.media-layer {
		grid-area: 1 / 1;
		display: block;
		width: 100%;
		height: 100%;
		object-fit: contain;
		pointer-events: none;
		user-select: none;
		transition:
			opacity 0.45s cubic-bezier(0.4, 0, 0.2, 1),
			filter 0.75s cubic-bezier(0.23, 1, 0.32, 1),
			transform 0.75s cubic-bezier(0.23, 1, 0.32, 1);
		will-change: opacity, filter, transform;
	}
	.media-thumb {
		z-index: 1;
		opacity: 0;
		filter: blur(28px) saturate(1.12);
		transform: scale(1.035);
	}
	.media-original {
		z-index: 2;
		opacity: 0;
	}
	.media-layer-ready {
		opacity: 1;
		filter: blur(0);
		transform: scale(1);
	}
	.media-layer-hidden {
		opacity: 0;
	}
	.media-frame[data-thumb-ready='true'] .media-backdrop {
		opacity: 0;
		transform: scale(1.03);
	}
	.media-frame[data-original-ready='true'] .media-backdrop {
		opacity: 0;
		transform: scale(1.06);
	}
</style>
