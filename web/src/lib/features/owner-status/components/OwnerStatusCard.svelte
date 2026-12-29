<script lang="ts">
	import { ownerStatusStore } from '#lib/features/owner-status/store.svelte.ts';
	import type { OwnerStatus } from '#lib/features/owner-status/types.ts';
	import { createTicker } from '#lib/shared/dom/ticker.ts';
	import AppWatermark from './AppWatermark.svelte';
	import GameCard from './GameCard.svelte';
	import MediaCard from './MediaCard.svelte';
	import MediaProgressBar from './MediaProgressBar.svelte';

	let {
		variant = 'popover',
		status: statusOverride = undefined
	}: {
		variant?: 'popover' | 'inline';
		status?: OwnerStatus;
	} = $props();

	const status = $derived(statusOverride ?? ownerStatusStore.status);
	const isOnline = $derived(status.ok === 1);
	const adminPanelOnline = $derived(status.adminPanelOnline === true);
	const media = $derived(status.media ?? null);
	const hasMedia = $derived(
		Boolean(media) && Boolean(media?.title || media?.artist || media?.thumbnail)
	);
	const isGame = $derived(status.category === 'game');
	const isMusic = $derived(status.category === 'music');

	// 相对时间，每 10s 刷新一次
	let relativeNow = $state(Date.now());
	const clock = createTicker(() => {
		relativeNow = Date.now();
	}, 10_000);
	$effect(() => {
		clock.start();
		return clock.stop;
	});

	function formatRelative(timestamp?: number): string {
		if (!timestamp || !Number.isFinite(timestamp) || timestamp <= 0) return '未知';
		const diffSec = Math.max(0, Math.floor(relativeNow / 1000 - timestamp));
		if (diffSec < 15) return '刚刚';
		if (diffSec < 60) return `${diffSec} 秒前`;
		const diffMin = Math.floor(diffSec / 60);
		if (diffMin < 60) return `${diffMin} 分钟前`;
		return new Date(timestamp * 1000).toLocaleTimeString('zh-CN', {
			hour: '2-digit',
			minute: '2-digit',
			hour12: false
		});
	}

	const lastActiveText = $derived(formatRelative(status.timestamp));

	// 媒体播放进度：仅在在线且播放中时启动单个 500ms ticker，供时间读数与底边进度线共享
	const mediaDuration = $derived(Math.max(0, Number(media?.duration) || 0));
	const mediaBasePosition = $derived(Math.max(0, Number(media?.position) || 0));
	const mediaPlaying = $derived(media?.state === 'playing');
	const mediaBaseTime = $derived(
		status.timestamp && Number.isFinite(status.timestamp) && status.timestamp > 0
			? status.timestamp
			: Math.floor(relativeNow / 1000)
	);

	let mediaNow = $state(Date.now());
	const mediaTicker = createTicker(() => {
		mediaNow = Date.now();
	}, 500);

	$effect(() => {
		if (isOnline && hasMedia && mediaPlaying && mediaDuration > 0) {
			mediaNow = Date.now();
			mediaTicker.start();
			return mediaTicker.stop;
		}
	});

	const mediaDisplayed = $derived.by(() => {
		if (mediaDuration <= 0) return 0;
		const elapsed = mediaPlaying ? Math.max(0, mediaNow / 1000 - mediaBaseTime) : 0;
		return Math.min(mediaBasePosition + elapsed, mediaDuration);
	});

	const headerStatusText = $derived.by(() => {
		if (!isOnline) return '暂时离线';
		if (isGame) return '正在游玩';
		if (hasMedia && mediaPlaying) return '听歌中';
		return '此刻在线';
	});

	const showMediaActivityShelf = $derived(
		Boolean((status.process && !isMusic) || status.extend?.trim())
	);

	// 轻量指针折光坐标：直接写 CSS 变量，不触发 Svelte 状态重渲染
	function handlePointerMove(e: PointerEvent) {
		const el = e.currentTarget as HTMLElement;
		const rect = el.getBoundingClientRect();
		el.style.setProperty('--mx', `${e.clientX - rect.left}px`);
		el.style.setProperty('--my', `${e.clientY - rect.top}px`);
	}

	function handlePointerLeave(e: PointerEvent) {
		const el = e.currentTarget as HTMLElement;
		el.style.removeProperty('--mx');
		el.style.removeProperty('--my');
	}
</script>

{#snippet content()}
	<!-- mask-composite: exclude 精准 1px 玻璃边缘折光高光（仅悬停点亮） -->
	<span
		aria-hidden="true"
		class="glass-pointer-border pointer-events-none absolute inset-0 z-20 rounded-[inherit]"
	></span>

	<!-- 顶层轻磨砂眉栏：统一交代站长场景状态、活跃时间与管理后台在线态 -->
	<div class="glass-header-bar px-4 {isOnline ? 'py-2.5' : 'py-2'}">
		<div class="flex items-center justify-between gap-3 text-[11px] leading-none">
			<div class="flex min-w-0 items-center gap-1.5">
				<span
					class="font-medium {isOnline
						? 'text-ink-800 dark:text-ink-100'
						: 'text-ink-500 dark:text-ink-400'}"
				>
					{headerStatusText}
				</span>
				<span class="text-ink-300 dark:text-ink-600">·</span>
				<span class="truncate font-mono tabular-nums text-ink-400 dark:text-ink-500">
					{lastActiveText}
				</span>
			</div>

			<span
				class="shrink-0 font-mono {adminPanelOnline
					? 'text-jade-700 dark:text-jade-400'
					: 'text-ink-400/85 dark:text-ink-500'}"
			>
				{adminPanelOnline ? '管理后台在线' : '管理后台离线'}
			</span>
		</div>

		{#if isOnline}
			<p class="mt-1.5 font-serif text-xs leading-relaxed text-ink-600 dark:text-ink-300">
				站长在线中，谢谢你刚好路过这里
			</p>
		{/if}
	</div>

	{#if isOnline && isGame && status.process}
		<GameCard process={status.process} game={status.game ?? null} extend={status.extend ?? ''} />

		{#if hasMedia && media}
			<MediaCard {media} displayed={mediaDisplayed} duration={mediaDuration} layout="strip" />
		{/if}
	{:else if isOnline && hasMedia && media}
		{#if showMediaActivityShelf}
			<MediaCard {media} displayed={mediaDisplayed} duration={mediaDuration} layout="split">
				<AppWatermark process={status.process} category={status.category} size="sm" />
				<div class="relative z-10 pr-10">
					{#if status.process && !isMusic}
						<p class="truncate text-[13px] font-medium text-ink-800 dark:text-ink-200">
							{status.process}
						</p>
					{/if}
					{#if status.extend}
						<p
							class="{status.process && !isMusic
								? 'mt-1'
								: ''} line-clamp-2 text-xs leading-[1.6] text-ink-500 dark:text-ink-400"
						>
							{status.extend}
						</p>
					{/if}
				</div>
			</MediaCard>
		{:else}
			<MediaCard {media} displayed={mediaDisplayed} duration={mediaDuration} layout="split" />
		{/if}
	{:else if isOnline}
		<div class="relative overflow-hidden px-4 py-4">
			<AppWatermark process={status.process} category={status.category} size="lg" />
			<div class="relative z-10 pr-12">
				<p
					class="truncate font-sans text-[16px] font-medium leading-snug tracking-[-0.01em] text-ink-900 dark:text-ink-50"
				>
					{status.process || '未知应用'}
				</p>
				{#if status.extend}
					<p class="mt-1.5 text-xs leading-[1.65] text-ink-500 dark:text-ink-400">
						{status.extend}
					</p>
				{/if}
			</div>
		</div>
	{:else}
		<div class="relative overflow-hidden px-4 py-5">
			<AppWatermark category="offline" size="lg" />
			<div class="relative z-10 pr-14">
				<p
					class="font-sans text-[15px] font-medium leading-snug tracking-[-0.01em] text-ink-800 dark:text-ink-100"
				>
					站长离线中，大概正在现实世界摸鱼
				</p>
				<p class="mt-1.5 text-xs leading-[1.65] text-ink-500 dark:text-ink-400">
					{#if lastActiveText !== '未知'}
						上次活跃于 {lastActiveText}，期待下一次与你的邂逅
					{:else}
						期待下一次与你的邂逅
					{/if}
				</p>
			</div>
		</div>
	{/if}

	{#if isOnline && hasMedia && mediaDuration > 0}
		<MediaProgressBar displayed={mediaDisplayed} duration={mediaDuration} playing={mediaPlaying} />
	{/if}
{/snippet}

<div
	role="region"
	aria-label="站长实时状态"
	class="owner-glass-card relative overflow-hidden rounded-default"
	class:is-inline={variant === 'inline'}
	onpointermove={handlePointerMove}
	onpointerleave={handlePointerLeave}
>
	{@render content()}
</div>

<style lang="postcss">
	@reference "$routes/layout.css";

	/* 现代磨砂玻璃容器：容器查询 + oklch 半透明纸墨底 + 顶边折光高光 + 层次投影 */
	.owner-glass-card {
		container-type: inline-size;
		container-name: status-card;
		background: color-mix(in oklch, var(--color-paper) 78%, transparent);
		-webkit-backdrop-filter: blur(22px) saturate(145%);
		backdrop-filter: blur(22px) saturate(145%);
		border: 1px solid color-mix(in oklch, var(--color-ink-900) 9%, transparent);
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.8),
			0 20px 44px -14px rgb(28 25 23 / 0.14),
			0 2px 8px -2px rgb(28 25 23 / 0.05);
	}

	.owner-glass-card.is-inline {
		background: color-mix(in oklch, var(--color-paper) 84%, transparent);
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.72),
			0 4px 16px -6px rgb(28 25 23 / 0.06);
	}

	:global(.dark) .owner-glass-card {
		background: color-mix(in oklch, var(--color-ink-900) 76%, transparent);
		border: 1px solid rgb(255 255 255 / 0.1);
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.12),
			0 24px 48px -12px rgb(0 0 0 / 0.58);
	}

	:global(.dark) .owner-glass-card.is-inline {
		background: color-mix(in oklch, var(--color-ink-900) 82%, transparent);
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.08);
	}

	/* 仅在 1px 边缘生效的光标折光高光（mask-composite: exclude） */
	.glass-pointer-border {
		padding: 1px;
		opacity: 0;
		background: radial-gradient(
			180px circle at var(--mx, -200px) var(--my, -200px),
			color-mix(in oklch, var(--color-jade-500) 55%, white),
			color-mix(in oklch, var(--color-jade-500) 18%, transparent) 46%,
			transparent 74%
		);
		-webkit-mask-image: linear-gradient(#000 0 0), linear-gradient(#000 0 0);
		-webkit-mask-clip: content-box, border-box;
		-webkit-mask-origin: content-box, border-box;
		-webkit-mask-composite: xor;
		mask-image: linear-gradient(#000 0 0), linear-gradient(#000 0 0);
		mask-clip: content-box, border-box;
		mask-origin: content-box, border-box;
		mask-composite: exclude;
		transition: opacity 280ms ease;
	}

	:global(.dark) .glass-pointer-border {
		background: radial-gradient(
			180px circle at var(--mx, -200px) var(--my, -200px),
			color-mix(in oklch, var(--color-jade-400) 65%, white),
			color-mix(in oklch, var(--color-jade-400) 20%, transparent) 46%,
			transparent 74%
		);
	}

	.owner-glass-card:hover .glass-pointer-border {
		opacity: 1;
	}

	.glass-header-bar {
		background: color-mix(in oklch, var(--color-ink-100) 48%, transparent);
		border-bottom: 1px solid color-mix(in oklch, var(--color-ink-900) 6%, transparent);
		box-shadow: inset 0 -1px 0 rgb(255 255 255 / 0.45);
	}

	:global(.dark) .glass-header-bar {
		background: color-mix(in oklch, var(--color-ink-950) 40%, transparent);
		border-bottom: 1px solid rgb(255 255 255 / 0.06);
		box-shadow: none;
	}

	@media (prefers-reduced-motion: reduce) {
		.glass-pointer-border {
			display: none;
		}
	}
</style>
