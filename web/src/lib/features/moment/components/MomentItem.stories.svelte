<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import MomentItem from './MomentItem.svelte';

	const { Story } = defineMeta({
		title: 'Features/MomentItem',
		component: MomentItem
	});
</script>

<script lang="ts">
	import type { MomentSummary } from '#lib/features/moment/types.ts';

	const warmCover = `data:image/svg+xml,${encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 450">
			<defs>
				<linearGradient id="sky" x1="0" y1="0" x2="1" y2="1">
					<stop offset="0%" stop-color="#c2410c"/>
					<stop offset="50%" stop-color="#d97706"/>
					<stop offset="100%" stop-color="#431407"/>
				</linearGradient>
			</defs>
			<rect width="800" height="450" fill="url(#sky)"/>
			<circle cx="580" cy="150" r="72" fill="#fef3c7" opacity="0.82"/>
			<path d="M0 320 Q200 260 400 310 T800 280 L800 450 L0 450 Z" fill="#292524" opacity="0.65"/>
		</svg>`
	)}`;

	const coastCover = `data:image/svg+xml,${encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 450">
			<defs>
				<linearGradient id="sea" x1="0" y1="0" x2="1" y2="1">
					<stop offset="0%" stop-color="#134e4a"/>
					<stop offset="55%" stop-color="#0f766e"/>
					<stop offset="100%" stop-color="#1e293b"/>
				</linearGradient>
			</defs>
			<rect width="800" height="450" fill="url(#sea)"/>
			<path d="M0 260 Q260 220 520 270 T800 240 L800 450 L0 450 Z" fill="#0f172a" opacity="0.55"/>
			<path d="M0 350 Q320 310 620 360 T800 340 L800 450 L0 450 Z" fill="#14532d" opacity="0.7"/>
		</svg>`
	)}`;

	const darkCover = `data:image/svg+xml,${encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 450">
			<defs>
				<linearGradient id="night" x1="0" y1="0" x2="1" y2="1">
					<stop offset="0%" stop-color="#09090b"/>
					<stop offset="60%" stop-color="#115e59"/>
					<stop offset="100%" stop-color="#0c0a09"/>
				</linearGradient>
			</defs>
			<rect width="800" height="450" fill="url(#night)"/>
			<rect x="210" y="90" width="380" height="250" rx="8" fill="#f8fafc" opacity="0.9"/>
			<rect x="210" y="90" width="380" height="32" rx="8" fill="#1e40af" opacity="0.85"/>
		</svg>`
	)}`;

	const baseMoment: Omit<MomentSummary, 'id' | 'title' | 'shortUrl' | 'summary'> = {
		views: 279,
		comments: 1,
		likes: 12,
		topics: [],
		isTop: false,
		isHot: false,
		isOriginal: true,
		createdAt: '2026-11-18T10:00:00Z',
		updatedAt: '2026-11-18T10:00:00Z',
		contentUpdatedAt: '2026-11-18T10:00:00Z'
	};

	const gridMoments: MomentSummary[] = [
		{
			...baseMoment,
			id: 1,
			shortUrl: 'new-map',
			title: '给生活开点新地图',
			summary:
				'说实话，从我下半年开始，开始慢慢地忘记自己是个学生的身份了。然后我也发现，我可能天生就喜欢在陌生街区里漫无目的地走。',
			columnName: '简单记录',
			image: [warmCover, coastCover, darkCover, warmCover, coastCover],
			isTop: true
		},
		{
			...baseMoment,
			id: 2,
			shortUrl: 'afterglow',
			title: '一些忙碌之外的余温',
			summary:
				'这个月真的过得很快，也过得很满。工作压力是真的，疲惫也是真的，但那些开心的事情也都真实地留了下来。',
			columnName: '生活感悟',
			image: [coastCover],
			views: 5993,
			comments: 11,
			createdAt: '2026-08-20T10:00:00Z',
			contentUpdatedAt: '2026-08-20T10:00:00Z'
		},
		{
			...baseMoment,
			id: 3,
			shortUrl: 'linux-desktop',
			title: '25 年的当下，重新聊一聊 linux 桌面的可用与生态',
			summary:
				'都 2025 年了，如今的 linux 桌面使用体验究竟怎么样？问题百出？满足日用？还是甚至已经可以在主力机上长期停留？',
			columnName: '简单记录',
			image: [darkCover, warmCover, coastCover],
			views: 1240,
			comments: 8,
			createdAt: '2026-01-13T10:00:00Z',
			contentUpdatedAt: '2026-01-15T10:00:00Z'
		},
		{
			...baseMoment,
			id: 4,
			shortUrl: 'text-only',
			title: '无图手记：关于纸墨质感与留白的随想',
			summary:
				'一张没有配图的卡片，靠的是留白、字距、行高和那一道细细的青瓷分隔线撑起呼吸感。当列表里图文混排时，无图卡片反而像呼吸的停顿，让整页节奏松弛下来。',
			columnName: '随笔',
			views: 412,
			comments: 3,
			createdAt: '2026-02-04T10:00:00Z',
			contentUpdatedAt: '2026-02-04T10:00:00Z'
		}
	];
</script>

<Story name="GridComparison">
	{#snippet template()}
		<div class="mx-auto max-w-5xl p-8">
			<div class="grid grid-cols-1 gap-8 sm:grid-cols-2 lg:grid-cols-3">
				{#each gridMoments as moment (moment.id)}
					<MomentItem {moment} priority />
				{/each}
			</div>
		</div>
	{/snippet}
</Story>

<Story name="WithCover">
	{#snippet template()}
		<div class="mx-auto max-w-[340px] p-8">
			<MomentItem moment={gridMoments[0]} priority />
		</div>
	{/snippet}
</Story>

<Story name="DarkCoverLongTitle">
	{#snippet template()}
		<div class="mx-auto max-w-[340px] p-8">
			<MomentItem moment={gridMoments[2]} priority />
		</div>
	{/snippet}
</Story>

<Story name="TextOnly">
	{#snippet template()}
		<div class="mx-auto max-w-[340px] p-8">
			<MomentItem moment={gridMoments[3]} priority />
		</div>
	{/snippet}
</Story>
