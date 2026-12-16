<script lang="ts">
	import { albumDetailCtx } from '#lib/features/album/context.ts';
	import { groupPhotosByMonth } from '#lib/features/album/lib/group-photos.ts';
	import { getPhotoAspect, getPhotoThumbSrc } from '#lib/features/album/lib/photo-url.ts';
	import { buildPhotoUrl } from '#lib/features/album/lib/photo-url.ts';
	import { formatDevice } from '#lib/features/album/lib/exif.ts';
	import { imageLazy } from '#lib/shared/actions/image-lazy.ts';
	import type { PhotoItem } from '#lib/features/album/types.ts';

	type Props = {
		albumSlug: string;
		onOpen: (photoId: number) => void;
		/** Photo that should carry the shared-element transition name right now. */
		transitionPhotoId?: number | null;
	};

	let { albumSlug, onOpen, transitionPhotoId = null }: Props = $props();

	const photos = albumDetailCtx.selectModelData((d) => d?.photos ?? [], {
		equals: (a, b) => a === b
	});

	const groups = $derived(groupPhotosByMonth($photos));

	function handleClick(event: MouseEvent, photo: PhotoItem) {
		// Leave modified and non-primary clicks to the browser (new tab, download...).
		if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
			return;
		}
		event.preventDefault();
		onOpen(photo.id);
	}

	const deviceOf = (photo: PhotoItem) => formatDevice(photo.exif);
</script>

<div class="space-y-8 sm:space-y-12">
	{#each groups as group (group.key)}
		<section>
			<div class="mb-4 flex items-center gap-3 sm:mb-6 sm:gap-4">
				<h3
					class="font-serif text-[11px] tracking-[0.22em] text-ink-400 dark:text-ink-500 sm:text-sm sm:tracking-widest"
				>
					{group.label}
				</h3>
				<div class="h-px flex-1 bg-ink-200/50 dark:bg-ink-800/50"></div>
				<span class="text-[10px] text-ink-400/60 dark:text-ink-600/60 sm:text-[11px]">
					{group.items.length} 张
				</span>
			</div>

			<!--
				Justified rows without measuring: each photo claims a basis of
				row-height x aspect and grows by its aspect, so the browser wraps rows
				and absorbs the leftover width proportionally. The trailing spacer keeps
				the last row from stretching to full width.
			-->
			<div class="flex flex-wrap gap-1 [--row-h:130px] sm:[--row-h:180px] lg:[--row-h:220px]">
				{#each group.items as { photo, index } (photo.id)}
					{@const aspect = getPhotoAspect(photo)}
					<a
						href={buildPhotoUrl(albumSlug, photo.id, 'path')}
						class="group relative block overflow-hidden rounded-[3px] bg-ink-100 dark:bg-ink-900"
						style="flex: {aspect} 1 0 calc(var(--row-h) * {aspect}); height: var(--row-h); background-color: {photo
							.exif?.dominantColor || '#1c1917'};"
						style:view-transition-name={transitionPhotoId === photo.id
							? 'album-photo-' + photo.id
							: 'none'}
						data-photo-id={photo.id}
						onclick={(event) => handleClick(event, photo)}
					>
						<img
							src={getPhotoThumbSrc(photo)}
							alt={photo.caption || photo.description || ''}
							class="photo-img h-full w-full object-cover group-hover:scale-[1.02]"
							loading={index < 8 ? 'eager' : 'lazy'}
							fetchpriority={index < 8 ? 'high' : 'auto'}
							decoding="async"
							use:imageLazy
						/>
						{#if photo.caption}
							<div
								class="pointer-events-none absolute inset-x-0 bottom-0 translate-y-full bg-gradient-to-t from-ink-950/70 to-transparent px-3 pb-3 pt-8 transition-transform duration-300 ease-[cubic-bezier(0.23,1,0.32,1)] group-hover:translate-y-0"
							>
								<p class="text-xs leading-relaxed text-white/90">{photo.caption}</p>
								{#if deviceOf(photo)}
									<p class="mt-1 text-[10px] text-white/40">{deviceOf(photo)}</p>
								{/if}
							</div>
						{/if}
					</a>
				{/each}
				<span class="grow-[9999] basis-0" aria-hidden="true"></span>
			</div>
		</section>
	{/each}
</div>

<style>
	/*
	 * Server-rendered images stay visible; once hydration marks an image as
	 * still loading it hides behind the dominant-colour placeholder and fades in.
	 */
	.photo-img:global([data-loaded='false']) {
		opacity: 0;
	}
	.photo-img {
		transition:
			opacity 0.5s ease,
			transform 0.5s cubic-bezier(0.23, 1, 0.32, 1);
	}
</style>
