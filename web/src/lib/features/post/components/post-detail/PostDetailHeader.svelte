<script lang="ts">
	import { postDetailCtx } from '#lib/features/post/context.ts';
	import { sameMetrics } from './selector-equals';
	import { formatDateCN, isDifferentDay } from '#lib/shared/utils/date.ts';
	import { calculateReadingTime, formatReadingTime } from '#lib/shared/utils/reading-time.ts';
	import { Calendar, Clock } from 'lucide-svelte';
	import Icon from '@iconify/svelte';
	import Badge from '#lib/ui/primitives/badge/Badge.svelte';
	import DetailBreadcrumb, { type BreadcrumbItem } from '#lib/ui/detail/DetailBreadcrumb.svelte';
	import ContentLikeButton from '#lib/features/analytics/components/ContentLikeButton.svelte';
	import TagList from '#lib/features/tag/components/TagList.svelte';
	import { buildCategoryPath } from '#lib/shared/utils/content-path.ts';
	import { RollingNumber } from '#lib/ui/animation/index.ts';
	import ReadingSettings from '#lib/features/reading/components/ReadingSettings.svelte';

	const titleStore = postDetailCtx.selectModelData((data) => data?.title ?? '');
	const postIdStore = postDetailCtx.selectModelData((data) => data?.id ?? 0);
	const createdAtStore = postDetailCtx.selectModelData((data) => data?.createdAt ?? '');
	const contentUpdatedAtStore = postDetailCtx.selectModelData(
		(data) => data?.contentUpdatedAt ?? ''
	);
	const contentStore = postDetailCtx.selectModelData((data) => data?.content ?? '');
	const showUpdated = $derived(isDifferentDay($createdAtStore, $contentUpdatedAtStore));
	const isHotStore = postDetailCtx.selectModelData((data) => data?.isHot ?? false);
	const metricsStore = postDetailCtx.selectModelData((data) => data?.metrics ?? null, {
		equals: sameMetrics
	});
	const tagsStore = postDetailCtx.selectModelData((data) => data?.tags ?? []);
	const categoryNameStore = postDetailCtx.selectModelData((data) => data?.categoryName ?? '');
	const categoryShortUrlStore = postDetailCtx.selectModelData(
		(data) => data?.categoryShortUrl ?? ''
	);
	const categoryLabel = $derived(($categoryNameStore || '').trim());
	const readingTime = $derived(calculateReadingTime($contentStore));
	const breadcrumbItems = $derived.by<BreadcrumbItem[]>(() => {
		const items: BreadcrumbItem[] = [
			{ label: '首页', href: '/' },
			{ label: '文章', href: '/posts' }
		];
		if (categoryLabel) {
			items.push({
				label: categoryLabel,
				href: $categoryShortUrlStore ? buildCategoryPath($categoryShortUrlStore) : undefined
			});
		}
		return items;
	});
</script>

<header class="max-w-4xl space-y-5">
	<DetailBreadcrumb items={breadcrumbItems} />

	<div class="space-y-4">
		<h1
			class="font-serif text-2xl leading-[1.2] font-medium tracking-tight text-ink-950 md:text-3xl lg:text-4xl dark:text-ink-50"
		>
			{$titleStore}
		</h1>

		<div class="flex flex-col gap-4">
			<div
				class="flex flex-wrap items-center gap-5 font-mono text-micro tracking-widest text-ink-400 uppercase"
			>
				{#if $isHotStore}
					{#snippet hotIcon()}
						<Icon icon="ph:fire-fill" class="size-4 text-cinnabar-500" />
					{/snippet}
					<Badge
						variant="soft"
						class="!border-cinnabar-500/20 !bg-cinnabar-500/5 !text-cinnabar-600 dark:!text-cinnabar-400"
						icon={hotIcon}
					>
						热门
					</Badge>
				{/if}
				<span class="flex items-center gap-1.5">
					<Calendar size={12} />
					{formatDateCN($createdAtStore)}{#if showUpdated}<span class="text-ink-400/70"
							>（更新于 {formatDateCN($contentUpdatedAtStore)}）</span
						>{/if}
				</span>
				<span class="flex items-center gap-1.5"
					><Clock size={12} /> {formatReadingTime(readingTime)}</span
				>
				<span class="flex items-center gap-1.5"
					>浏览 <RollingNumber value={$metricsStore?.views ?? 0} /></span
				>
				<span aria-hidden="true" class="opacity-40">·</span>
				<ContentLikeButton
					contentType="article"
					contentId={$postIdStore}
					likes={$metricsStore?.likes ?? 0}
					className="inline-flex items-center gap-1.5"
				/>
				<span aria-hidden="true" class="opacity-40">·</span>
				<span class="flex items-center gap-1.5"
					>评论 <RollingNumber value={$metricsStore?.comments ?? 0} /></span
				>
				<ReadingSettings class="sm:ml-auto" />
			</div>

			<TagList tags={$tagsStore} />
		</div>
	</div>
</header>
