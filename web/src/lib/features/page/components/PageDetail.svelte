<script lang="ts">
	import type { PageDetail as PageDetailModel } from '#lib/features/page/types.ts';
	import StickyHeader from '#lib/ui/common/StickyHeader.svelte';
	import PageDetailHeader from './page-detail/PageDetailHeader.svelte';
	import PageDetailMain from './page-detail/PageDetailMain.svelte';
	import { extensionRefsCtx } from '#lib/shared/extensions/context.ts';
	import { buildImageExtInfoState, imageExtInfoCtx } from '#lib/shared/markdown/image-ext-info.ts';
	import { hasPresentation } from '#lib/shared/extensions/effect-runtime.ts';
	import type { ExtensionResolvedRef } from '$shared/extensions';

	interface Props {
		page: PageDetailModel;
		preview?: boolean;
		devExtensions?: ExtensionResolvedRef[];
		devReloadNonce?: number;
	}

	let { page, preview = false, devExtensions = [], devReloadNonce = 0 }: Props = $props();
	let articleEl = $state<HTMLElement | null>(null);
	const scopeId = $derived(`page-${page.id ?? 'preview'}`);

	const devOverrides = $derived.by(() => {
		if (!preview || !devExtensions.length) return undefined;
		const map: Record<string, ExtensionResolvedRef> = {};
		for (const item of devExtensions) {
			if (item?.id) map[item.id] = item;
		}
		return map;
	});

	imageExtInfoCtx.mountModelData(() => buildImageExtInfoState(page.extInfo ?? null));
	extensionRefsCtx.mountModelData(() => ({
		contentType: preview ? 'preview' : 'page',
		contentId: page.id,
		slug: page.shortUrl,
		title: page.title,
		extensions: page.extensions ?? [],
		allowClientResolve: preview,
		allowDevOverride: preview,
		devOverrides,
		devReloadNonce
	}));
</script>

<StickyHeader title={page.title} showReadingSettings />

<article bind:this={articleEl} data-content-scope={scopeId} class="article-enter space-y-10">
	<PageDetailHeader {page} />
	<PageDetailMain {page} />
	{#if hasPresentation(page.presentation)}
		{#await import('#lib/shared/extensions/PageEffectHost.svelte') then { default: PageEffectHost }}
			<PageEffectHost presentation={page.presentation} {articleEl} {scopeId} />
		{/await}
	{/if}
</article>
