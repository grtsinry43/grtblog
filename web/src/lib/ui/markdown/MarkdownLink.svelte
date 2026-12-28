<script lang="ts">
	import type { Snippet } from 'svelte';
	import { websiteInfoCtx } from '#lib/features/website-info/context.ts';
	import { getSiteIconUrl, resolveLinkSite } from '#lib/shared/markdown/link-icons.ts';
	import { resolveHref } from '#lib/shared/utils/resolve-path.ts';

	const {
		href = '',
		title = '',
		children,
		class: className = '',
		linkLayout = 'inline',
		linkStandalone
	} = $props<{
		href?: string;
		title?: string;
		children?: Snippet;
		class?: string;
		linkLayout?: 'inline' | 'standalone';
		linkStandalone?: boolean;
	}>();

	const siteFavicon = websiteInfoCtx.selectModelData((data) => data?.favicon || '');
	let site = $derived(
		resolveLinkSite(href, typeof window !== 'undefined' ? window.location.origin : undefined)
	);
	const isAnchor = $derived(href.startsWith('#'));
	const rel = $derived(isAnchor ? undefined : 'noopener noreferrer');
	const target = $derived(isAnchor ? undefined : '_blank');
	const standalone = $derived(linkStandalone ?? linkLayout === 'standalone');
	let iconUrl = $derived(getSiteIconUrl(site, $siteFavicon));
	const iconStyle = $derived.by(() => {
		if (!site || !iconUrl) return undefined;
		if (site === 'internal') {
			return `background-image: url("${iconUrl}")`;
		}
		return [
			`background-color: currentColor`,
			`mask-image: url("${iconUrl}")`,
			`mask-size: cover`,
			`mask-position: center`,
			`-webkit-mask-image: url("${iconUrl}")`,
			`-webkit-mask-size: cover`,
			`-webkit-mask-position: center`
		].join('; ');
	});

	const standaloneFavicon = $derived.by(() => {
		if (iconUrl) return iconUrl;
		try {
			const url = new URL(href);
			return `https://www.google.com/s2/favicons?domain=${url.hostname}&sz=32`;
		} catch {
			return '';
		}
	});

	let mouseX = $state(0);
	let mouseY = $state(0);
	let spotlightOpacity = $state(0);

	const handleMouseMove = (e: MouseEvent) => {
		const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
		mouseX = e.clientX - rect.left;
		mouseY = e.clientY - rect.top;
		spotlightOpacity = 1;
	};

	const handleMouseLeave = () => {
		spotlightOpacity = 0;
	};
</script>

{#if standalone}
	<a
		class={`group relative mx-auto my-4 flex max-w-[400px] items-center justify-between gap-3 overflow-hidden rounded-default border border-ink-200/80 bg-white/80 px-4 py-3 shadow-subtle transition-all hover:-translate-y-0.5 hover:shadow-float dark:border-ink-800/60 dark:bg-ink-900/40 no-underline ${className}`.trim()}
		data-site={site || undefined}
		href={href && !/^(https?:|mailto:|tel:|#|\/\/)/i.test(href) ? resolveHref(href) : href}
		{title}
		{rel}
		{target}
		onmousemove={handleMouseMove}
		onmouseleave={handleMouseLeave}
	>
		<span
			class="pointer-events-none absolute inset-0 z-0 transition-opacity duration-300"
			style:opacity={spotlightOpacity}
			style:background={`radial-gradient(600px circle at ${mouseX}px ${mouseY}px, color-mix(in srgb, var(--color-jade-500), transparent 70%) 0%, transparent 40%)`}
			style:mix-blend-mode="soft-light"
		></span>

		<span
			class="absolute inset-0 z-0 opacity-0 transition-opacity duration-300 group-hover:opacity-10 dark:group-hover:opacity-20 bg-jade-500/10"
		></span>

		<span class="relative z-10 min-w-0 flex-1 overflow-hidden">
			<span
				class="block truncate text-[13px] font-semibold text-ink-900 transition-colors group-hover:text-jade-700 dark:text-ink-100 dark:group-hover:text-jade-300"
			>
				{@render children?.()}
			</span>
			<span class="mt-0.5 block truncate text-[11px] text-ink-500 dark:text-ink-400">
				{href}
			</span>
		</span>
		{#if standaloneFavicon}
			<img
				class="relative z-10 h-5 w-5 shrink-0 rounded opacity-70 transition-opacity group-hover:opacity-100"
				src={standaloneFavicon}
				alt=""
				loading="lazy"
			/>
		{:else}
			<svg
				class="relative z-10 h-4 w-4 shrink-0 text-ink-400 dark:text-ink-500"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="2"
			>
				<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
				<path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />
			</svg>
		{/if}
	</a>
{:else}
	<a
		class={`md-link break-words [overflow-wrap:anywhere] no-underline ${className}`.trim()}
		data-site={site || undefined}
		href={href && !/^(https?:|mailto:|tel:|#|\/\/)/i.test(href) ? resolveHref(href) : href}
		{title}
		{rel}
		{target}
	>
		{@render children?.()}{#if site}<span
				class="md-link__icon ml-[0.3em] inline-block h-[0.9em] w-[0.9em] align-[-0.12em] rounded bg-cover bg-center bg-no-repeat opacity-75"
				aria-hidden="true"
				style={iconStyle}
			></span>{/if}
	</a>
{/if}

<style>
	.md-link {
		display: inline;
		color: var(--color-ink-900);
		background-image: linear-gradient(
			color-mix(in srgb, var(--color-jade-300) 45%, transparent),
			color-mix(in srgb, var(--color-jade-300) 45%, transparent)
		);
		background-repeat: no-repeat;
		background-position: 0 100%;
		background-size: 100% 30%;
		border-radius: 2px;
		box-decoration-break: clone;
		-webkit-box-decoration-break: clone;
		transition:
			color 200ms cubic-bezier(0, 0.8, 0.13, 1),
			background-size 200ms cubic-bezier(0, 0.8, 0.13, 1);
		cursor: pointer;
	}

	:global(.dark) .md-link {
		color: var(--color-ink-100);
		background-image: linear-gradient(
			color-mix(in srgb, var(--color-jade-700) 40%, transparent),
			color-mix(in srgb, var(--color-jade-700) 40%, transparent)
		);
	}

	.md-link:hover {
		color: var(--color-jade-900);
		background-size: 100% 100%;
	}

	:global(.dark) .md-link:hover {
		color: var(--color-jade-100);
	}
</style>
