<script lang="ts">
	import { ArrowRight, Pin } from 'lucide-svelte';
	import { pointerGlow } from '#lib/shared/actions/pointer-glow.ts';

	interface Props {
		href: string;
		title: string;
		/** Pre-formatted secondary text on the right, e.g. relative time. */
		time: string;
		isTop?: boolean;
		/** Accent family: jade for articles, cinnabar for moments. */
		accent?: 'jade' | 'cinnabar';
		/** Which edge carries the hover rule. */
		side?: 'left' | 'right';
	}

	let { href, title, time, isTop = false, accent = 'jade', side = 'left' }: Props = $props();
</script>

<a {href} use:pointerGlow class="home-list-item group" data-accent={accent} data-side={side}>
	<h3
		class="relative z-1 flex min-w-0 items-center gap-1.5 font-serif text-[15px] font-medium text-ink-900 dark:text-ink-100"
	>
		{#if isTop}
			<Pin
				size={10}
				strokeWidth={2}
				class="shrink-0 rotate-45 text-jade-600 dark:text-jade-400"
				aria-label="置顶"
			/>
		{/if}
		<span class="home-list-title block min-w-0 truncate">{title}</span>
	</h3>

	<span
		class="relative z-1 flex shrink-0 items-center gap-2 font-mono text-micro text-ink-400 dark:text-ink-500"
	>
		<span>{time}</span>
		<ArrowRight size={14} strokeWidth={1.7} class="home-list-arrow" />
	</span>
</a>

<style lang="postcss">
	@reference "$routes/layout.css";

	/* Hover layers: cursor halo, hairline border + soft lift, edge rule, accent title, arrow nudge.
	   Accent shades come from tokens, so dark mode only swaps --accent / --accent-glow. */
	.home-list-item {
		--accent: var(--color-jade-600);
		--accent-glow: color-mix(in srgb, var(--color-jade-500) 14%, transparent);
		position: relative;
		isolation: isolate;
		overflow: hidden;
		display: flex;
		width: 100%;
		min-width: 0;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 1rem;
		border: 1px solid transparent;
		border-radius: var(--radius-default);
		outline: none;
		transition:
			background-color var(--transition-duration-base) ease,
			border-color var(--transition-duration-base) ease,
			box-shadow var(--transition-duration-base) var(--ease-out-soft),
			transform var(--transition-duration-base) var(--ease-out-soft);
	}

	.home-list-item[data-accent='cinnabar'] {
		--accent: var(--color-cinnabar-600);
		--accent-glow: color-mix(in srgb, var(--color-cinnabar-500) 14%, transparent);
	}

	:global(.dark) .home-list-item {
		--accent: var(--color-jade-400);
		--accent-glow: color-mix(in srgb, var(--color-jade-400) 18%, transparent);
	}

	:global(.dark) .home-list-item[data-accent='cinnabar'] {
		--accent: var(--color-cinnabar-400);
		--accent-glow: color-mix(in srgb, var(--color-cinnabar-400) 20%, transparent);
	}

	/* Cursor-following halo (position fed by the pointerGlow action). */
	.home-list-item::before {
		content: '';
		position: absolute;
		inset: 0;
		z-index: -1;
		opacity: 0;
		pointer-events: none;
		background: radial-gradient(
			240px circle at var(--mouse-x, 50%) var(--mouse-y, 50%),
			var(--accent-glow),
			transparent 72%
		);
		transition: opacity var(--transition-duration-base) ease;
	}

	/* Edge rule: a soft-tipped accent line that grows from the center. */
	.home-list-item::after {
		content: '';
		position: absolute;
		top: 50%;
		left: 0;
		width: 2px;
		height: 0;
		border-radius: 1px;
		background: linear-gradient(
			180deg,
			transparent,
			color-mix(in srgb, var(--accent) 70%, transparent),
			var(--accent),
			color-mix(in srgb, var(--accent) 70%, transparent),
			transparent
		);
		transform: translateY(-50%);
		transition: height var(--transition-duration-base) var(--ease-out-soft);
	}

	.home-list-item[data-side='right']::after {
		left: auto;
		right: 0;
	}

	.home-list-title {
		transition: color var(--transition-duration-fast) ease;
	}

	.home-list-item :global(.home-list-arrow) {
		opacity: 0.55;
		transition:
			transform var(--transition-duration-base) var(--ease-out-soft),
			opacity var(--transition-duration-fast) ease,
			color var(--transition-duration-fast) ease;
	}

	.home-list-item:hover,
	.home-list-item:focus-visible {
		background-color: color-mix(in srgb, var(--color-ink-50) 70%, transparent);
		border-color: color-mix(in srgb, var(--color-ink-800) 8%, transparent);
		box-shadow:
			0 2px 8px rgb(28 25 23 / 0.05),
			0 1px 3px rgb(28 25 23 / 0.1);
		transform: translateY(-1px);
	}

	:global(.dark) .home-list-item:hover,
	:global(.dark) .home-list-item:focus-visible {
		background-color: color-mix(in srgb, var(--color-ink-800) 55%, transparent);
		border-color: color-mix(in srgb, var(--color-ink-200) 12%, transparent);
		box-shadow: 0 10px 30px -12px rgb(0 0 0 / 0.45);
	}

	.home-list-item:hover::before,
	.home-list-item:focus-visible::before {
		opacity: 1;
	}

	.home-list-item:hover::after,
	.home-list-item:focus-visible::after {
		height: 24px;
	}

	.home-list-item:hover .home-list-title,
	.home-list-item:focus-visible .home-list-title {
		color: var(--accent);
	}

	.home-list-item:hover :global(.home-list-arrow),
	.home-list-item:focus-visible :global(.home-list-arrow) {
		opacity: 0.85;
		color: var(--accent);
		transform: translateX(4px);
	}

	.home-list-item:focus-visible {
		outline: 2px solid color-mix(in srgb, var(--accent) 35%, transparent);
		outline-offset: 2px;
	}
</style>
