<script lang="ts">
	import { ArrowLeft } from 'lucide-svelte';
	import { resolvePath } from '#lib/shared/utils/resolve-path.ts';

	export type BreadcrumbItem = {
		label: string;
		href?: string;
		mono?: boolean;
	};

	interface Props {
		items: BreadcrumbItem[];
		showBack?: boolean;
		onBack?: () => void;
		class?: string;
	}

	let { items, showBack = true, onBack, class: className = '' }: Props = $props();

	function handleBack() {
		if (onBack) {
			onBack();
			return;
		}
		history.back();
	}
</script>

<div
	class="flex flex-wrap items-center gap-x-2.5 gap-y-1.5 text-[11.5px] text-ink-400 dark:text-ink-500 {className}"
>
	{#if showBack}
		<button
			type="button"
			onclick={handleBack}
			class="group -ml-2 inline-flex items-center gap-1.5 rounded-default px-2 py-1 font-serif tracking-wide text-ink-500 transition-colors hover:bg-ink-100/80 hover:text-ink-900 dark:text-ink-400 dark:hover:bg-ink-800/70 dark:hover:text-ink-100"
		>
			<ArrowLeft
				size={13}
				strokeWidth={1.75}
				class="transition-transform group-hover:-translate-x-0.5"
			/>
			<span>返回</span>
		</button>
		{#if items.length > 0}
			<span aria-hidden="true" class="h-3 w-px bg-ink-200/80 dark:bg-ink-750/80"></span>
		{/if}
	{/if}

	{#if items.length > 0}
		<nav aria-label="Breadcrumb">
			<ol class="flex flex-wrap items-center gap-x-1.5 gap-y-1">
				{#each items as item, index (`${index}-${item.label}`)}
					{@const isLast = index === items.length - 1}
					{#if index > 0}
						<li
							aria-hidden="true"
							class="select-none font-mono text-[10px] text-ink-300 dark:text-ink-600"
						>
							/
						</li>
					{/if}
					<li>
						{#if item.href}
							<a
								href={resolvePath(item.href)}
								aria-current={isLast ? 'page' : undefined}
								class="transition-colors hover:text-jade-600 dark:hover:text-jade-400 {item.mono
									? 'font-mono tracking-normal'
									: 'font-serif tracking-wide'} {isLast ? 'text-ink-700 dark:text-ink-300' : ''}"
							>
								{item.label}
							</a>
						{:else}
							<span
								aria-current={isLast ? 'page' : undefined}
								class="{item.mono
									? 'font-mono tracking-normal'
									: 'font-serif tracking-wide'} {isLast ? 'text-ink-700 dark:text-ink-300' : ''}"
							>
								{item.label}
							</span>
						{/if}
					</li>
				{/each}
			</ol>
		</nav>
	{/if}
</div>
