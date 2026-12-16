<script lang="ts">
	import { albumDetailCtx } from '#lib/features/album/context.ts';
	import { toMediaItems } from '#lib/features/album/lib/media-item.ts';
	import Lightbox from '#lib/ui/media/Lightbox.svelte';

	type Props = {
		index: number;
		transitionName?: string;
		onIndexChange: (next: number) => void;
		onClose: () => void;
		onBackToCollection: () => void;
	};

	let { index, transitionName = '', onIndexChange, onClose, onBackToCollection }: Props = $props();

	const photos = albumDetailCtx.selectModelData((d) => d?.photos ?? [], {
		equals: (a, b) => a === b
	});
	const title = albumDetailCtx.selectModelData((d) => d?.title ?? '');

	const items = $derived(toMediaItems($photos));
</script>

<Lightbox
	{items}
	{index}
	{onIndexChange}
	{onClose}
	{transitionName}
	collectionTitle={$title}
	{onBackToCollection}
/>
