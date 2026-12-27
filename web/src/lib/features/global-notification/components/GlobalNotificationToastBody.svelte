<script lang="ts">
	import { BellOff } from 'lucide-svelte';

	interface Props {
		content: string;
		allowNeverShow?: boolean;
		onNeverShow?: () => void;
	}

	let { content, allowNeverShow = false, onNeverShow }: Props = $props();
</script>

<div class="space-y-2.5">
	<p
		class="text-[12.5px] leading-[1.65] break-words whitespace-pre-wrap text-ink-700 dark:text-ink-300"
	>
		{content}
	</p>
	{#if allowNeverShow}
		<div class="border-t border-ink-200/60 pt-2 dark:border-ink-800/70">
			<button
				type="button"
				onclick={() => onNeverShow?.()}
				class="-ml-1.5 inline-flex items-center gap-1.5 rounded-default px-1.5 py-0.5 text-[11.5px] font-medium text-ink-500 transition-colors hover:bg-ink-100/80 hover:text-ink-800 dark:text-ink-400 dark:hover:bg-ink-800/80 dark:hover:text-ink-100"
			>
				<BellOff class="h-3.5 w-3.5 opacity-80" strokeWidth={1.85} aria-hidden="true" />
				<span>不再提示</span>
			</button>
		</div>
	{/if}
</div>

<style lang="postcss">
	@reference "$routes/layout.css";
</style>
