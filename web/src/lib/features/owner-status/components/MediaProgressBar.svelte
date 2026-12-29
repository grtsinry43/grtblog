<script module lang="ts">
	export function formatMediaTime(seconds: number): string {
		const total = Math.max(0, Math.floor(seconds));
		const h = Math.floor(total / 3600);
		const m = Math.floor((total % 3600) / 60);
		const s = total % 60;
		const mm = h > 0 ? String(m).padStart(2, '0') : String(m);
		const ss = String(s).padStart(2, '0');
		return h > 0 ? `${h}:${mm}:${ss}` : `${mm}:${ss}`;
	}
</script>

<script lang="ts">
	let {
		displayed = 0,
		duration = 0,
		playing = false
	}: {
		displayed?: number;
		duration?: number;
		playing?: boolean;
	} = $props();

	const ratio = $derived(duration > 0 ? Math.min(1, Math.max(0, displayed / duration)) : 0);
</script>

{#if duration > 0}
	<div
		class="h-[2px] w-full overflow-hidden bg-ink-200/55 dark:bg-ink-800/75"
		role="progressbar"
		aria-label="播放进度"
		aria-valuemin={0}
		aria-valuemax={Math.round(duration)}
		aria-valuenow={Math.round(displayed)}
	>
		<div
			class="h-full w-full origin-left transition-transform duration-500 ease-linear {playing
				? 'bg-jade-500/85 dark:bg-jade-400/80'
				: 'bg-ink-400/55 dark:bg-ink-500/55'}"
			style:transform="scaleX({ratio})"
		></div>
	</div>
{/if}
