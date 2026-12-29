<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Disc3 } from 'lucide-svelte';
	import type { OwnerStatusMedia } from '#lib/features/owner-status/types.ts';
	import { imageLazy } from '#lib/shared/actions/image-lazy.ts';
	import { formatMediaTime } from './MediaProgressBar.svelte';

	let {
		media,
		displayed = 0,
		duration = 0,
		layout = 'split',
		children
	}: {
		media: OwnerStatusMedia;
		displayed?: number;
		duration?: number;
		layout?: 'split' | 'strip';
		children?: Snippet;
	} = $props();

	const playing = $derived(media.state === 'playing');
	const paused = $derived(media.state === 'paused');

	let coverFailed = $state(false);
	$effect(() => {
		void media.thumbnail;
		coverFailed = false;
	});

	const showCover = $derived(Boolean(media.thumbnail) && !coverFailed);
	const hasTime = $derived(duration > 0);
</script>

{#if layout === 'strip'}
	<div class="media-glass-shelf relative overflow-hidden flex items-center gap-3 px-4 py-2.5">
		<div class="vinyl-stage relative h-[42px] w-[54px] flex-none">
			<div
				class="vinyl-slide vinyl-slide-sm absolute inset-y-[2px] left-0 aspect-square"
				class:is-out={playing}
				aria-hidden="true"
			>
				<div class="vinyl-disc h-full w-full rounded-full" class:is-playing={playing}></div>
			</div>

			<div
				class="relative z-10 h-full aspect-square overflow-hidden rounded-[2px] bg-ink-100 shadow-[2px_3px_10px_-3px_rgba(28,25,23,0.24)] ring-1 ring-ink-900/10 dark:bg-ink-800 dark:shadow-[2px_3px_12px_-2px_rgba(0,0,0,0.6)] dark:ring-white/12"
			>
				<div
					class="flex h-full w-full items-center justify-center text-ink-400/75 dark:text-ink-500/75"
				>
					<Disc3 class="h-4 w-4" strokeWidth={1.6} />
				</div>
				{#if showCover}
					{#key media.thumbnail}
						<img
							src={media.thumbnail}
							alt={media.title || '专辑封面'}
							width="42"
							height="42"
							decoding="async"
							use:imageLazy={{ src: media.thumbnail }}
							class="cover-img absolute inset-0 h-full w-full object-cover"
							onerror={() => (coverFailed = true)}
						/>
					{/key}
				{/if}
			</div>
		</div>

		<div class="min-w-0 flex-1">
			<div class="flex items-baseline justify-between gap-2">
				<p
					class="min-w-0 truncate font-sans text-[13px] font-medium text-ink-900 dark:text-ink-100"
				>
					{media.title || '未知曲目'}
				</p>
				{#if hasTime}
					<span
						class="shrink-0 font-mono text-[11px] leading-none tabular-nums {paused
							? 'text-ink-400/70 dark:text-ink-500/70'
							: 'text-ink-500 dark:text-ink-400'}"
					>
						{formatMediaTime(displayed)}<span class="opacity-45">/{formatMediaTime(duration)}</span>
					</span>
				{/if}
			</div>
			<p class="mt-0.5 truncate text-xs text-ink-500 dark:text-ink-400">
				{media.artist || '未知艺术家'}
			</p>
		</div>
	</div>
{:else}
	<div class="relative overflow-hidden">
		<!-- 复用已加载的专辑封面做静态色晕折射（零额外请求、无动画开销） -->
		{#if showCover}
			<div
				aria-hidden="true"
				class="media-ambient pointer-events-none absolute inset-0 overflow-hidden"
			>
				{#key media.thumbnail}
					<img
						src={media.thumbnail}
						alt=""
						decoding="async"
						draggable="false"
						use:imageLazy={{ src: media.thumbnail }}
						class="ambient-img h-full w-full scale-125 object-cover blur-2xl saturate-150"
					/>
				{/key}
			</div>
		{/if}

		<!-- 上层通透听觉区：左封套滑出黑胶 + 右正体曲目 -->
		<div class="media-top-row relative z-10 flex items-center gap-4 px-4 py-3.5">
			<div class="vinyl-stage vinyl-stage-lg relative h-[80px] w-[102px] flex-none">
				<div
					class="vinyl-slide absolute inset-y-[3px] left-0 aspect-square"
					class:is-out={playing}
					aria-hidden="true"
				>
					<div class="vinyl-disc h-full w-full rounded-full" class:is-playing={playing}></div>
				</div>

				<div
					class="relative z-10 h-full aspect-square overflow-hidden rounded-[2px] bg-ink-100 shadow-[3px_8px_18px_-5px_rgba(28,25,23,0.28)] ring-1 ring-ink-900/12 dark:bg-ink-800 dark:shadow-[3px_8px_20px_-4px_rgba(0,0,0,0.7)] dark:ring-white/15"
				>
					<div
						class="flex h-full w-full items-center justify-center bg-ink-100/80 text-ink-400/75 dark:bg-ink-800/80 dark:text-ink-500/75"
					>
						<Disc3 class="h-6 w-6" strokeWidth={1.5} />
					</div>
					{#if showCover}
						{#key media.thumbnail}
							<img
								src={media.thumbnail}
								alt={media.title || '专辑封面'}
								width="80"
								height="80"
								decoding="async"
								use:imageLazy={{ src: media.thumbnail }}
								class="cover-img absolute inset-0 h-full w-full object-cover"
								onerror={() => (coverFailed = true)}
							/>
						{/key}
					{/if}
					<span
						aria-hidden="true"
						class="pointer-events-none absolute inset-y-0 left-0 w-1 bg-gradient-to-r from-black/18 to-transparent"
					></span>
				</div>
			</div>

			<div class="min-w-0 flex-1">
				<p
					class="truncate font-sans text-[15px] font-medium leading-snug tracking-[-0.01em] text-ink-950 dark:text-ink-50"
				>
					{media.title || '未知曲目'}
				</p>
				<p class="mt-0.5 truncate text-xs text-ink-600 dark:text-ink-300">
					{media.artist || '未知艺术家'}
				</p>
				{#if hasTime}
					<p
						class="mt-2 font-mono text-[11px] leading-none tabular-nums {paused
							? 'text-ink-400/75 dark:text-ink-500/75'
							: 'text-ink-500 dark:text-ink-400'}"
					>
						{formatMediaTime(displayed)}<span class="mx-1 opacity-40">/</span>{formatMediaTime(
							duration
						)}
					</p>
				{/if}
			</div>
		</div>

		<!-- 下层磨砂玻璃切面：承载当前应用与备注（含右下角裁切 App 压印底纹） -->
		{#if children}
			<div class="media-glass-shelf relative z-10 overflow-hidden px-4 py-2.5">
				{@render children()}
			</div>
		{/if}
	</div>
{/if}

<style lang="postcss">
	@reference "$routes/layout.css";

	.cover-img {
		transition:
			opacity 360ms cubic-bezier(0.22, 1, 0.36, 1),
			transform 420ms cubic-bezier(0.22, 1, 0.36, 1);
	}

	.cover-img:global([data-loaded='false']) {
		opacity: 0;
		transform: scale(1.04);
	}

	.ambient-img {
		opacity: 0.22;
		transition: opacity 480ms ease;
	}

	:global(.dark) .ambient-img {
		opacity: 0.26;
	}

	.ambient-img:global([data-loaded='false']) {
		opacity: 0;
	}

	.media-ambient {
		mask-image: radial-gradient(
			95% 110% at 14% 25%,
			black 0%,
			rgb(0 0 0 / 0.4) 48%,
			transparent 82%
		);
		-webkit-mask-image: radial-gradient(
			95% 110% at 14% 25%,
			black 0%,
			rgb(0 0 0 / 0.4) 48%,
			transparent 82%
		);
	}

	.media-glass-shelf {
		background: color-mix(in oklch, var(--color-paper) 54%, var(--color-ink-100) 24%);
		border-top: 1px solid color-mix(in oklch, var(--color-ink-900) 7%, transparent);
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.68);
	}

	:global(.dark) .media-glass-shelf {
		background: color-mix(in oklch, var(--color-ink-950) 52%, transparent);
		border-top: 1px solid rgb(255 255 255 / 0.07);
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.07);
	}

	/* 物理黑胶封套：使用原生 CSS linear() 轻微弹性曲线，播放滑出旋转、暂停顺滑收回定格 */
	.vinyl-slide {
		transform: translateX(4px);
		transition: transform 620ms
			linear(
				0,
				0.015 1.5%,
				0.07 3.5%,
				0.26 8%,
				0.64 15%,
				0.89 22%,
				1.01 31%,
				1.035 40%,
				1.012 58%,
				1.002 76%,
				1
			);
	}

	.vinyl-slide.is-out {
		transform: translateX(24px);
	}

	.vinyl-slide-sm {
		transform: translateX(2px);
	}

	.vinyl-slide-sm.is-out {
		transform: translateX(12px);
	}

	.vinyl-disc {
		background:
			radial-gradient(
				circle at center,
				var(--color-paper) 0 11%,
				var(--color-jade-700) 11.5% 23%,
				#1c1917 24% 25.5%,
				transparent 26%
			),
			conic-gradient(
				from 20deg,
				rgb(255 255 255 / 0.14) 0deg 24deg,
				transparent 54deg 175deg,
				rgb(255 255 255 / 0.1) 200deg 224deg,
				transparent 255deg 360deg
			),
			repeating-radial-gradient(
				circle at center,
				#1a1817 0px,
				#1a1817 1.5px,
				#2d2a28 2px,
				#1a1817 3px
			);
		box-shadow: 0 3px 10px -2px rgb(0 0 0 / 0.35);
		animation: vinyl-spin 18s linear infinite;
		animation-play-state: paused;
	}

	:global(.dark) .vinyl-disc {
		background:
			radial-gradient(
				circle at center,
				var(--color-ink-900) 0 11%,
				var(--color-jade-500) 11.5% 23%,
				#141210 24% 25.5%,
				transparent 26%
			),
			conic-gradient(
				from 20deg,
				rgb(255 255 255 / 0.16) 0deg 24deg,
				transparent 54deg 175deg,
				rgb(255 255 255 / 0.11) 200deg 224deg,
				transparent 255deg 360deg
			),
			repeating-radial-gradient(
				circle at center,
				#121110 0px,
				#121110 1.5px,
				#262321 2px,
				#121110 3px
			);
	}

	.vinyl-disc.is-playing {
		animation-play-state: running;
		will-change: transform;
	}

	@container status-card (max-width: 345px) {
		.media-top-row {
			gap: 0.75rem;
		}

		.vinyl-stage-lg {
			height: 68px;
			width: 86px;
		}

		.vinyl-slide.is-out {
			transform: translateX(18px);
		}
	}

	@keyframes vinyl-spin {
		to {
			transform: rotate(360deg);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.vinyl-disc {
			animation: none;
			will-change: auto;
		}
	}
</style>
