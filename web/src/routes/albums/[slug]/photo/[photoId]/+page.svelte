<script lang="ts">
	import { onMount } from 'svelte';
	import { get } from 'svelte/store';
	import AlbumDetail from '#lib/features/album/components/AlbumDetail.svelte';
	import { albumDetailCtx } from '#lib/features/album/context.ts';
	import { fetchContentMetrics } from '#lib/features/analytics/api.ts';
	import ContentViewTracker from '#lib/features/analytics/components/ContentViewTracker.svelte';
	import { getPhotoThumbSrc } from '#lib/features/album/lib/photo-url.ts';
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
	<title>{data.photo.caption || data.album.title} — 照片</title>
	<link rel="preload" as="image" href={getPhotoThumbSrc(data.photo)} />
</svelte:head>

<AlbumDetail urlMode="path" />
<ContentViewTracker contentType="album" contentId={$albumIdStore} />
