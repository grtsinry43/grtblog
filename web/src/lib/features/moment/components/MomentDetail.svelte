<script lang="ts">
	import { resolvePath } from '#lib/shared/utils/resolve-path.ts';
	import type { MomentDetail } from '#lib/features/moment/types.ts';
	import { ArrowLeft } from 'lucide-svelte';
	import StickyHeader from '#lib/ui/common/StickyHeader.svelte';
	import { formatDateCompact, formatDateDotted } from '#lib/shared/utils/date.ts';
	import { buildColumnPath } from '#lib/shared/utils/content-path.ts';
	import MomentDetailPaper from './moment-detail/MomentDetailPaper.svelte';
	import MomentDetailTocSidebar from './moment-detail/MomentDetailTocSidebar.svelte';
	import { extensionRefsCtx } from '#lib/shared/extensions/context.ts';
	import { buildImageExtInfoState, imageExtInfoCtx } from '#lib/shared/markdown/image-ext-info.ts';
	import { hasPresentation } from '#lib/shared/extensions/effect-runtime.ts';
	import { detailHeroBgSrc } from '#lib/shared/stores/detailHeroBg.ts';
	import type { ExtensionResolvedRef } from '$shared/extensions';
	import { onDestroy } from 'svelte';

	let {
		moment,
		preview = false,
		devExtensions = [],
		devReloadNonce = 0
	}: {
		moment: MomentDetail;
		preview?: boolean;
		devExtensions?: ExtensionResolvedRef[];
		devReloadNonce?: number;
	} = $props();

	const devOverrides = $derived.by(() => {
		if (!preview || !devExtensions.length) return undefined;
		const map: Record<string, ExtensionResolvedRef> = {};
		for (const item of devExtensions) {
			if (item?.id) map[item.id] = item;
		}
		return map;
	});

	imageExtInfoCtx.mountModelData(() => buildImageExtInfoState(moment.extInfo ?? null));
	extensionRefsCtx.mountModelData(() => ({
		contentType: preview ? 'preview' : 'moment',
		contentId: moment.id,
		slug: moment.shortUrl,
		title: moment.title,
		extensions: moment.extensions ?? [],
		allowClientResolve: preview,
		allowDevOverride: preview,
		devOverrides,
		devReloadNonce
	}));

	const dateStr = $derived(formatDateDotted(moment.createdAt));
	const dateNo = $derived(formatDateCompact(moment.createdAt));
	const columnLabel = $derived.by(() => {
		const name = (moment.columnName || '').trim();
		return name || '未分类手记';
	});
	const columnSlug = $derived(moment.columnShortUrl ?? '');
	const toc = $derived(moment.toc ?? []);

	$effect(() => {
		detailHeroBgSrc.set(moment.image?.[0] ?? '');
	});
	onDestroy(() => detailHeroBgSrc.set(''));

	let contentRoot: HTMLElement | null = $state(null);
	let articleEl: HTMLElement | null = $state(null);
	let activeAnchor: string | null = $state(null);
	const scopeId = $derived(`moment-${moment.id ?? 'preview'}`);

	function goBack() {
		history.back();
	}

	const handleContentRootChange = (node: HTMLElement | null) => {
		contentRoot = node;
	};

	const handleActiveAnchorChange = (anchor: string | null) => {
		activeAnchor = anchor;
	};
</script>

<StickyHeader title={moment.title} />

<div
	class="relative z-10 grid gap-10 lg:grid-cols-[1fr_220px] lg:gap-16 max-w-[1200px] mx-auto pb-24"
	style="view-transition-name: moment-sheet"
>
	<article
		bind:this={articleEl}
		data-content-scope={scopeId}
		class="flex-1 w-full relative min-w-0"
	>
		{#if hasPresentation(moment.presentation)}
			{#await import('#lib/shared/extensions/PageEffectHost.svelte') then { default: PageEffectHost }}
				<PageEffectHost presentation={moment.presentation} {articleEl} {scopeId} />
			{/await}
		{/if}
		<!--
			Column seal: translucent cinnabar with a hairline border — no shadow,
			no bead, no bar — so it reads as stamped onto the paper instead of
			clipped onto it. Height follows the label, so a long column name stays
			in one column. Mobile hides it; the paper header carries a chip instead.
		-->
		<div
			class="hidden md:flex absolute -top-4 right-6 md:right-12 z-20 flex-col items-center animate-settle"
			style="animation-delay: 0.3s"
		>
			<div
				class="w-10 md:w-12 min-h-16 px-1 py-3 rounded-sm border border-cinnabar-500/20 bg-cinnabar-500/5 dark:border-cinnabar-500/25 dark:bg-cinnabar-500/10 flex flex-col items-center justify-center"
			>
				{#if columnSlug}
					<a
						href={resolvePath(buildColumnPath(columnSlug))}
						class="[writing-mode:vertical-rl] whitespace-nowrap text-[11px] font-serif font-bold text-cinnabar-500 tracking-[0.3em] opacity-80 hover:opacity-100 transition-opacity"
					>
						{columnLabel}
					</a>
				{:else}
					<span
						class="[writing-mode:vertical-rl] whitespace-nowrap text-[11px] font-serif font-bold text-cinnabar-500 tracking-[0.3em] opacity-80"
					>
						{columnLabel}
					</span>
				{/if}
			</div>
		</div>

		<div
			class="mb-6 px-4 md:px-0 opacity-60 hover:opacity-100 transition-opacity flex justify-between items-end"
		>
			<button
				onclick={goBack}
				class="group flex items-center gap-2 text-xs font-serif text-ink-800 dark:text-ink-200 hover:text-cinnabar-500 transition-colors"
			>
				<ArrowLeft size={14} class="transition-transform group-hover:-translate-x-1" />
				<span class="tracking-widest">收起这一页</span>
			</button>
		</div>

		<MomentDetailPaper
			{moment}
			{dateStr}
			{dateNo}
			{columnLabel}
			{columnSlug}
			onContentRootChange={handleContentRootChange}
			onActiveAnchorChange={handleActiveAnchorChange}
		/>
	</article>

	<MomentDetailTocSidebar
		{toc}
		{contentRoot}
		{activeAnchor}
		onAnchorChange={handleActiveAnchorChange}
	/>
</div>
