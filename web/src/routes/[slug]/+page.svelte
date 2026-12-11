<script lang="ts">
	import { browser } from '$app/env';
	import { onMount } from 'svelte';
	import { createPageLiveUpdate } from '#lib/features/page/live-update.ts';
	import { fetchContentMetrics } from '#lib/features/analytics/api.ts';
	import type { PageDetail as PageDetailModel } from '#lib/features/page/types.ts';
	import type { PageData } from './$types';
	import PageDetail from '#lib/features/page/components/PageDetail.svelte';
	import ContentViewTracker from '#lib/features/analytics/components/ContentViewTracker.svelte';

	let { data }: { data: PageData } = $props();
	let pageModel = $derived(data.page as PageDetailModel);

	$effect(() => {
		if (!browser) return;

		const liveUpdate = createPageLiveUpdate({
			getId: () => pageModel.id,
			getContentHash: () => pageModel.contentHash,
			updatePage: (updater) => {
				const next = updater(pageModel);
				if (next) {
					pageModel = next;
				}
			}
		});
		liveUpdate.start(pageModel.id);
		return () => liveUpdate.destroy();
	});

	onMount(async () => {
		const m = await fetchContentMetrics('page', pageModel.id);
		if (m) pageModel = { ...pageModel, metrics: m };
	});
</script>

<PageDetail page={pageModel} />
<ContentViewTracker contentType="page" contentId={pageModel.id} />
