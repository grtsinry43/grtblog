<script lang="ts">
	import type { PageDetail as PageDetailModel } from '$lib/features/page/types';
	import StickyHeader from '$lib/ui/common/StickyHeader.svelte';
	import PageDetailHeader from './page-detail/PageDetailHeader.svelte';
	import PageDetailMain from './page-detail/PageDetailMain.svelte';
	import { extensionRefsCtx } from '$lib/shared/extensions/context';
	import type { ExtensionResolvedRef } from '$shared/extensions';

	interface Props {
		page: PageDetailModel;
		preview?: boolean;
		devExtensions?: ExtensionResolvedRef[];
		devReloadNonce?: number;
	}

	let { page, preview = false, devExtensions = [], devReloadNonce = 0 }: Props = $props();

	const devOverrides = $derived.by(() => {
		if (!preview || !devExtensions.length) return undefined;
		const map: Record<string, ExtensionResolvedRef> = {};
		for (const item of devExtensions) {
			if (item?.id) map[item.id] = item;
		}
		return map;
	});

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

<article class="article-enter space-y-10">
	<PageDetailHeader {page} />
	<PageDetailMain {page} />
</article>
