<script lang="ts">
	import type { TransitionConfig } from 'svelte/transition';
	import { ownerStatusStore } from '#lib/features/owner-status/store.svelte.ts';
	import type { OwnerStatus } from '#lib/features/owner-status/types.ts';
	import { websiteInfoCtx } from '#lib/features/website-info/context.ts';
	import { resolveHomeThemeConfig } from '#lib/features/home/theme.ts';
	import OwnerStatusCard from './OwnerStatusCard.svelte';

	let {
		status: statusOverride = undefined,
		avatarUrl = undefined,
		initialOpen = false
	}: {
		status?: OwnerStatus;
		avatarUrl?: string;
		initialOpen?: boolean;
	} = $props();

	const websiteInfoStore = websiteInfoCtx.selectModelData((m) => m ?? null);
	const siteAvatar = $derived(
		avatarUrl ?? resolveHomeThemeConfig($websiteInfoStore).hero?.avatarUrl ?? ''
	);

	const effectiveStatus = $derived(statusOverride ?? ownerStatusStore.status);
	const isOnline = $derived(effectiveStatus.ok === 1);

	let isHovering = $state(false);
	let isFocused = $state(false);
	let closeTimer: ReturnType<typeof setTimeout> | null = null;

	const showDetails = $derived(initialOpen || isHovering || isFocused);

	function openPopover() {
		if (closeTimer) {
			clearTimeout(closeTimer);
			closeTimer = null;
		}
		isHovering = true;
	}

	function scheduleClose() {
		if (closeTimer) clearTimeout(closeTimer);
		closeTimer = setTimeout(() => {
			isHovering = false;
			closeTimer = null;
		}, 120);
	}

	function handleFocusOut(e: FocusEvent) {
		const container = e.currentTarget as HTMLElement | null;
		const next = e.relatedTarget as Node | null;
		if (!container || !next || !container.contains(next)) {
			isFocused = false;
		}
	}

	$effect(() => {
		return () => {
			if (closeTimer) {
				clearTimeout(closeTimer);
				closeTimer = null;
			}
		};
	});

	function cardReveal(
		_node: Element,
		{ duration = 220 }: { duration?: number } = {}
	): TransitionConfig {
		return {
			duration,
			css: (t) => {
				const eased = 1 - Math.pow(1 - t, 3);
				const x = (1 - eased) * -8;
				const s = 0.985 + eased * 0.015;
				return `opacity: ${eased}; transform: translateX(${x.toFixed(2)}px) scale(${s.toFixed(4)});`;
			}
		};
	}
</script>

<div
	class="relative my-4 flex-none"
	role="group"
	aria-label="站长实时状态"
	onmouseenter={openPopover}
	onmouseleave={scheduleClose}
	onfocusin={() => (isFocused = true)}
	onfocusout={handleFocusOut}
>
	<div class="nav-author-avatar relative z-10">
		<a
			href="/"
			aria-label={isOnline ? '返回首页（站长在线）' : '返回首页（站长离线）'}
			class="relative block rounded-default"
		>
			{#if siteAvatar}
				<img
					src={siteAvatar}
					alt="Author"
					width="40"
					height="40"
					decoding="async"
					class="h-10 w-10 rounded-default object-cover shadow-sm ring-1 ring-ink-200 transition-transform duration-base ease-out-soft hover:scale-[1.02] dark:ring-ink-700"
				/>
			{:else}
				<div
					class="h-10 w-10 rounded-default bg-ink-200 shadow-sm ring-1 ring-ink-200 dark:bg-ink-700 dark:ring-ink-700"
				></div>
			{/if}
			<span
				class="absolute -bottom-0.5 -right-0.5 inline-flex h-2.5 w-2.5 rounded-full border-[1.5px] border-paper transition-colors duration-base dark:border-ink-900 {isOnline
					? 'bg-jade-500 dark:bg-jade-400'
					: 'bg-ink-400 dark:bg-ink-500'}"
			></span>
		</a>
	</div>

	{#if showDetails}
		<div
			class="absolute left-[calc(100%+0.75rem)] top-0 z-60 w-[392px] max-w-[calc(100vw-7.5rem)] origin-top-left"
			in:cardReveal={{ duration: 220 }}
			out:cardReveal={{ duration: 140 }}
		>
			<!-- 覆盖头像与弹层之间的空隙，避免移向卡片点击链接时误关 -->
			<span aria-hidden="true" class="absolute -left-3.5 top-0 h-full w-4"></span>

			<OwnerStatusCard variant="popover" status={statusOverride} />
		</div>
	{/if}
</div>

<style lang="postcss">
	@reference "$routes/layout.css";

	.nav-author-avatar::before {
		content: '';
		@apply absolute inset-0 -z-10 translate-x-1 translate-y-1 rounded-default border border-ink-300 transition-transform duration-base ease-out-soft dark:border-ink-700/60;
	}

	.nav-author-avatar:hover::before {
		transform: translate(2px, 2px);
	}
</style>
