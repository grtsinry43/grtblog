<script lang="ts">
	import { browser } from '$app/environment';
	import { page } from '$app/state';
	import { onMount, type Component } from 'svelte';
	import type {
		ExtensionResolvedRef,
		PublicSiteEffectsResponse,
		SiteEffectRule
	} from '$shared/extensions';
	import { getApi } from '$lib/shared/clients/api';
	import { isEffectsDisabledByUrl, scheduleIdle, withTimeout } from './effect-runtime';
	import {
		initSiteEffectMuteState,
		isSaveDataEnabled,
		resolveActiveSiteEffect,
		setSiteEffectEligible,
		siteEffectState
	} from './site-effect-matcher';

	type SiteEffectHostComponent = Component<{
		rule: SiteEffectRule;
		ref: ExtensionResolvedRef;
	}>;

	let config = $state<PublicSiteEffectsResponse | null>(null);
	let HostComponent = $state<SiteEffectHostComponent | null>(null);
	let loadingHost = false;

	const disabledByEnv = $derived.by(() => {
		if (!browser) return true;
		if (page.url.pathname.startsWith('/internal/')) return true;
		if (isEffectsDisabledByUrl(page.url.search)) return true;
		if (isSaveDataEnabled()) return true;
		return false;
	});

	const activeMatch = $derived.by(() => {
		if (disabledByEnv || !config) return null;
		return resolveActiveSiteEffect(config, page.url.pathname);
	});

	$effect(() => {
		setSiteEffectEligible(Boolean(activeMatch));
	});

	$effect(() => {
		if (!browser || !activeMatch || $siteEffectState.muted) return;
		if (HostComponent || loadingHost) return;
		loadingHost = true;
		import('./SiteEffectHost.svelte')
			.then((mod) => {
				HostComponent = mod.default;
			})
			.catch(() => {
				// Silent fallback: site continues unaffected
			})
			.finally(() => {
				loadingHost = false;
			});
	});

	onMount(() => {
		if (!browser) return;
		initSiteEffectMuteState();
		if (isEffectsDisabledByUrl() || isSaveDataEnabled()) {
			return;
		}

		let cancelled = false;
		const cancelIdle = scheduleIdle(() => {
			if (cancelled) return;
			const api = getApi();
			withTimeout(
				api<PublicSiteEffectsResponse>('/public/extensions/site-effects'),
				3000,
				'site-effects fetch'
			)
				.then((res) => {
					if (cancelled || !res) return;
					config = res;
				})
				.catch(() => {
					// Additive-only guarantee: silent failure, never disrupt site rendering
				});
		}, 300);

		return () => {
			cancelled = true;
			cancelIdle();
		};
	});
</script>

{#if activeMatch && !$siteEffectState.muted && HostComponent}
	<HostComponent rule={activeMatch.rule} ref={activeMatch.ref} />
{/if}
