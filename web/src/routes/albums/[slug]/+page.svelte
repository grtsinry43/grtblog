<script lang="ts">
	import { onMount } from 'svelte';
	import { get } from 'svelte/store';
	import AlbumDetail from '#lib/features/album/components/AlbumDetail.svelte';
	import { albumDetailCtx } from '#lib/features/album/context.ts';
	import { fetchContentMetrics } from '#lib/features/analytics/api.ts';
	import ContentViewTracker from '#lib/features/analytics/components/ContentViewTracker.svelte';
	import type { PageData } from './$types';

	let { data } = $props<{ data: PageData }>();

	albumDetailCtx.mountModelData(() => data.album);
	const { updateModelData } = albumDetailCtx.useModelActions();
	const albumIdStore = albumDetailCtx.selectModelData((d) => d?.id ?? 0);

	onMount(async () => {
		const albumId = get(albumIdStore);
		if (!albumId) return;
		const metrics = await fetchContentMetrics('album', albumId);
		if (metrics) updateModelData((prev) => (prev ? { ...prev, metrics } : prev));
	});
</script>

<svelte:head>
	<title>{data.album.title} — 相册</title>
	{#if data.album.description}
		<meta name="description" content={data.album.description} />
	{/if}
</svelte:head>

<AlbumDetail />
<ContentViewTracker contentType="album" contentId={$albumIdStore} />
