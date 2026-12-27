<script lang="ts">
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { getCommentTree } from '#lib/features/comment/api.ts';
	import CommentForm from './CommentForm.svelte';
	import CommentList from './CommentList.svelte';
	import {
		MessageSquare,
		Globe,
		ChevronLeft,
		ChevronRight,
		ChevronDown,
		Lock,
		Copy,
		Check
	} from 'lucide-svelte';
	import { commentAreaCtx } from '#lib/features/comment/context.ts';
	import { browser } from '$app/env';
	import { onDestroy } from 'svelte';
	import { getOrCreateVisitorId } from '#lib/shared/visitor/visitor-id.ts';
	import { realtimeWSCore } from '#lib/shared/ws/realtime-core.ts';
	import type { SiteActivityPayload } from '#lib/features/realtime-activity/types.ts';
	import { userStore } from '#lib/shared/stores/userStore.ts';
	import { authModalStore } from '#lib/shared/stores/authModalStore.ts';

	let {
		areaId,
		commentsCount = 0,
		fediverseObjectUrl = null
	}: {
		areaId: number;
		commentsCount?: number;
		fediverseObjectUrl?: string | null;
	} = $props();
	const createInitialModel = () => ({
		areaId,
		comments: [],
		isLoading: true,
		isError: false,
		replyingTo: null,
		editingComment: null,
		highlightedCommentId: null,
		isLoggedIn: $userStore.isLogin,
		guestName: '',
		guestEmail: '',
		guestSite: '',
		commentsCount,
		total: commentsCount,
		page: 1,
		size: 10,
		isClosed: false,
		requireModeration: false
	});

	let currentPage = $state(1);
	const pageSize = 10;
	const viewerVisitorId = $derived.by(() => (browser ? getOrCreateVisitorId() : ''));
	const viewerKey = $derived.by(() => `${$userStore.userInfo?.id ?? 0}:${viewerVisitorId}`);

	const query = createQuery(() => ({
		queryKey: ['comments', areaId, currentPage, viewerKey],
		queryFn: () =>
			getCommentTree(undefined, areaId, currentPage, pageSize, viewerVisitorId || undefined)
	}));

	commentAreaCtx.mountModelData(() => createInitialModel());
	const { updateModelData } = commentAreaCtx.useModelActions();
	const commentAreaModel = commentAreaCtx.selectModelData((data) => data);
	const queryClient = useQueryClient();

	// Invalidate comment queries when a new comment arrives for this area via WebSocket
	const unsubscribeComment = realtimeWSCore.onContent((payload: unknown) => {
		if (!payload || typeof payload !== 'object') return;
		const p = payload as Partial<SiteActivityPayload>;
		if (p.type !== 'site.activity') return;
		if (p.event !== 'comment.created' && p.event !== 'comment.approved') return;
		if (!p.commentAreaId || p.commentAreaId !== areaId) return;
		queryClient.invalidateQueries({ queryKey: ['comments', areaId] });
	});
	onDestroy(() => unsubscribeComment());

	const displayCount = $derived(commentsCount);

	$effect(() => {
		const data = query.data;
		updateModelData((prev) => ({
			...(prev ?? createInitialModel()),
			areaId,
			comments: data?.items ?? prev?.comments ?? [],
			isLoading: query.isLoading,
			isError: query.isError,
			commentsCount,
			total: data?.total ?? prev?.total ?? commentsCount,
			page: data?.page ?? prev?.page ?? 1,
			size: data?.size ?? prev?.size ?? 10,
			isClosed: data?.isClosed ?? prev?.isClosed ?? false,
			requireModeration: data?.requireModeration ?? prev?.requireModeration ?? false
		}));
	});

	$effect(() => {
		updateModelData((prev) => (prev ? { ...prev, isLoggedIn: $userStore.isLogin } : prev));
	});

	const totalPages = $derived(Math.ceil(($commentAreaModel?.total ?? 0) / pageSize));
	const normalizedObjectUrl = $derived((fediverseObjectUrl ?? '').trim());
	const showFediverseSection = $derived(normalizedObjectUrl.length > 0);
	const fediverseInstanceDomainStorageKey = 'comment:fediverse-instance-domain';
	let copied = $state(false);
	let instanceDomain = $state('');
	let instanceDomainHydrated = $state(false);

	const handlePageChange = (page: number) => {
		if (page < 1 || page > totalPages) return;
		currentPage = page;
		// Scroll to top of comment area
		document.getElementById('comment-area')?.scrollIntoView({ behavior: 'smooth' });
	};

	const copyObjectUrl = async () => {
		if (!browser || !normalizedObjectUrl) return;
		try {
			await navigator.clipboard.writeText(normalizedObjectUrl);
			copied = true;
			setTimeout(() => {
				copied = false;
			}, 1400);
		} catch {
			copied = false;
		}
	};

	const openOnInstance = () => {
		if (!browser || !normalizedObjectUrl) return;
		const domain = instanceDomain
			.trim()
			.replace(/^https?:\/\//, '')
			.replace(/\/+$/, '');
		if (!domain) return;
		window.open(
			`https://${domain}/authorize_interaction?uri=${encodeURIComponent(normalizedObjectUrl)}`,
			'_blank',
			'noopener,noreferrer'
		);
	};

	$effect(() => {
		if (!browser || instanceDomainHydrated) return;
		const stored = localStorage.getItem(fediverseInstanceDomainStorageKey);
		if (stored) {
			instanceDomain = stored.trim();
		}
		instanceDomainHydrated = true;
	});

	$effect(() => {
		if (!browser || !instanceDomainHydrated) return;
		const trimmedDomain = instanceDomain.trim();
		if (!trimmedDomain) {
			localStorage.removeItem(fediverseInstanceDomainStorageKey);
			return;
		}
		localStorage.setItem(fediverseInstanceDomainStorageKey, trimmedDomain);
	});
</script>

<div class="mt-16 pt-10 border-t border-ink-100 dark:border-ink-800/50" id="comments">
	<div class="w-full font-serif text-ink-900 dark:text-ink-100" id="comment-area">
		<!-- Header -->
		<div class="flex items-center justify-between mb-12 text-ink-900 dark:text-ink-100">
			<div class="flex items-center gap-3">
				<MessageSquare size={18} strokeWidth={1.5} />
				<h3 class="font-serif text-lg tracking-widest font-medium">发表评论</h3>
				{#if displayCount > 0}
					<span class="text-xs font-serif text-ink-800 dark:text-ink-200 opacity-60 ml-2"
						>{displayCount} 条</span
					>
				{/if}
			</div>
			{#if !$userStore.isLogin}
				<button
					onclick={() => authModalStore.open('comment-area')}
					class="text-[10px] text-ink-800/40 dark:text-ink-200/40 hover:text-jade-600 dark:hover:text-jade-400 underline decoration-dotted underline-offset-4 font-serif transition-colors outline-none"
				>
					[ 登录后评论 ]
				</button>
			{:else}
				<div class="text-[10px] text-jade-700 dark:text-jade-400 font-serif tracking-wide">
					已登录，评论将自动使用账号身份
				</div>
			{/if}
		</div>

		<div class="mb-16">
			{#if $commentAreaModel?.isClosed}
				<div
					class="flex flex-col items-center justify-center p-8 rounded-default bg-ink-50 dark:bg-ink-900/30 border border-ink-100 dark:border-ink-800 text-ink-400 dark:text-ink-600 space-y-3"
				>
					<div class="p-3 rounded-full bg-ink-100 dark:bg-ink-800">
						<Lock size={20} />
					</div>
					<span class="text-sm font-serif tracking-widest">评论已关闭</span>
				</div>
			{:else}
				<CommentForm />
			{/if}
		</div>
	</div>

	{#if showFediverseSection}
		<div class="mb-12 -mt-6">
			<details class="group">
				<summary
					class="inline-flex items-center gap-2 text-xs text-ink-500 dark:text-ink-400 hover:text-jade-600 dark:hover:text-jade-400 transition-colors font-serif tracking-wider cursor-pointer list-none outline-none"
				>
					<Globe size={13} strokeWidth={1.75} />
					<span>在联邦宇宙 (Fediverse) 上互动</span>
					<ChevronDown
						size={13}
						class="text-ink-400 dark:text-ink-500 group-open:rotate-180 transition-transform duration-300"
					/>
				</summary>
				<div
					class="mt-3 rounded-default border border-ink-200/70 bg-ink-50/60 p-4 dark:border-ink-800/70 dark:bg-ink-900/40 animate-in slide-in-from-top-2 duration-300"
				>
					<div class="space-y-3.5">
						<div>
							<label
								for="fediverse-object-url"
								class="mb-1.5 block font-serif text-[11px] tracking-wide text-ink-600 dark:text-ink-400"
							>
								ActivityPub 对象地址
							</label>
							<div
								class="flex h-9 w-full items-center gap-2 rounded-default border border-ink-200/80 bg-ink-0/80 pl-3 pr-1.5 transition-colors hover:border-ink-300 dark:border-ink-800 dark:bg-ink-950/60 dark:hover:border-ink-700"
							>
								<input
									id="fediverse-object-url"
									readonly
									value={normalizedObjectUrl}
									class="min-w-0 flex-1 truncate border-none bg-transparent p-0 text-left font-mono text-[12px] text-ink-700 select-all outline-none dark:text-ink-300"
								/>
								<button
									type="button"
									class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-default text-ink-400 transition-colors hover:bg-ink-100 hover:text-ink-800 outline-none dark:text-ink-500 dark:hover:bg-ink-800 dark:hover:text-ink-100"
									title={copied ? '已复制' : '复制'}
									aria-label="复制 ActivityPub 对象地址"
									onclick={copyObjectUrl}
								>
									{#if copied}
										<Check size={14} class="text-jade-600 dark:text-jade-400" />
									{:else}
										<Copy size={14} />
									{/if}
								</button>
							</div>
							<p class="mt-1.5 text-[11px] leading-relaxed text-ink-400 dark:text-ink-500">
								复制此地址，在你的实例中搜索即可找到这篇内容。
							</p>
						</div>

						<div class="border-t border-ink-200/50 pt-3.5 dark:border-ink-800/60">
							<label
								for="fediverse-instance-domain"
								class="mb-1.5 block font-serif text-[11px] tracking-wide text-ink-600 dark:text-ink-400"
							>
								或输入你的实例域名，直接跳转互动
							</label>
							<div class="flex flex-col gap-2 sm:flex-row sm:items-center">
								<input
									id="fediverse-instance-domain"
									type="text"
									bind:value={instanceDomain}
									onkeydown={(e) => {
										if (e.key === 'Enter' && instanceDomain.trim()) {
											e.preventDefault();
											openOnInstance();
										}
									}}
									placeholder="例如 mastodon.social"
									class="h-9 min-w-0 flex-1 rounded-default border border-ink-200/80 bg-ink-0/80 px-3 font-mono text-[12px] text-ink-900 placeholder:text-ink-400 transition-colors outline-none hover:border-ink-300 focus:border-jade-500/60 focus:bg-ink-0 dark:border-ink-800 dark:bg-ink-950/60 dark:text-ink-100 dark:placeholder:text-ink-600 dark:hover:border-ink-700 dark:focus:border-jade-500/50 dark:focus:bg-ink-950"
								/>
								<button
									type="button"
									onclick={openOnInstance}
									disabled={!instanceDomain.trim()}
									class="inline-flex h-9 shrink-0 items-center justify-center rounded-default bg-ink-900 px-4 font-serif text-xs tracking-wider text-ink-50 whitespace-nowrap transition-colors hover:bg-jade-600 disabled:cursor-not-allowed disabled:opacity-40 dark:bg-ink-200 dark:text-ink-900 dark:hover:bg-jade-600 dark:hover:text-white"
								>
									在我的实例上互动
								</button>
							</div>
						</div>
					</div>
				</div>
			</details>
		</div>
	{/if}

	<CommentList />

	{#if totalPages > 1}
		<div class="flex items-center justify-center gap-2 mt-8 mb-12">
			<button
				class="p-2 rounded-lg text-ink-500 hover:bg-ink-100 dark:text-ink-400 dark:hover:bg-ink-800 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
				disabled={currentPage === 1}
				onclick={() => handlePageChange(currentPage - 1)}
				aria-label="上一页"
			>
				<ChevronLeft size={16} />
			</button>

			<div class="flex items-center gap-1 font-mono text-xs text-ink-600 dark:text-ink-400">
				<span>{currentPage}</span>
				<span class="text-ink-300 dark:text-ink-700">/</span>
				<span>{totalPages}</span>
			</div>

			<button
				class="p-2 rounded-lg text-ink-500 hover:bg-ink-100 dark:text-ink-400 dark:hover:bg-ink-800 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
				disabled={currentPage === totalPages}
				onclick={() => handlePageChange(currentPage + 1)}
				aria-label="下一页"
			>
				<ChevronRight size={16} />
			</button>
		</div>
	{/if}
</div>
