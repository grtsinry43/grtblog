<script lang="ts">
	import { resolvePath } from '#lib/shared/utils/resolve-path.ts';
	import type { MomentSummary } from '#lib/features/moment/types.ts';
	import { ArrowRight, Pin } from 'lucide-svelte';
	import { goto } from '$app/navigation';
	import { tick } from 'svelte';
	import { buildMomentPath } from '#lib/shared/utils/content-path.ts';
	import { isDifferentDay } from '#lib/shared/utils/date.ts';
	import { imageLazy } from '#lib/shared/actions/image-lazy.ts';

	interface Props {
		moment: MomentSummary;
		/** Above-the-fold cards load their cover eagerly. */
		priority?: boolean;
	}

	let { moment, priority = false }: Props = $props();

	/**
	 * Only the clicked card carries a shared-element name, and only for the
	 * navigation it triggers. Twenty permanently named cards meant twenty
	 * snapshots and twenty animations per transition, nineteen of them offscreen.
	 */
	let claiming = $state(false);

	// Helpers to format date and derivation
	const dateObj = $derived.by(() => new Date(moment.createdAt));
	const formattedDate = $derived.by(
		() =>
			`${String(dateObj.getMonth() + 1).padStart(2, '0')}.${String(dateObj.getDate()).padStart(2, '0')}`
	);
	const contentUpdatedDateObj = $derived.by(() => new Date(moment.contentUpdatedAt));
	const formattedUpdatedDate = $derived.by(
		() =>
			`${String(contentUpdatedDateObj.getMonth() + 1).padStart(2, '0')}.${String(contentUpdatedDateObj.getDate()).padStart(2, '0')}`
	);
	const showUpdated = $derived(isDifferentDay(moment.createdAt, moment.contentUpdatedAt));
	const columnLabel = $derived.by(() => {
		const name = (moment.columnName || '').trim();
		return name || '未分类手记';
	});

	const images = $derived(moment.image ?? []);
	const coverSrc = $derived(images[0] ?? '');
	const hasImages = $derived(coverSrc !== '');

	// Navigate to detail
	const handleClick = async () => {
		claiming = true;
		// The old snapshot is taken once `goto` reaches `onNavigate`, so the name
		// has to be in the DOM before navigation starts.
		await tick();
		goto(resolvePath(buildMomentPath(moment.shortUrl, moment.createdAt)));
	};
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
	class="group cursor-pointer relative moment-vt"
	style:view-transition-name={claiming ? `moment-${moment.id}` : 'none'}
	onclick={handleClick}
>
	<!-- Card Body -->
	<div
		class="
		relative w-full aspect-[3/4]
		bg-ink-50 dark:bg-ink-950/40
		border border-ink-200 dark:border-ink-200/10
		hover:border-jade-500/30 dark:hover:border-jade-500/40
		shadow-[0_2px_15px_-3px_rgba(0,0,0,0.05)]
		hover:shadow-[0_20px_40px_-15px_rgba(0,0,0,0.1)]
		hover:-translate-y-1.5
		transition-all duration-500 ease-[cubic-bezier(0.22,1,0.36,1)]
		flex flex-col overflow-hidden rounded-sm
		noise-surface
	"
	>
		<!--
			Ambient wash: subtle, heavily blurred echo of the cover hue bleeding softly
			into the top paper surface, while the inset print itself stays 100% crisp.
		-->
		{#if hasImages}
			<div
				aria-hidden="true"
				class="moment-ambient-mask pointer-events-none absolute inset-x-0 top-0 h-[56%] overflow-hidden"
			>
				<img
					src={coverSrc}
					alt=""
					class="h-full w-full scale-125 object-cover opacity-[0.14] blur-3xl saturate-150 dark:opacity-[0.18]"
					loading={priority ? 'eager' : 'lazy'}
					decoding="async"
					draggable={false}
				/>
			</div>

			<!-- Inset photo print: clean frame with paper margins and zero overlays -->
			<div class="relative z-[2] shrink-0 px-3.5 pt-3.5">
				<div
					class="relative aspect-[16/9] w-full overflow-hidden rounded-[2px] bg-ink-100/80 shadow-[0_1px_2px_rgba(0,0,0,0.04)] ring-1 ring-ink-900/[0.06] dark:bg-ink-900/70 dark:ring-white/[0.08]"
				>
					<img
						src={coverSrc}
						alt={moment.title}
						class="moment-cover h-full w-full object-cover group-hover:scale-[1.03]"
						loading={priority ? 'eager' : 'lazy'}
						fetchpriority={priority ? 'high' : 'auto'}
						decoding="async"
						draggable={false}
						use:imageLazy
					/>
				</div>
			</div>
		{:else}
			<!-- Vertical Column Label — signature bookmark ribbon for text-only cards -->
			<div
				class="absolute top-0 right-6 z-10 flex min-h-16 w-8 items-center justify-center border-x border-jade-500/10 bg-jade-500/5 px-1 py-2 dark:border-jade-500/10 dark:bg-jade-500/10"
			>
				<span
					class="[writing-mode:vertical-rl] whitespace-nowrap font-serif text-[11px] font-bold tracking-[0.2em] text-jade-700 opacity-85 dark:text-jade-400"
				>
					{columnLabel}
				</span>
			</div>
		{/if}

		<div
			class="relative z-[2] flex flex-1 min-h-0 flex-col {hasImages ? 'px-5 pt-3.5 pb-5' : 'p-6'}"
		>
			<!-- Top Meta -->
			<div class="flex items-start justify-between gap-3 {hasImages ? 'mb-2.5' : 'mb-4'} shrink-0">
				<div class="flex flex-col gap-1">
					<div class="flex items-center gap-1.5">
						<span class="font-mono text-[11px] text-ink-400 dark:text-ink-500 tracking-wider">
							{formattedDate}{#if showUpdated}<span class="text-ink-300 dark:text-ink-600 ml-1"
									>（更新于 {formattedUpdatedDate}）</span
								>{/if}
						</span>
						{#if images.length > 1}
							<span class="font-mono text-[11px] text-ink-300 dark:text-ink-600">·</span>
							<span class="font-mono text-[11px] text-ink-400 dark:text-ink-500 tracking-wider">
								{images.length} 图
							</span>
						{/if}
						{#if moment.isTop}
							<span
								class="inline-flex shrink-0 items-center gap-0.5 align-middle px-1 py-px text-[11px] font-mono font-normal tracking-wider text-jade-600 dark:text-jade-400"
							>
								<Pin size={9} strokeWidth={2} class="rotate-45" />
							</span>
						{/if}
					</div>
					<div class="h-px w-8 bg-jade-500/30"></div>
				</div>

				{#if hasImages}
					<span
						class="shrink-0 font-serif text-[11px] tracking-[0.14em] text-jade-700/80 dark:text-jade-400/85"
					>
						{columnLabel}
					</span>
				{/if}
			</div>

			<!-- Title & Content Preview -->
			<div class="flex flex-1 min-h-0 flex-col gap-2.5 overflow-hidden">
				<h3
					class="shrink-0 font-serif font-bold text-[17px] leading-[1.45] text-ink-900 dark:text-ink-100 group-hover:text-jade-600 dark:group-hover:text-jade-400 transition-colors duration-300 line-clamp-2"
				>
					{moment.title}
				</h3>

				{#if moment.summary}
					<p
						class="shrink-0 font-serif text-[13px] leading-[1.7] text-ink-600 dark:text-ink-400 {hasImages
							? 'line-clamp-2'
							: 'line-clamp-4'} opacity-85"
					>
						{moment.summary}
					</p>
				{/if}
			</div>

			<!-- Bottom Actions/Decor -->
			<div
				class="mt-auto pt-3 shrink-0 border-t border-ink-100 dark:border-ink-800/50 flex items-center justify-between"
			>
				<div class="flex items-center gap-3 text-[11px] font-mono text-ink-400">
					<span class="flex items-center gap-1">
						浏览 {moment.views}
					</span>
					<span class="opacity-30">/</span>
					<span class="flex items-center gap-1">
						评论 {moment.comments}
					</span>
				</div>

				<div
					class="opacity-0 group-hover:opacity-100 transition-all duration-500 transform translate-x-2 group-hover:translate-x-0"
				>
					<ArrowRight size={14} class="text-jade-600" />
				</div>
			</div>
		</div>
	</div>

	<!-- Aesthetic Shadow -->
	<div
		class="absolute -bottom-2 left-1/2 -translate-x-1/2 w-[85%] h-4 bg-black/5 blur-md rounded-full -z-10 opacity-0 group-hover:opacity-100 transition-opacity duration-500"
	></div>
</div>

<style>
	/* Soft vertical fade for the ambient background tint so it dissolves into card paper. */
	.moment-ambient-mask {
		-webkit-mask-image: linear-gradient(
			to bottom,
			#000 0%,
			rgba(0, 0, 0, 0.45) 55%,
			transparent 100%
		);
		mask-image: linear-gradient(to bottom, #000 0%, rgba(0, 0, 0, 0.45) 55%, transparent 100%);
	}

	.moment-cover {
		transition:
			opacity 0.5s ease,
			filter 0.7s cubic-bezier(0.4, 0, 0.2, 1),
			transform 0.7s cubic-bezier(0.22, 1, 0.36, 1);
	}

	/*
	 * Server-rendered covers stay visible; once hydration marks an image as still
	 * loading it waits blurred and transparent, then settles as a whole.
	 */
	.moment-cover:global([data-loaded='false']) {
		opacity: 0;
		filter: blur(12px);
		transform: scale(1.05);
	}
</style>
