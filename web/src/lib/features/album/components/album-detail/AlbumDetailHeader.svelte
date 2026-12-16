<script lang="ts">
	import { albumDetailCtx } from '#lib/features/album/context.ts';
	import { formatCaptureDate } from '#lib/features/album/lib/exif.ts';
	import ContentLikeButton from '#lib/features/analytics/components/ContentLikeButton.svelte';
	import { RollingNumber } from '#lib/ui/animation/index.ts';
	import { FadeIn } from '#lib/ui/animation/index.ts';
	import SafeMarkdownView from '#lib/shared/markdown/SafeMarkdownView.svelte';

	const title = albumDetailCtx.selectModelData((d) => d?.title ?? '');
	const description = albumDetailCtx.selectModelData((d) => d?.description ?? null);
	const createdAt = albumDetailCtx.selectModelData((d) => d?.createdAt ?? '');
	const photoCount = albumDetailCtx.selectModelData((d) => d?.photoCount ?? 0);
	const albumId = albumDetailCtx.selectModelData((d) => d?.id ?? 0);
	const metrics = albumDetailCtx.selectModelData((d) => d?.metrics ?? null, {
		equals: (a, b) => a?.views === b?.views && a?.likes === b?.likes && a?.comments === b?.comments
	});

	const dateStr = $derived(formatCaptureDate($createdAt) ?? '');
</script>

<header class="relative mb-10 sm:mb-14">
	<FadeIn y={10} duration={800}>
		<div class="flex items-center gap-3 font-mono text-micro">
			<a
				href="/albums"
				class="tracking-[0.2em] text-jade-700 uppercase transition-colors hover:text-jade-600 dark:text-jade-400 dark:hover:text-jade-300"
			>
				← 相册
			</a>
			<span
				aria-hidden="true"
				class="h-px flex-1 bg-gradient-to-r from-ink-200 to-ink-200/30 dark:from-ink-800 dark:to-ink-800/30"
			></span>
			<span class="tabular-nums text-ink-500 dark:text-ink-400">
				{dateStr} · {$photoCount} 张
			</span>
		</div>

		<h1
			class="mt-5 font-serif text-3xl font-bold tracking-wide text-balance text-ink-900 md:text-4xl dark:text-ink-50"
		>
			{$title}
		</h1>

		{#if $description}
			<div class="mt-4 max-w-2xl text-[15px] leading-[1.85] text-ink-500 dark:text-ink-400">
				<SafeMarkdownView content={$description} />
			</div>
		{/if}

		<div
			class="mt-6 flex flex-wrap items-center gap-3 font-mono text-micro tracking-[0.16em] text-ink-800/45 uppercase dark:text-ink-200/45"
		>
			<span class="flex items-center gap-1.5">
				浏览 <RollingNumber value={$metrics?.views ?? 0} />
			</span>
			<span aria-hidden="true" class="opacity-40">·</span>
			<ContentLikeButton
				contentType="album"
				contentId={$albumId}
				likes={$metrics?.likes ?? 0}
				className="inline-flex items-center gap-1.5"
			/>
			<span aria-hidden="true" class="opacity-40">·</span>
			<span class="flex items-center gap-1.5">
				评论 <RollingNumber value={$metrics?.comments ?? 0} />
			</span>
		</div>
	</FadeIn>
</header>
