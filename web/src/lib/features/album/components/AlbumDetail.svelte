<script lang="ts">
	import { browser } from '$app/env';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onDestroy, tick } from 'svelte';
	import { albumDetailCtx } from '#lib/features/album/context.ts';
	import {
		buildPhotoUrl,
		findPhotoIndex,
		readPhotoIdFromUrl,
		type PhotoUrlMode
	} from '#lib/features/album/lib/photo-url.ts';
	import { detailHeroBgSrc } from '#lib/shared/stores/detailHeroBg.ts';
	import DetailActionBar from '#lib/ui/detail/DetailActionBar.svelte';
	import DetailCommentSection from '#lib/ui/detail/DetailCommentSection.svelte';
	import AlbumDetailHeader from './album-detail/AlbumDetailHeader.svelte';
	import AlbumPhotoGrid from './album-detail/AlbumPhotoGrid.svelte';
	import AlbumPhotoLightbox from './album-detail/AlbumPhotoLightbox.svelte';

	type Props = {
		/** How the lightbox photo is addressed in the URL. */
		urlMode?: PhotoUrlMode;
	};

	let { urlMode = 'query' }: Props = $props();

	const albumId = albumDetailCtx.selectModelData((d) => d?.id ?? 0);
	const photos = albumDetailCtx.selectModelData((d) => d?.photos ?? [], {
		equals: (a, b) => a === b
	});
	const slug = albumDetailCtx.selectModelData((d) => d?.shortUrl ?? '');
	const title = albumDetailCtx.selectModelData((d) => d?.title ?? '');
	const description = albumDetailCtx.selectModelData((d) => d?.description ?? '');
	const cover = albumDetailCtx.selectModelData((d) => d?.cover ?? '');
	const commentAreaId = albumDetailCtx.selectModelData((d) => d?.commentAreaId ?? null);
	const metrics = albumDetailCtx.selectModelData((d) => d?.metrics ?? null, {
		equals: (a, b) => a?.views === b?.views && a?.likes === b?.likes && a?.comments === b?.comments
	});

	const hasPhotos = $derived($photos.length > 0);

	// The URL is the single source of truth for the lightbox. A shallow goto only
	// writes page.shallow.url — page.url stays on the last real navigation — so the
	// effective URL is the shallow target when there is one.
	const currentUrl = $derived(page.shallow?.url ?? page.url);
	const photoId = $derived(readPhotoIdFromUrl(currentUrl, urlMode));
	const lightboxIndex = $derived(findPhotoIndex($photos, photoId));
	const lightboxOpen = $derived(lightboxIndex >= 0);
	const transitionName = $derived(photoId == null ? '' : 'album-photo-' + photoId);

	let pendingTransitionId = $state<number | null>(null);

	$effect(() => {
		detailHeroBgSrc.set($cover);
	});
	onDestroy(() => detailHeroBgSrc.set(''));

	async function withViewTransition(update: () => Promise<void>) {
		if (!browser || typeof document.startViewTransition !== 'function') {
			await update();
			return;
		}
		if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			await update();
			return;
		}
		try {
			await document.startViewTransition(async () => {
				await update();
				await tick();
			}).finished;
		} catch (error) {
			// A skipped transition is normal; anything else means the update itself failed.
			console.error('[album] lightbox navigation failed', error);
		}
	}

	async function openPhoto(id: number) {
		pendingTransitionId = id;
		await tick();
		await withViewTransition(async () => {
			pendingTransitionId = null;
			await goto(buildPhotoUrl($slug, id, urlMode), { shallow: true });
		});
	}

	async function changeIndex(next: number) {
		const target = $photos[next];
		if (!target) return;
		await goto(buildPhotoUrl($slug, target.id, urlMode), { shallow: true, replace: true });
	}

	async function closeLightbox() {
		if (!lightboxOpen) return;

		if (urlMode === 'path') {
			// The legacy route is a real page; leaving it is a normal navigation.
			await goto(buildPhotoUrl($slug, null, urlMode));
			return;
		}

		const closingId = photoId;
		await withViewTransition(async () => {
			pendingTransitionId = closingId;
			await goto(buildPhotoUrl($slug, null, urlMode), { shallow: true, replace: true });
		});
		pendingTransitionId = null;
	}
</script>

<div class="mx-auto w-full max-w-[1200px] px-3.5 py-8 sm:px-6 sm:py-14 md:px-0 md:py-16">
	<AlbumDetailHeader />

	{#if hasPhotos}
		<AlbumPhotoGrid albumSlug={$slug} onOpen={openPhoto} transitionPhotoId={pendingTransitionId} />
	{:else}
		<div class="py-32 text-center">
			<p class="font-serif text-lg tracking-wide text-ink-400/50 dark:text-ink-600/50">
				这本相册还没有照片
			</p>
		</div>
	{/if}

	<DetailActionBar
		contentType="album"
		contentId={$albumId}
		likes={$metrics?.likes ?? 0}
		comments={$metrics?.comments ?? 0}
		tone="jade"
		shareTitle={$title}
		shareDescription={$description}
		shareImageUrl={$cover}
	/>

	<DetailCommentSection
		commentAreaId={$commentAreaId}
		commentsCount={$metrics?.comments ?? 0}
		containerClass="mt-16 pt-10 border-t border-ink-200/50 dark:border-ink-700/30"
	/>
</div>

{#if lightboxOpen}
	<AlbumPhotoLightbox
		index={lightboxIndex}
		{transitionName}
		onIndexChange={changeIndex}
		onClose={closeLightbox}
		onBackToCollection={closeLightbox}
	/>
{/if}
