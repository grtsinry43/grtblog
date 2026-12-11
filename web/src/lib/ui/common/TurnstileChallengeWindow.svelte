<script lang="ts">
	import { ShieldCheck, RefreshCw } from 'lucide-svelte';
	import { turnstileWidget } from '#lib/shared/actions/turnstile.ts';
	import {
		DEFAULT_RATE_LIMIT_MESSAGE,
		turnstileChallengeStore
	} from '#lib/shared/stores/turnstileChallengeStore.svelte.ts';

	let errorText = $state<string | null>(null);
	let retrySeed = $state(0);

	const widgetOptions = $derived.by(() => ({
		siteKey: turnstileChallengeStore.siteKey,
		theme: 'auto' as const,
		action: 'rate_limit',
		onToken: (token: string) => {
			errorText = null;
			turnstileChallengeStore.complete(token);
		},
		onExpired: () => {
			errorText = '验证已过期，请重新完成验证';
		},
		onError: (err: unknown) => {
			errorText = err instanceof Error ? err.message : '人机验证加载失败，请重试';
		}
	}));

	function handleRetry() {
		errorText = null;
		retrySeed += 1;
	}
</script>

<div class="flex flex-col gap-4 py-1">
	<div class="flex items-start gap-3">
		<div
			class="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-default bg-jade-50 text-jade-600 dark:bg-jade-950/50 dark:text-jade-400"
		>
			<ShieldCheck class="h-5 w-5" />
		</div>
		<div class="space-y-1">
			<p class="text-sm font-medium text-ink-900 dark:text-ink-100">
				{turnstileChallengeStore.message || DEFAULT_RATE_LIMIT_MESSAGE}
			</p>
			<p class="text-xs leading-relaxed text-ink-500 dark:text-ink-400">
				请完成下方人机验证，验证通过后会自动继续刚才的操作。
			</p>
		</div>
	</div>

	{#if turnstileChallengeStore.siteKey}
		{#key `${turnstileChallengeStore.attempt}-${retrySeed}`}
			<div
				class="flex min-h-[76px] items-center justify-center rounded-default border border-ink-100 bg-white/70 p-3 dark:border-ink-800 dark:bg-ink-900/40"
				use:turnstileWidget={widgetOptions}
			></div>
		{/key}
	{:else}
		<div
			class="rounded-default border border-ink-100 bg-ink-50/60 p-3 text-xs text-ink-500 dark:border-ink-800 dark:bg-ink-900/40 dark:text-ink-400"
		>
			Turnstile 尚未配置，请稍后再试。
		</div>
	{/if}

	{#if errorText}
		<div
			class="flex items-center justify-between gap-2 text-xs text-cinnabar-600 dark:text-cinnabar-400"
		>
			<span>{errorText}</span>
			<button
				type="button"
				class="inline-flex shrink-0 items-center gap-1 rounded-default px-2 py-1 text-ink-600 transition-colors hover:bg-ink-100 hover:text-ink-900 dark:text-ink-300 dark:hover:bg-ink-800 dark:hover:text-ink-100"
				onclick={handleRetry}
			>
				<RefreshCw class="h-3.5 w-3.5" />
				重试
			</button>
		</div>
	{/if}

	<div class="flex justify-end pt-1">
		<button
			type="button"
			class="rounded-default border border-ink-200 px-3 py-1.5 text-xs text-ink-600 transition-colors hover:bg-ink-100 hover:text-ink-900 dark:border-ink-700 dark:text-ink-300 dark:hover:bg-ink-800 dark:hover:text-ink-100"
			onclick={() => turnstileChallengeStore.cancel()}
		>
			取消
		</button>
	</div>
</div>

<style lang="postcss">
	@reference "$routes/layout.css";
</style>
