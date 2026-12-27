<script lang="ts">
	import { Toaster as SonnerToaster } from 'svelte-sonner';
	import { resolveTheme, themeManager } from '#lib/shared/theme/theme.svelte.ts';

	const theme = themeManager;
	const resolvedTheme = $derived(resolveTheme(theme.current));
</script>

<SonnerToaster
	position="top-right"
	theme={resolvedTheme}
	toastOptions={{
		unstyled: true,
		classes: {
			toast:
				'group flex items-start gap-2.5 rounded-default border border-ink-200/80 bg-ink-0/92 px-3.5 py-3 text-ink-900 shadow-float backdrop-blur-xl backdrop-saturate-150 dark:border-ink-750/80 dark:bg-ink-900/88 dark:text-ink-100 dark:shadow-deep',
			title: 'text-[13px] font-medium leading-5 tracking-tight text-ink-900 dark:text-ink-100',
			description: 'text-[12px] leading-[1.6] text-ink-600 dark:text-ink-400',
			icon: 'text-ink-500 dark:text-ink-400',
			actionButton:
				'inline-flex shrink-0 items-center justify-center self-center whitespace-nowrap rounded-default bg-jade-600 px-2.5 py-1 text-[11px] font-medium text-white transition-colors hover:bg-jade-500 dark:bg-jade-600 dark:hover:bg-jade-500',
			cancelButton:
				'inline-flex shrink-0 items-center justify-center self-center whitespace-nowrap rounded-default bg-ink-100 px-2.5 py-1 text-[11px] font-medium text-ink-700 transition-colors hover:bg-ink-200 dark:bg-ink-800 dark:text-ink-200 dark:hover:bg-ink-700',
			closeButton:
				'text-ink-400 transition-colors hover:bg-ink-100 hover:text-ink-700 dark:text-ink-500 dark:hover:bg-ink-800 dark:hover:text-ink-200',
			success:
				'border-l-2 border-l-bamboo-500 dark:border-l-bamboo-400 [&_[data-icon]]:text-bamboo-600 dark:[&_[data-icon]]:text-bamboo-400',
			error:
				'border-l-2 border-l-cinnabar-500 dark:border-l-cinnabar-400 [&_[data-icon]]:text-cinnabar-600 dark:[&_[data-icon]]:text-cinnabar-400',
			warning:
				'border-l-2 border-l-amber-500 dark:border-l-amber-400 [&_[data-icon]]:text-amber-600 dark:[&_[data-icon]]:text-amber-400',
			info: 'border-l-2 border-l-jade-500 dark:border-l-jade-400 [&_[data-icon]]:text-jade-600 dark:[&_[data-icon]]:text-jade-400'
		}
	}}
/>

<style>
	:global([data-sonner-toast]) {
		width: var(--width);
	}

	@media (max-width: 600px) {
		:global([data-sonner-toaster] [data-sonner-toast]) {
			width: calc(100% - var(--mobile-offset-left) * 2);
		}
	}

	:global([data-sonner-toast][data-expanded='false'][data-front='false']) {
		overflow: hidden;
	}

	:global([data-sonner-toast][data-expanded='false'][data-front='false'] > *) {
		opacity: 0;
		pointer-events: none;
	}

	:global([data-sonner-toast] [data-content]) {
		display: flex;
		flex-direction: column;
		gap: 3px;
		flex: 1;
		min-width: 0;
	}

	:global([data-sonner-toast]:has([data-close-button]) [data-content]) {
		padding-right: 1.5rem;
	}

	:global([data-sonner-toast] [data-icon]) {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 16px;
		height: 16px;
		margin-top: 2px;
		flex-shrink: 0;
	}

	:global([data-sonner-toast] [data-icon] svg) {
		width: 16px;
		height: 16px;
		flex-shrink: 0;
	}

	:global([data-sonner-toast] [data-close-button]) {
		position: absolute;
		top: 0.625rem;
		right: 0.625rem;
		display: flex;
		align-items: center;
		justify-content: center;
		width: 1.5rem;
		height: 1.5rem;
		padding: 0;
		border: none;
		border-radius: var(--radius-default);
		background: transparent;
		cursor: pointer;
		z-index: 1;
	}

	:global([data-sonner-toast] [data-close-button] svg) {
		width: 14px;
		height: 14px;
	}
</style>
