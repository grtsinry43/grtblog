<script lang="ts">
	import type { SvmdComponentNode } from 'svmarkdown';
	import {
		EXTENSION_ID_REGEX,
		type ExtensionHostContext,
		type ExtensionResolvedRef
	} from '$shared/extensions';
	import { extractPlainTextFromNodes } from '#lib/shared/markdown/component-body.ts';
	import { extensionRefsCtx, resolveExtensionByIdClient } from '#lib/shared/extensions/context.ts';
	import ExtensionHost from '#lib/shared/extensions/ExtensionHost.svelte';

	let { node } = $props<{
		node?: SvmdComponentNode;
	}>();

	const ctxStore = extensionRefsCtx.selectModelData((data) => data);

	const rawProps = $derived<Record<string, unknown>>(node?.props ?? {});
	const extId = $derived(typeof rawProps.use === 'string' ? rawProps.use.trim() : '');
	const attrs = $derived.by(() => {
		const next: Record<string, string> = {};
		for (const [key, value] of Object.entries(rawProps)) {
			if (key !== 'use' && value !== undefined && value !== null) {
				next[key] = typeof value === 'string' ? value : String(value);
			}
		}
		return next;
	});
	const body = $derived(extractPlainTextFromNodes(node?.children));

	const matchedFromDev = $derived.by<ExtensionResolvedRef | null>(() => {
		if (!extId || !$ctxStore?.allowDevOverride || !$ctxStore.devOverrides) return null;
		return $ctxStore.devOverrides[extId] ?? null;
	});

	const matchedFromCtx = $derived.by<ExtensionResolvedRef | null>(() => {
		if (!extId || !$ctxStore?.extensions?.length) return null;
		return $ctxStore.extensions.find((item) => item.id === extId) ?? null;
	});

	let clientResolved = $state<ExtensionResolvedRef | null>(null);

	$effect(() => {
		if (matchedFromDev || matchedFromCtx) {
			clientResolved = null;
			return;
		}
		if (!$ctxStore?.allowClientResolve || !EXTENSION_ID_REGEX.test(extId)) {
			clientResolved = null;
			return;
		}
		let cancelled = false;
		void resolveExtensionByIdClient(extId).then((resolved) => {
			if (!cancelled) {
				clientResolved = resolved;
			}
		});
		return () => {
			cancelled = true;
		};
	});

	const resolvedRef = $derived(matchedFromDev ?? matchedFromCtx ?? clientResolved);
	const allowDevOverride = $derived(Boolean(matchedFromDev));
	const reloadNonce = $derived($ctxStore?.devReloadNonce ?? 0);
	const hostContext = $derived<ExtensionHostContext>({
		contentType: $ctxStore?.contentType ?? 'article',
		contentId: $ctxStore?.contentId,
		slug: $ctxStore?.slug,
		title: $ctxStore?.title,
		locale: $ctxStore?.locale ?? 'zh-CN'
	});
</script>

<ExtensionHost
	{extId}
	{resolvedRef}
	{attrs}
	{body}
	context={hostContext}
	{allowDevOverride}
	{reloadNonce}
/>
