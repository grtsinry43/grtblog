<script lang="ts">
	import type { SvmdComponentNode } from 'svmarkdown';
	import { extractPlainTextFromNodes } from '#lib/shared/markdown/component-body.ts';

	let { node } = $props<{
		node?: SvmdComponentNode;
	}>();

	const title = $derived(node?.props?.title || '');
	const sub = $derived(node?.props?.sub || 'CHRONICLE');
	const bodyText = $derived(extractPlainTextFromNodes(node?.children));

	const items = $derived(
		String(bodyText)
			.split('\n')
			.map((line) => {
				const parts = line.split('|');
				if (parts.length < 2) return null;
				return {
					time: parts[0].trim(),
					title: parts[1].trim(),
					desc: parts[2]?.trim() || ''
				};
			})
			.filter(Boolean)
	);
</script>

<div class="timeline-wrapper not-prose my-10 px-4 py-2">
	<!-- 顶部标题：简洁排版 -->
	<div class="mb-8">
		<span class="text-[10px] font-bold tracking-[0.3em] text-jade-600 uppercase dark:text-jade-400"
			>{sub}</span
		>
		{#if title}
			<h3
				class="mt-1 font-serif text-[22px] font-bold tracking-tight text-ink-900 dark:text-ink-50"
			>
				{title}
			</h3>
		{/if}
	</div>

	<!-- 列表容器 -->
	<div class="flex flex-col">
		{#each items as item, index (`${index}-${item!.time}-${item!.title}`)}
			<div class="group relative pb-10 pl-7 last:pb-0">
				{#if index < items.length - 1}
					<!-- 极细连接线：精确起于当前圆点中心、止于下一项圆点中心 -->
					<div
						class="absolute bottom-[-11px] left-[3.5px] top-[11px] w-[1px] bg-ink-200 dark:bg-ink-800"
						aria-hidden="true"
					></div>
				{/if}

				<!-- 极简圆点：位于容器内部，hover 时实心并微放大 -->
				<div
					class="absolute left-0 top-[7px] z-10 h-2 w-2 rounded-full border border-jade-500 bg-white ring-4 ring-transparent transition-all duration-300 group-hover:scale-110 group-hover:bg-jade-500 dark:bg-ink-950"
					aria-hidden="true"
				></div>

				<div class="flex flex-col">
					<span class="mb-1 text-[11px] font-bold tracking-wider text-ink-400 uppercase"
						>{item!.time}</span
					>
					<h4 class="text-base font-bold text-ink-900 dark:text-ink-50">
						{item!.title}
					</h4>
					{#if item!.desc}
						<p class="mt-2 text-[13.5px] leading-relaxed text-ink-500 dark:text-ink-400">
							{item!.desc}
						</p>
					{/if}
				</div>
			</div>
		{:else}
			<div class="py-2 text-[12px] italic text-ink-400">No events found.</div>
		{/each}
	</div>
</div>
