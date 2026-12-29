<script lang="ts">
	import { browser } from '$app/env';
	import type { AppWatermarkGlyph } from '#lib/features/owner-status/app-watermarks.ts';

	let {
		process = '',
		category = '',
		size = 'lg'
	}: {
		process?: string;
		category?: string;
		size?: 'lg' | 'sm';
	} = $props();

	let resolver = $state<((p?: string, c?: string) => AppWatermarkGlyph) | null>(null);

	$effect(() => {
		if (!browser || resolver) return;
		let alive = true;
		import('#lib/features/owner-status/app-watermarks.ts')
			.then((mod) => {
				if (alive) resolver = mod.resolveAppWatermark;
			})
			.catch(() => {
				// 懒加载失败时静默降级为无底纹
			});
		return () => {
			alive = false;
		};
	});

	const glyph = $derived(resolver ? resolver(process, category) : null);
</script>

{#if glyph}
	<div
		aria-hidden="true"
		class="app-watermark pointer-events-none absolute inset-0 overflow-hidden select-none"
		class:is-sm={size === 'sm'}
	>
		<div class="watermark-mask absolute">
			<!-- 下偏移 1px 亮色折光层：形成无墨压印 / 磨砂玻璃蚀刻的微浮雕质感 -->
			<svg
				viewBox={glyph.viewBox}
				class="watermark-svg watermark-highlight absolute inset-0 h-full w-full"
				fill="none"
			>
				{#each glyph.paths as d (d)}
					{#if glyph.mode === 'fill'}
						<path {d} fill="currentColor" />
					{:else}
						<path
							{d}
							stroke="currentColor"
							stroke-width="1.35"
							stroke-linecap="round"
							stroke-linejoin="round"
						/>
					{/if}
				{/each}
			</svg>

			<!-- 主压印暗面层 -->
			<svg
				viewBox={glyph.viewBox}
				class="watermark-svg watermark-body relative h-full w-full"
				fill="none"
			>
				{#each glyph.paths as d (d)}
					{#if glyph.mode === 'fill'}
						<path {d} fill="currentColor" />
					{:else}
						<path
							{d}
							stroke="currentColor"
							stroke-width="1.35"
							stroke-linecap="round"
							stroke-linejoin="round"
						/>
					{/if}
				{/each}
			</svg>
		</div>
	</div>
{/if}

<style lang="postcss">
	@reference "$routes/layout.css";

	.watermark-mask {
		width: 82px;
		height: 82px;
		right: -10px;
		bottom: -16px;
		transform: rotate(-7deg);
		mask-image: linear-gradient(135deg, rgb(0 0 0 / 0.14) 0%, rgb(0 0 0 / 0.72) 48%, black 100%);
		-webkit-mask-image: linear-gradient(
			135deg,
			rgb(0 0 0 / 0.14) 0%,
			rgb(0 0 0 / 0.72) 48%,
			black 100%
		);
		transition:
			transform 520ms cubic-bezier(0.22, 1, 0.36, 1),
			opacity 360ms ease;
	}

	.app-watermark.is-sm .watermark-mask {
		width: 62px;
		height: 62px;
		right: -7px;
		bottom: -12px;
	}

	:global(.owner-glass-card:hover) .watermark-mask {
		transform: translate(-2px, -2px) rotate(-4deg);
	}

	.watermark-body {
		color: color-mix(in oklch, var(--color-ink-900) 9%, var(--color-jade-700) 3%);
	}

	.watermark-highlight {
		transform: translateY(1px);
		color: rgb(255 255 255 / 0.72);
	}

	:global(.dark) .watermark-body {
		color: color-mix(in oklch, white 10%, var(--color-jade-300) 4%);
	}

	:global(.dark) .watermark-highlight {
		transform: translateY(-1px);
		color: rgb(0 0 0 / 0.52);
	}

	@media (prefers-reduced-motion: reduce) {
		:global(.owner-glass-card:hover) .watermark-mask {
			transform: rotate(-7deg);
		}
	}
</style>
