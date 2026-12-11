<script lang="ts">
	import { untrack } from 'svelte';
	import type { SvmdComponentNode } from 'svmarkdown';
	import { browser } from '$app/environment';
	import MarkdownImage from './MarkdownImage.svelte';
	import {
		extractImageUrlsFromNodes,
		extractPlainTextFromNodes,
		extractUrlsFromBodyText
	} from '$lib/shared/markdown/component-body';

	let { node } = $props<{
		node?: SvmdComponentNode;
	}>();

	const height = $derived(node?.props?.height || '400px');
	const caption = $derived(node?.props?.caption || '');

	const urlList = $derived.by(() => {
		const fromImages = extractImageUrlsFromNodes(node?.children);
		if (fromImages.length) return fromImages;
		const bodyText = extractPlainTextFromNodes(node?.children);
		return extractUrlsFromBodyText(bodyText);
	});

	// 为循环滚动创建展示列表：[最后一个元素, ...原列表, 第一个元素]
	const displayList = $derived(
		urlList.length > 1 ? [urlList[urlList.length - 1], ...urlList, urlList[0]] : urlList
	);

	let scrollContainer = $state<HTMLDivElement | null>(null);
	let currentIndex = $state(0);
	let isJumping = false;
	let jumpFrame = 0;
	let settleTimer: ReturnType<typeof setTimeout> | null = null;
	let targetDisplayIndex: number | null = null;

	function clearJumpFrame() {
		if (!browser) return;
		if (jumpFrame) {
			cancelAnimationFrame(jumpFrame);
			jumpFrame = 0;
		}
	}

	function clearSettleTimer() {
		if (settleTimer !== null) {
			clearTimeout(settleTimer);
			settleTimer = null;
		}
	}

	function syncToDisplayIndex(displayIndex: number) {
		if (!scrollContainer) return;
		targetDisplayIndex = displayIndex;
		scrollContainer.scrollTo({
			left: displayIndex * scrollContainer.clientWidth,
			behavior: 'smooth'
		});
	}

	function jumpToRealIndex(realIndex: number) {
		if (!scrollContainer || urlList.length <= 1) return;

		clearJumpFrame();
		clearSettleTimer();
		targetDisplayIndex = null;
		isJumping = true;

		const targetLeft = (realIndex + 1) * scrollContainer.clientWidth;
		scrollContainer.style.scrollSnapType = 'none';
		scrollContainer.scrollTo({ left: targetLeft, behavior: 'auto' });

		jumpFrame = requestAnimationFrame(() => {
			if (!scrollContainer) return;
			scrollContainer.style.scrollSnapType = '';
			isJumping = false;
			jumpFrame = 0;
		});
	}

	function settleScroll() {
		clearSettleTimer();
		targetDisplayIndex = null;
		if (!scrollContainer || urlList.length <= 1 || isJumping) return;

		const { scrollLeft, clientWidth } = scrollContainer;
		if (!clientWidth) return;
		const index = Math.round(scrollLeft / clientWidth);

		if (index === 0) {
			currentIndex = urlList.length - 1;
			jumpToRealIndex(urlList.length - 1);
		} else if (index === displayList.length - 1) {
			currentIndex = 0;
			jumpToRealIndex(0);
		} else {
			currentIndex = index - 1;
		}
	}

	// 初始化及容器宽度变化时对齐真实位置（不追踪 currentIndex，避免打断平滑滚动）
	$effect(() => {
		const container = scrollContainer;
		const count = urlList.length;
		if (!container || count <= 1) {
			currentIndex = 0;
			return;
		}

		const initialIndex = untrack(() => Math.min(currentIndex, count - 1));
		currentIndex = initialIndex;
		jumpToRealIndex(initialIndex);

		if (!browser || typeof ResizeObserver === 'undefined') {
			return () => {
				clearJumpFrame();
				clearSettleTimer();
			};
		}

		let lastWidth = container.clientWidth;
		const observer = new ResizeObserver(() => {
			if (!scrollContainer) return;
			const nextWidth = scrollContainer.clientWidth;
			if (nextWidth > 0 && nextWidth !== lastWidth) {
				lastWidth = nextWidth;
				jumpToRealIndex(untrack(() => currentIndex));
			}
		});
		observer.observe(container);

		return () => {
			observer.disconnect();
			clearJumpFrame();
			clearSettleTimer();
		};
	});

	const scroll = (direction: 'left' | 'right') => {
		if (!scrollContainer || urlList.length <= 1 || isJumping) return;
		const { clientWidth } = scrollContainer;
		if (!clientWidth) return;

		let baseDisplayIndex =
			targetDisplayIndex ?? Math.round(scrollContainer.scrollLeft / clientWidth);

		// 若连点时正停在首/尾克隆帧，先瞬间归位到对应真实帧再继续平滑滚动
		if (direction === 'left' && baseDisplayIndex <= 0) {
			baseDisplayIndex = urlList.length;
			scrollContainer.scrollLeft = baseDisplayIndex * clientWidth;
		} else if (direction === 'right' && baseDisplayIndex >= displayList.length - 1) {
			baseDisplayIndex = 1;
			scrollContainer.scrollLeft = baseDisplayIndex * clientWidth;
		}

		const nextDisplayIndex = direction === 'left' ? baseDisplayIndex - 1 : baseDisplayIndex + 1;
		syncToDisplayIndex(nextDisplayIndex);
	};

	const handleScroll = () => {
		if (!scrollContainer || urlList.length <= 1 || isJumping) return;

		const { scrollLeft, clientWidth } = scrollContainer;
		if (!clientWidth) return;
		const index = Math.round(scrollLeft / clientWidth);

		if (index === 0) {
			currentIndex = urlList.length - 1;
		} else if (index === displayList.length - 1) {
			currentIndex = 0;
		} else {
			currentIndex = index - 1;
		}

		clearSettleTimer();
		settleTimer = setTimeout(settleScroll, 120);
	};
</script>

<div class="gallery-wrapper group not-prose my-10 w-full overflow-hidden">
	<div class="relative">
		<div
			bind:this={scrollContainer}
			onscroll={handleScroll}
			onscrollend={settleScroll}
			class="gallery-container scrollbar-hide flex w-full snap-x snap-mandatory overflow-x-auto"
			style="height: {height};"
		>
			{#each displayList as url, index (`${index}-${url}`)}
				<div
					class="flex h-full w-full shrink-0 snap-center items-center justify-center bg-ink-50/20 dark:bg-black/10"
				>
					<div
						class="h-full w-full overflow-hidden [&_.md-figure]:m-0 [&_.md-figure]:h-full [&_.md-img]:h-full [&_.md-img]:w-full [&_.md-img]:rounded-none [&_.md-img]:object-contain"
					>
						<MarkdownImage src={url} alt={String(caption)} />
					</div>
				</div>
			{:else}
				<div
					class="flex h-full w-full items-center justify-center rounded-lg border border-dashed border-ink-100 text-ink-400 dark:border-ink-900"
				>
					No images provided
				</div>
			{/each}
		</div>

		{#if urlList.length > 1}
			<button
				onclick={() => scroll('left')}
				class="absolute left-4 top-1/2 -translate-y-1/2 rounded-full border border-ink-200/50 bg-white/80 p-2.5 text-ink-900 opacity-0 shadow-xl backdrop-blur-sm transition-all group-hover:opacity-100 hover:scale-110 hover:bg-white hover:text-jade-600 dark:border-ink-700/50 dark:bg-ink-800/80 dark:text-ink-100 dark:hover:bg-ink-800 dark:hover:text-jade-400"
				aria-label="Previous"
			>
				<svg
					class="h-5 w-5"
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="2.5"
				>
					<path d="M15 18l-6-6 6-6" />
				</svg>
			</button>
			<button
				onclick={() => scroll('right')}
				class="absolute right-4 top-1/2 -translate-y-1/2 rounded-full border border-ink-200/50 bg-white/80 p-2.5 text-ink-900 opacity-0 shadow-xl backdrop-blur-sm transition-all group-hover:opacity-100 hover:scale-110 hover:bg-white hover:text-jade-600 dark:border-ink-700/50 dark:bg-ink-800/80 dark:text-ink-100 dark:hover:bg-ink-800 dark:hover:text-jade-400"
				aria-label="Next"
			>
				<svg
					class="h-5 w-5"
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="2.5"
				>
					<path d="M9 18l6-6-6-6" />
				</svg>
			</button>
		{/if}
	</div>

	<!-- 底部描述栏 -->
	<div class="mt-4 flex items-end justify-between gap-4 px-1">
		<div class="flex flex-col gap-0.5">
			<span
				class="text-[10px] font-bold uppercase tracking-[0.2em] text-jade-600 dark:text-jade-400"
			>
				{caption || 'Gallery'}
			</span>
			<span class="text-[10px] font-medium uppercase tracking-wider text-ink-400">
				{#if urlList.length > 1}
					{currentIndex + 1} / {urlList.length} Photos
				{:else}
					{urlList.length} Photos
				{/if}
			</span>
		</div>

		{#if urlList.length > 1}
			<div class="flex gap-1.5 pb-1">
				{#each urlList as url, i (`${i}-${url}`)}
					<button
						onclick={() => {
							if (!scrollContainer) return;
							syncToDisplayIndex(i + 1);
						}}
						class="h-1 rounded-full transition-all duration-300 {i === currentIndex
							? 'bg-jade-500 w-4'
							: 'bg-ink-200 dark:bg-ink-800 w-1 hover:bg-ink-300 dark:hover:bg-ink-700'}"
						aria-label="Go to image {i + 1}"
					></button>
				{/each}
			</div>
		{/if}
	</div>
</div>

<style>
	.scrollbar-hide::-webkit-scrollbar {
		display: none;
	}
	.scrollbar-hide {
		-ms-overflow-style: none;
		scrollbar-width: none;
	}
</style>
