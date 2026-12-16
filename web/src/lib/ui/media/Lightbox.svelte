<script lang="ts">
	import { onDestroy, onMount } from 'svelte';
	import { portal } from '#lib/shared/actions/portal.ts';
	import { keymap } from '#lib/shared/actions/keymap.ts';
	import { lockScroll } from '#lib/shared/dom/lock-scroll.ts';
	import type { MediaItem } from './types.ts';
	import LightboxStage from './LightboxStage.svelte';
	import LightboxInfoPanel from './LightboxInfoPanel.svelte';

	type Props = {
		items: MediaItem[];
		/** Index of the visible item. The host owns this state. */
		index: number;
		onIndexChange: (next: number) => void;
		onClose: () => void;
		/** view-transition-name for the shared element morph, when the host drives one. */
		transitionName?: string;
		collectionTitle?: string;
		onBackToCollection?: () => void;
	};

	let {
		items,
		index,
		onIndexChange,
		onClose,
		transitionName = '',
		collectionTitle = '',
		onBackToCollection
	}: Props = $props();

	const item = $derived(items[index]);
	const hasPrev = $derived(index > 0);
	const hasNext = $derived(index < items.length - 1);

	const goPrev = () => {
		if (index > 0) onIndexChange(index - 1);
	};
	const goNext = () => {
		if (index < items.length - 1) onIndexChange(index + 1);
	};

	let dialogEl = $state<HTMLElement | null>(null);
	let unlock: (() => void) | null = null;

	onMount(() => {
		unlock = lockScroll();
		requestAnimationFrame(() => dialogEl?.focus({ preventScroll: true }));
	});

	onDestroy(() => {
		unlock?.();
	});

	const bindings = $derived({
		Escape: onClose,
		ArrowLeft: goPrev,
		ArrowRight: goNext
	});
</script>

{#if item}
	<div
		bind:this={dialogEl}
		role="dialog"
		aria-modal="true"
		aria-label={item.caption || collectionTitle || '图片查看器'}
		tabindex="-1"
		class="media-lightbox fixed inset-0 z-(--z-modal) flex flex-col bg-ink-950/95 outline-none lg:flex-row"
		use:portal
		use:keymap={{ bindings }}
	>
		<LightboxStage
			{item}
			{index}
			total={items.length}
			{hasPrev}
			{hasNext}
			onPrev={goPrev}
			onNext={goNext}
			{onClose}
			{transitionName}
		/>
		<LightboxInfoPanel
			{item}
			{index}
			total={items.length}
			{collectionTitle}
			onBackToCollection={onBackToCollection ?? onClose}
		/>
	</div>
{/if}
