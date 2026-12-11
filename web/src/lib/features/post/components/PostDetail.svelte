<script lang="ts">
	import StickyHeader from '#lib/ui/common/StickyHeader.svelte';
	import { postDetailCtx } from '#lib/features/post/context.ts';
	import { buildImageExtInfoState, imageExtInfoCtx } from '#lib/shared/markdown/image-ext-info.ts';
	import { extensionRefsCtx } from '#lib/shared/extensions/context.ts';
	import { hasPresentation } from '#lib/shared/extensions/effect-runtime.ts';
	import PostDetailHeader from './post-detail/PostDetailHeader.svelte';
	import PostDetailMain from './post-detail/PostDetailMain.svelte';
	import { detailHeroBgSrc } from '#lib/shared/stores/detailHeroBg.ts';
	import type { ExtensionResolvedRef } from '$shared/extensions';
	import { onDestroy } from 'svelte';

	let {
		preview = false,
		devExtensions = [],
		devReloadNonce = 0
	}: {
		preview?: boolean;
		devExtensions?: ExtensionResolvedRef[];
		devReloadNonce?: number;
	} = $props();

	const hasPostStore = postDetailCtx.selectModelData((data) => Boolean(data));
	const postIdStore = postDetailCtx.selectModelData((data) => data?.id);
	const postSlugStore = postDetailCtx.selectModelData((data) => data?.shortUrl ?? '');
	const postTitleStore = postDetailCtx.selectModelData((data) => data?.title ?? '');
	const postCoverStore = postDetailCtx.selectModelData((data) => data?.cover ?? '');
	const postExtensionsStore = postDetailCtx.selectModelData((data) => data?.extensions ?? [], {
		equals: (a, b) => a === b
	});
	const postExtInfoStore = postDetailCtx.selectModelData((data) => data?.extInfo ?? null, {
		equals: (a, b) => a === b
	});
	const postPresentationStore = postDetailCtx.selectModelData(
		(data) => data?.presentation ?? null,
		{
			equals: (a, b) => a === b
		}
	);
	let articleEl = $state<HTMLElement | null>(null);
	const scopeId = $derived(`article-${$postIdStore ?? 'preview'}`);
	const devOverrides = $derived.by(() => {
		if (!preview || !devExtensions.length) return undefined;
		const map: Record<string, ExtensionResolvedRef> = {};
		for (const item of devExtensions) {
			if (item?.id) map[item.id] = item;
		}
		return map;
	});

	imageExtInfoCtx.mountModelData(() => buildImageExtInfoState($postExtInfoStore));
	extensionRefsCtx.mountModelData(() => ({
		contentType: preview ? 'preview' : 'article',
		contentId: $postIdStore,
		slug: $postSlugStore,
		title: $postTitleStore,
		extensions: $postExtensionsStore,
		allowClientResolve: preview,
		allowDevOverride: preview,
		devOverrides,
		devReloadNonce
	}));

	$effect(() => {
		detailHeroBgSrc.set($postCoverStore);
	});
	onDestroy(() => detailHeroBgSrc.set(''));
</script>

{#if $hasPostStore}
	<StickyHeader title={$postTitleStore} showReadingSettings />

	<article bind:this={articleEl} data-content-scope={scopeId} class="article-enter space-y-10">
		<PostDetailHeader />
		<PostDetailMain />
		{#if hasPresentation($postPresentationStore)}
			{#await import('#lib/shared/extensions/PageEffectHost.svelte') then { default: PageEffectHost }}
				<PageEffectHost presentation={$postPresentationStore} {articleEl} {scopeId} />
			{/await}
		{/if}
	</article>
{:else}
	<div class="py-24 text-center font-serif text-sm text-ink-400 italic">
		<p>请求的内容未能呈现。</p>
	</div>
{/if}
