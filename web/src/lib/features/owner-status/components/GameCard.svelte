<script lang="ts">
	import type { OwnerStatusGame } from '#lib/features/owner-status/types.ts';
	import { gameCatalogStore } from '#lib/features/owner-status/game-catalog.svelte.ts';
	import { imageLazy } from '#lib/shared/actions/image-lazy.ts';

	let {
		process,
		game = null,
		extend = ''
	}: {
		process: string;
		game?: OwnerStatusGame | null;
		extend?: string;
	} = $props();

	const DEFAULT_ACCENT = '#0d9488';

	type CardData = {
		name: string;
		slogan: string;
		desc: string;
		accent: string;
		headerImage?: string;
		url?: string;
	};

	// 上报端规则里维护的游戏信息优先；没配才懒查服务端兜底源（Steam）。
	// 卡片标题与搜索关键词优先用规则里配置的游戏标准名，回退到 process 显示名。
	const gameName = $derived((game?.name ?? '').trim() || process);

	const hasReporterGame = $derived(
		Boolean(
			game && (game.name || game.cover || game.slogan || game.desc || game.accent || game.url)
		)
	);

	$effect(() => {
		if (!hasReporterGame && gameName.trim()) {
			gameCatalogStore.ensure(gameName);
		}
	});

	const lookup = $derived(gameCatalogStore.get(gameName));

	const card = $derived.by<CardData | 'loading'>(() => {
		if (hasReporterGame && game) {
			return {
				name: gameName,
				slogan: game.slogan ?? '',
				desc: game.desc ?? '',
				accent: game.accent || DEFAULT_ACCENT,
				headerImage: game.cover || undefined,
				url: game.url || undefined
			};
		}
		if (lookup.status === 'done' && lookup.data.found) {
			return {
				name: lookup.data.name || gameName,
				slogan: '',
				desc: lookup.data.shortDescription ?? '',
				accent: DEFAULT_ACCENT,
				headerImage: lookup.data.headerImage,
				url: lookup.data.storeUrl
			};
		}
		if (lookup.status === 'idle' || lookup.status === 'loading') {
			return 'loading';
		}
		return {
			name: gameName,
			slogan: '',
			desc: '',
			accent: DEFAULT_ACCENT
		};
	});

	let imageFailed = $state(false);
	$effect(() => {
		void (card !== 'loading' ? card.headerImage : undefined);
		imageFailed = false;
	});

	const hasCover = $derived(card !== 'loading' && Boolean(card.headerImage) && !imageFailed);
	const bodyText = $derived.by(() => {
		if (card === 'loading') return extend.trim();
		return extend.trim() || card.desc.trim();
	});

	const edgeGradientId = $props.id();
</script>

{#if card === 'loading'}
	<div class="px-4 py-3.5" aria-busy="true" aria-label="正在加载游戏信息">
		<p
			class="truncate font-sans text-[16px] font-medium leading-snug tracking-[-0.01em] text-ink-900 dark:text-ink-50"
		>
			{gameName}
		</p>
		<div class="mt-2.5 h-3 w-3/4 rounded-[2px] bg-ink-200/65 dark:bg-ink-800/80"></div>
		<div class="mt-1.5 h-3 w-1/2 rounded-[2px] bg-ink-200/45 dark:bg-ink-800/55"></div>
	</div>
{:else if hasCover}
	<svelte:element
		this={card.url ? 'a' : 'div'}
		href={card.url}
		target={card.url ? '_blank' : undefined}
		rel={card.url ? 'noreferrer noopener' : undefined}
		style="--game-accent: {card.accent};"
		class="game-hero group/game relative block min-h-[156px] overflow-hidden"
	>
		<!-- 加载完成前的静默底色，避免大图逐行刷新露出扫描线 -->
		<div aria-hidden="true" class="game-fallback-wash pointer-events-none absolute inset-0"></div>

		<!-- 全幅横幅原画 -->
		{#key card.headerImage}
			<img
				src={card.headerImage}
				alt={card.name}
				decoding="async"
				use:imageLazy={{ src: card.headerImage }}
				class="game-cover absolute inset-0 h-full w-full object-cover object-left"
				onerror={() => (imageFailed = true)}
			/>
		{/key}

		<!-- 现代 CSS 斜切高透毛玻璃切面：clip-path 切出清晰的玻璃边界，直接折射背后色彩与光影 -->
		<div
			class="game-glass-slab pointer-events-none absolute inset-y-0 right-0 w-[68%]"
			aria-hidden="true"
		>
			<!-- 与 clip-path(13% 0 → 0% 100%) 严格同斜率的 1px 玻璃折光亮线 -->
			<svg
				viewBox="0 0 100 100"
				preserveAspectRatio="none"
				class="pointer-events-none absolute inset-0 h-full w-full"
			>
				<defs>
					<linearGradient id="glass-seam-{edgeGradientId}" x1="0" y1="0" x2="0" y2="1">
						<stop offset="0%" stop-color="white" stop-opacity="0.72" />
						<stop offset="48%" stop-color="white" stop-opacity="0.28" />
						<stop offset="100%" stop-color="white" stop-opacity="0.52" />
					</linearGradient>
				</defs>
				<line
					x1="13"
					y1="0"
					x2="0"
					y2="100"
					stroke="url(#glass-seam-{edgeGradientId})"
					stroke-width="1.25"
					vector-effect="non-scaling-stroke"
				/>
			</svg>
		</div>

		<!-- 右侧斜切磨砂玻璃上的正体排版 -->
		<div
			class="game-content relative z-10 ml-auto flex min-h-[156px] w-[59%] flex-col justify-center py-4 pl-4 pr-4"
		>
			<div class="flex items-baseline justify-between gap-2">
				<p
					class="game-title min-w-0 truncate font-sans text-[16px] font-medium leading-snug tracking-[-0.01em] text-ink-950 transition-colors duration-300 dark:text-white {card.url
						? 'group-hover/game:text-jade-800 dark:group-hover/game:text-jade-300'
						: ''}"
				>
					{card.name}
				</p>
				{#if card.url}
					<span
						aria-hidden="true"
						class="shrink-0 font-mono text-xs leading-none text-ink-700 opacity-75 transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] group-hover/game:translate-x-0.5 group-hover/game:-translate-y-0.5 group-hover/game:text-jade-800 group-hover/game:opacity-100 dark:text-white/80 dark:group-hover/game:text-jade-300"
					>
						↗
					</span>
				{/if}
			</div>

			{#if card.slogan}
				<p class="game-slogan mt-1.5 font-serif text-xs font-medium leading-relaxed">
					{card.slogan}
				</p>
			{/if}

			{#if bodyText}
				<p
					class="game-body mt-1.5 line-clamp-2 text-xs leading-[1.6] text-ink-800 dark:text-white/80"
				>
					{bodyText}
				</p>
			{/if}
		</div>
	</svelte:element>
{:else}
	<svelte:element
		this={card.url ? 'a' : 'div'}
		href={card.url}
		target={card.url ? '_blank' : undefined}
		rel={card.url ? 'noreferrer noopener' : undefined}
		style="--game-accent: {card.accent};"
		class="game-fallback group/game relative block overflow-hidden"
	>
		<div aria-hidden="true" class="game-fallback-wash pointer-events-none absolute inset-0"></div>

		<div class="relative z-10 px-4 py-3.5">
			<div class="flex items-baseline justify-between gap-2">
				<p
					class="min-w-0 truncate font-sans text-[16px] font-medium leading-snug tracking-[-0.01em] text-ink-900 transition-colors duration-300 dark:text-ink-50 {card.url
						? 'group-hover/game:text-jade-700 dark:group-hover/game:text-jade-400'
						: ''}"
				>
					{card.name}
				</p>
				{#if card.url}
					<span
						aria-hidden="true"
						class="shrink-0 font-mono text-xs leading-none text-ink-400 opacity-65 transition-all duration-300 group-hover/game:translate-x-0.5 group-hover/game:-translate-y-0.5 group-hover/game:text-jade-700 group-hover/game:opacity-100 dark:group-hover/game:text-jade-400"
					>
						↗
					</span>
				{/if}
			</div>

			{#if card.slogan}
				<p class="game-slogan mt-1 font-serif text-xs font-medium leading-relaxed">
					{card.slogan}
				</p>
			{/if}

			{#if bodyText}
				<p class="mt-1.5 line-clamp-2 text-xs leading-[1.6] text-ink-500 dark:text-ink-400">
					{bodyText}
				</p>
			{/if}
		</div>
	</svelte:element>
{/if}

<style lang="postcss">
	@reference "$routes/layout.css";

	.game-cover {
		transition:
			opacity 420ms cubic-bezier(0.22, 1, 0.36, 1),
			transform 720ms cubic-bezier(0.22, 1, 0.36, 1);
	}

	.game-cover:global([data-loaded='false']) {
		opacity: 0;
		transform: scale(1.04);
	}

	.game-hero:hover .game-cover:global([data-loaded='true']) {
		transform: scale(1.06) translateX(-4px);
	}

	/* 真正的斜切高透磨砂玻璃面：低不透明度 oklch 玻璃 + 强饱和 backdrop-filter + 顶底折射棱光 */
	.game-glass-slab {
		clip-path: polygon(13% 0, 100% 0, 100% 100%, 0% 100%);
		background: linear-gradient(
			145deg,
			color-mix(in oklch, var(--color-paper) 54%, var(--game-accent) 10%) 0%,
			color-mix(in oklch, var(--color-paper) 64%, var(--game-accent) 7%) 100%
		);
		-webkit-backdrop-filter: blur(22px) saturate(190%) brightness(1.06);
		backdrop-filter: blur(22px) saturate(190%) brightness(1.06);
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.52);
		transition: transform 560ms
			linear(0, 0.02 2%, 0.18 6%, 0.62 14%, 0.89 22%, 1.01 32%, 1.028 42%, 1.006 64%, 1);
	}

	:global(.dark) .game-glass-slab {
		background: linear-gradient(
			145deg,
			color-mix(in oklch, var(--color-ink-950) 42%, var(--game-accent) 14%) 0%,
			color-mix(in oklch, var(--color-ink-950) 56%, var(--game-accent) 9%) 100%
		);
		-webkit-backdrop-filter: blur(24px) saturate(185%) brightness(0.9);
		backdrop-filter: blur(24px) saturate(185%) brightness(0.9);
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.16);
	}

	.game-hero:hover .game-glass-slab {
		transform: translateX(6px);
	}

	.game-title {
		text-shadow: 0 1px 0 rgb(255 255 255 / 0.35);
	}

	:global(.dark) .game-title {
		text-shadow: 0 1px 10px rgb(0 0 0 / 0.45);
	}

	.game-slogan {
		color: color-mix(in oklch, var(--game-accent) 68%, var(--color-ink-950));
	}

	:global(.dark) .game-slogan {
		color: color-mix(in oklch, var(--game-accent) 72%, #ffffff);
	}

	.game-fallback-wash {
		background: radial-gradient(
			120% 100% at 0% 0%,
			color-mix(in oklch, var(--game-accent) 11%, transparent),
			transparent 62%
		);
	}

	@container status-card (max-width: 345px) {
		.game-glass-slab {
			width: 74%;
		}

		.game-content {
			width: 65%;
			padding-left: 0.75rem;
			padding-right: 0.75rem;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.game-hero:hover .game-cover,
		.game-hero:hover .game-glass-slab {
			transform: none;
		}
	}
</style>
