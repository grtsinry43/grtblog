<script lang="ts">
	import { navigating } from '$app/state';

	/**
	 * Top-edge route progress. Appears only when a navigation outlasts SHOW_DELAY,
	 * creeps toward ~85% while waiting, then completes and fades on arrival.
	 * Pure CSS motion; this component only flips the phase.
	 */
	const SHOW_DELAY = 150;

	let phase = $state<'idle' | 'loading' | 'done'>('idle');
	let bar: HTMLDivElement | undefined = $state();

	$effect(() => {
		if (navigating.to) {
			const timer = setTimeout(() => (phase = 'loading'), SHOW_DELAY);
			return () => clearTimeout(timer);
		}
		if (phase !== 'loading') return;
		// Hand the finish animation the bar's live scale so it continues instead of jumping.
		if (bar) {
			const scale = new DOMMatrixReadOnly(getComputedStyle(bar).transform).a;
			bar.style.setProperty('--route-progress-from', String(scale));
		}
		phase = 'done';
		const timer = setTimeout(() => (phase = 'idle'), 600);
		return () => clearTimeout(timer);
	});
</script>

{#if phase !== 'idle'}
	<div
		class="route-progress pointer-events-none fixed top-0 right-0 left-0 z-(--z-tooltip) h-[2px] md:left-24"
		data-phase={phase}
		aria-hidden="true"
	>
		<div
			bind:this={bar}
			class="route-progress-bar h-full origin-left bg-jade-500 dark:bg-jade-400"
		></div>
	</div>
{/if}

<style lang="postcss">
	@reference "$routes/layout.css";

	.route-progress-bar {
		box-shadow: 0 0 8px color-mix(in srgb, var(--color-jade-400) 60%, transparent);
	}

	/* Long ease-out toward 85%: fast start, then barely moving — reads as "working", never stalls at 100. */
	.route-progress[data-phase='loading'] .route-progress-bar {
		animation: route-progress-creep 8s var(--ease-out-soft) both;
	}

	.route-progress[data-phase='done'] .route-progress-bar {
		animation: route-progress-finish 480ms var(--ease-out-soft) both;
	}

	@keyframes route-progress-creep {
		from {
			transform: scaleX(0);
		}
		to {
			transform: scaleX(0.85);
		}
	}

	@keyframes route-progress-finish {
		from {
			transform: scaleX(var(--route-progress-from, 0.85));
			opacity: 1;
		}
		50% {
			transform: scaleX(1);
			opacity: 1;
		}
		to {
			transform: scaleX(1);
			opacity: 0;
		}
	}
</style>
