<script lang="ts">
	import type { MomentAtmosphere } from '#lib/features/moment/types.ts';
	import { getMomentAtmosphereDisplayItems } from '#lib/features/moment/atmosphere.ts';
	import DynamicLucideIcon from '#lib/ui/icons/DynamicLucideIcon.svelte';

	let { atmosphere }: { atmosphere?: MomentAtmosphere | null } = $props();

	const items = $derived(getMomentAtmosphereDisplayItems(atmosphere));
</script>

{#if items.length}
	<div
		class="flex shrink-0 flex-wrap items-center justify-end gap-2 font-serif text-[11px] tracking-wide text-ink-500 dark:text-ink-400"
		aria-label="手记发布时的天气与心情"
	>
		{#each items as item, index (item.kind)}
			{#if index > 0}
				<span aria-hidden="true" class="text-ink-300 dark:text-ink-600">·</span>
			{/if}
			<span
				class="inline-flex items-center gap-1"
				title={`${item.kind === 'weather' ? '天气' : '心情'}：${item.label}`}
			>
				<DynamicLucideIcon name={item.icon} size={13} strokeWidth={1.6} />
				<span>{item.label}</span>
			</span>
		{/each}
	</div>
{/if}
