<script lang="ts">
	import { Aperture, Camera, Clock, MapPin, Maximize2, SlidersHorizontal } from 'lucide-svelte';
	import type { MediaItem, MediaMetaIcon } from './types.ts';

	type Props = {
		item: MediaItem;
		index: number;
		total: number;
		collectionTitle?: string;
		onBackToCollection?: () => void;
	};

	let { item, index, total, collectionTitle = '', onBackToCollection }: Props = $props();

	const icons: Record<MediaMetaIcon, typeof Camera> = {
		camera: Camera,
		aperture: Aperture,
		sliders: SlidersHorizontal,
		'map-pin': MapPin,
		clock: Clock,
		maximize: Maximize2
	};

	const rows = $derived(item.meta ?? []);
</script>

<aside
	class="noise-surface shrink-0 overflow-y-auto border-t border-white/8 bg-ink-950/90 px-4 pb-[calc(env(safe-area-inset-bottom)+1rem)] pt-4 backdrop-blur-xl backdrop-saturate-150 lg:w-80 lg:border-l lg:border-t-0 lg:p-5"
>
	<div class="mx-auto w-full max-w-3xl lg:max-w-none">
		<div class="flex items-start justify-between gap-4">
			<div>
				<p class="font-mono text-[10px] uppercase tracking-[0.22em] text-white/28">Photo Details</p>
				<p class="mt-2 font-serif text-[1.05rem] leading-snug text-white/92">
					{item.caption || collectionTitle}
				</p>
			</div>
			<span
				class="shrink-0 rounded-full border border-white/10 bg-white/5 px-2.5 py-1 font-mono text-[10px] tracking-[0.16em] text-white/38 lg:hidden"
			>
				{index + 1} / {total}
			</span>
		</div>

		{#if item.description}
			<p class="mt-3 text-[13px] leading-relaxed text-white/62">{item.description}</p>
		{/if}

		{#if rows.length > 0}
			<div
				class="mt-4 grid grid-cols-1 gap-2.5 border-t border-white/6 pt-4 lg:mt-5 lg:gap-3 lg:pt-5"
			>
				<h4 class="hidden font-mono text-[10px] uppercase tracking-widest text-white/25 lg:block">
					EXIF
				</h4>
				{#each rows as row (row.key + row.value)}
					{@const Icon = row.icon ? icons[row.icon] : null}
					<div class="flex items-start gap-2.5 text-xs text-white/52">
						{#if Icon}
							<Icon size={14} class="mt-0.5 shrink-0 text-white/20" />
						{/if}
						<span class={row.mono ? 'font-mono text-[11px]' : ''}>{row.value}</span>
					</div>
				{/each}
			</div>
		{/if}

		{#if collectionTitle && onBackToCollection}
			<div class="mt-4 border-t border-white/6 pt-3 lg:mt-6 lg:pt-4">
				<button
					type="button"
					class="text-xs text-white/30 transition-colors hover:text-jade-400"
					onclick={onBackToCollection}
				>
					← {collectionTitle}
				</button>
			</div>
		{/if}

		<div
			class="mt-4 hidden grid-cols-2 gap-1.5 border-t border-white/5 pt-4 text-[10px] text-white/20 lg:grid"
		>
			<span
				><kbd class="rounded bg-white/5 px-1">←</kbd><kbd class="ml-0.5 rounded bg-white/5 px-1"
					>→</kbd
				> 切换</span
			>
			<span
				><kbd class="rounded bg-white/5 px-1">+</kbd><kbd class="ml-0.5 rounded bg-white/5 px-1"
					>-</kbd
				> 缩放</span
			>
			<span><kbd class="rounded bg-white/5 px-1">R</kbd> 旋转</span>
			<span><kbd class="rounded bg-white/5 px-1">0</kbd> 重置</span>
			<span><kbd class="rounded bg-white/5 px-1">Esc</kbd> 关闭</span>
		</div>
	</div>
</aside>
