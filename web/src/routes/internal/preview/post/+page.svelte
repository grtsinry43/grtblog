<script lang="ts">
	import { onMount } from 'svelte';
	import { browser } from '$app/env';
	import PostDetail from '#lib/features/post/components/PostDetail.svelte';
	import type { ContentExtInfo } from '#lib/shared/markdown/image-ext-info.ts';
	import type { PostDetail as PostDetailModel, TOCNode, Tag } from '#lib/features/post/types.ts';
	import { windowMessage } from '#lib/shared/actions/window-message.ts';
	import { postDetailCtx } from '#lib/features/post/context.ts';
	import type { ContentPresentation, ExtensionResolvedRef } from '$shared/extensions';

	type PreviewPostPayload = {
		id?: number;
		title?: string;
		summary?: string;
		leadIn?: string | null;
		content?: string;
		contentHash?: string;
		shortUrl?: string;
		cover?: string | null;
		categoryId?: number | null;
		commentAreaId?: number | null;
		extInfo?: ContentExtInfo | null;
		presentation?: ContentPresentation | null;
		toc?: TOCNode[];
		tags?: Tag[];
		metrics?: PostDetailModel['metrics'];
		isPublished?: boolean;
		isTop?: boolean;
		isHot?: boolean;
		isOriginal?: boolean;
		createdAt?: string;
		updatedAt?: string;
		authorId?: number;
		devExtensions?: ExtensionResolvedRef[];
		devReloadNonce?: number;
	};

	postDetailCtx.mountModelData(() => null);
	const { updateModelData } = postDetailCtx.useModelActions();

	let hasPayload = $state(false);
	let devExtensions = $state<ExtensionResolvedRef[]>([]);
	let devReloadNonce = $state(0);

	const applyPayload = (payload: PreviewPostPayload) => {
		const nowIso = new Date().toISOString();
		devExtensions = Array.isArray(payload.devExtensions) ? payload.devExtensions : [];
		devReloadNonce = typeof payload.devReloadNonce === 'number' ? payload.devReloadNonce : 0;
		updateModelData(() => ({
			id: payload.id ?? 0,
			title: payload.title ?? '未命名',
			summary: payload.summary ?? '',
			aiSummary: null,
			content: payload.content ?? '',
			contentHash: payload.contentHash ?? '',
			leadIn: payload.leadIn ?? null,
			toc: payload.toc,
			authorId: payload.authorId ?? 0,
			shortUrl: payload.shortUrl ?? '',
			cover: payload.cover ?? undefined,
			categoryId: payload.categoryId ?? null,
			commentAreaId: payload.commentAreaId ?? null,
			extInfo: payload.extInfo ?? null,
			presentation: payload.presentation ?? null,
			isPublished: payload.isPublished ?? false,
			tags: payload.tags ?? [],
			metrics: payload.metrics,
			isTop: payload.isTop ?? false,
			isHot: payload.isHot ?? false,
			isOriginal: payload.isOriginal ?? true,
			contentUpdatedAt: payload.updatedAt ?? nowIso,
			createdAt: payload.createdAt ?? nowIso,
			updatedAt: payload.updatedAt ?? nowIso
		}));
		hasPayload = true;
	};

	const handleMessage = (event: MessageEvent) => {
		if (!browser) return;
		if (event.source !== window.parent) return;
		const data = event.data as { type?: string; payload?: PreviewPostPayload } | null;
		if (!data || data.type !== 'grtblog-preview:post') return;
		applyPayload(data.payload ?? {});
	};

	onMount(() => {
		if (!browser) return;
		window.parent?.postMessage({ type: 'grtblog-preview:ready' }, '*');
	});
</script>

<div class="min-h-screen" use:windowMessage={{ handler: handleMessage }}>
	{#if hasPayload}
		<PostDetail preview {devExtensions} {devReloadNonce} />
	{:else}
		<div class="flex min-h-screen items-center justify-center text-sm text-ink-400">
			等待预览数据...
		</div>
	{/if}
</div>
