<script lang="ts">
	import { browser } from '$app/environment';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import type {
		ExtensionResolvedRef,
		ExtensionTheme,
		ExtensionToastVariant,
		SiteEffectRule
	} from '$shared/extensions';
	import {
		getReducedMotionPreference,
		subscribeReducedMotionPreference,
		subscribeSystemDarkPreference
	} from '$lib/shared/dom/media-preferences';
	import { resolveTheme, themeManager } from '$lib/shared/theme/theme.svelte';
	import {
		EFFECT_LOAD_TIMEOUT_MS,
		isCircuitBroken,
		recordEffectFailure,
		recordEffectSuccess,
		withTimeout
	} from './effect-runtime';
	import { loadSiteEffectExtension } from './loader';
	import { createHostSDKv1, createSubscriberHub } from './sdk';
	import { acquireLightStylesheet } from './style-registry';

	interface Props {
		rule: SiteEffectRule;
		ref: ExtensionResolvedRef;
	}

	let { rule, ref }: Props = $props();

	let container = $state<HTMLDivElement | null>(null);
	let systemDark = $state(false);

	$effect(() => {
		if (!browser) return;
		systemDark = resolveTheme('system') === 'dark';
		return subscribeSystemDarkPreference((isDark) => {
			systemDark = isDark;
		});
	});

	const resolvedTheme = $derived.by<ExtensionTheme>(() => {
		if (themeManager.current === 'dark') return 'dark';
		if (themeManager.current === 'light') return 'light';
		return systemDark ? 'dark' : 'light';
	});

	const themeHub = createSubscriberHub<ExtensionTheme>();
	$effect(() => {
		themeHub.notify(resolvedTheme);
	});

	function notifyToast(message: string, variant: ExtensionToastVariant = 'info') {
		if (!browser) return;
		if (variant === 'success') toast.success(message);
		else if (variant === 'warning') toast.warning(message);
		else if (variant === 'error') toast.error(message);
		else toast.info(message);
	}

	$effect(() => {
		if (!browser || !container) return;

		const currentRule = rule;
		const currentRef = ref;
		const hostEl = container;

		if (isCircuitBroken(currentRef.id)) {
			return;
		}

		let disposed = false;
		const abortController = new AbortController();
		const cleanups: Array<() => void> = [];

		(async () => {
			try {
				let styleReady: Promise<void> = Promise.resolve();
				if (currentRef.style) {
					const sheet = acquireLightStylesheet(currentRef.style);
					cleanups.push(sheet.release);
					styleReady = sheet.ready;
				}

				const [mod] = await Promise.all([
					withTimeout(
						loadSiteEffectExtension(currentRef.entry),
						EFFECT_LOAD_TIMEOUT_MS,
						`site-effect ${currentRef.id}`
					),
					styleReady
				]);
				if (disposed) return;

				const slot = document.createElement('div');
				slot.className = 'w-full h-full';
				slot.dataset.grtSiteEffectSlot = currentRef.id;
				hostEl.appendChild(slot);
				cleanups.push(() => slot.remove());

				const sdk = createHostSDKv1({
					extensionId: currentRef.id,
					assetBase: currentRef.assetBase,
					signal: abortController.signal,
					context: {
						contentType: 'page',
						locale: 'zh-CN'
					},
					getTheme: () => resolvedTheme,
					subscribeTheme: themeHub.subscribe,
					getReducedMotion: getReducedMotionPreference,
					subscribeReducedMotion: subscribeReducedMotionPreference,
					notifyToast
				});

				const result = await mod.mount(
					slot,
					{
						params: currentRule.params ?? {}
					},
					sdk
				);

				if (disposed) {
					if (typeof result === 'function') result();
					return;
				}
				if (typeof result === 'function') {
					cleanups.push(result);
				}
				recordEffectSuccess(currentRef.id);
			} catch (err) {
				if (disposed) return;
				recordEffectFailure(currentRef.id);
				console.error(
					`[renderer][client-error] side=client code=site_effect_mount_failed path=${page.url.pathname} ext=${currentRef.id}`,
					err
				);
			}
		})();

		return () => {
			disposed = true;
			abortController.abort();
			while (cleanups.length > 0) {
				const fn = cleanups.pop();
				try {
					fn?.();
				} catch {
					// never allow cleanup error to break site navigation or rendering
				}
			}
		};
	});
</script>

<div
	bind:this={container}
	class="fixed inset-0 pointer-events-none z-40 overflow-hidden"
	aria-hidden="true"
	data-grt-site-effect={ref.id}
></div>
