<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import MobileNavBar from './MobileNavBar.svelte';

	const { Story } = defineMeta({
		title: 'Layout/MobileNavBar',
		component: MobileNavBar,
		parameters: {
			layout: 'fullscreen',
			viewport: {
				defaultViewport: 'mobile1'
			}
		}
	});
</script>

<script lang="ts">
	import type { NavMenuItem } from '#lib/features/navigation/types.ts';
	import { websiteInfoCtx } from '#lib/features/website-info/context.ts';
	import { detailPanelCtx } from '#lib/shared/detail-panel/context.ts';
	import DetailHeroBg from '#lib/ui/detail/DetailHeroBg.svelte';

	websiteInfoCtx.mountModelData(() => ({
		website_name: '墨 手记'
	}));

	detailPanelCtx.mountModelData(() => ({
		kind: 'post',
		title: '25 年的当下，重新聊一聊 Linux 桌面的可用与生态',
		toc: [
			{ name: '走过的弯路', anchor: 'section-1' },
			{ name: '日常开发体验', anchor: 'section-2' },
			{ name: '生态与未来', anchor: 'section-3' }
		],
		relatedMoments: [
			{
				id: 1,
				title: '一些忙碌之外的余温',
				shortUrl: 'afterglow',
				summary: '记录最近的折腾与生活片段。',
				createdAt: '2026-08-20T10:00:00Z'
			}
		],
		relatedPosts: [],
		contentRoot: null,
		activeAnchor: 'section-1'
	}));

	const menuTree: NavMenuItem[] = [
		{ id: 1, name: '首页', url: '/', icon: 'home' },
		{ id: 2, name: '文章', url: '/posts', icon: 'file-text' },
		{ id: 3, name: '手记', url: '/moments', icon: 'notebook-pen' },
		{
			id: 4,
			name: '归档',
			url: '/timeline',
			icon: 'archive',
			children: [
				{ id: 41, name: '时间线', url: '/timeline', icon: 'calendar' },
				{ id: 42, name: '分类', url: '/categories', icon: 'folder' },
				{ id: 43, name: '标签', url: '/tags', icon: 'tag' }
			]
		}
	];

	const heroSrc = `data:image/svg+xml,${encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 500">
			<defs>
				<linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
					<stop offset="0%" stop-color="#0f766e"/>
					<stop offset="50%" stop-color="#1d4ed8"/>
					<stop offset="100%" stop-color="#7c2d12"/>
				</linearGradient>
			</defs>
			<rect width="800" height="500" fill="url(#bg)"/>
		</svg>`
	)}`;
</script>

<Story name="OverColoredHero">
	{#snippet template()}
		<div class="relative min-h-[160vh] bg-ink-50 dark:bg-ink-900">
			<MobileNavBar {menuTree} />
			<DetailHeroBg src={heroSrc} />
			<main class="relative z-10 px-4 pt-18 pb-16">
				<div class="space-y-6">
					<p class="hidden font-mono text-micro text-amber-600 md:block dark:text-amber-400">
						提示：MobileNavBar 仅在 &lt; 768px 视口显示，请在 Storybook 顶栏切换为移动端视口。
					</p>
					<h1 class="font-serif text-2xl font-medium text-ink-950 dark:text-ink-50">
						有彩色头图氛围时的顶部沉浸预览
					</h1>
					<p class="font-serif text-sm leading-loose text-ink-600 dark:text-ink-400">
						在页面最顶部时，导航栏背景完全透明，直接融入头图染出的柔和氛围；向下滚动超过 50px
						后，会平滑浮现为素纸底色与 1px
						底边线，并切换显示当前文章标题。点击左上角头像可展开全屏菜单，点击右上角图标可打开目录抽屉。
					</p>
					{#each [1, 2, 3, 4, 5, 6] as idx (idx)}
						<p class="font-serif text-sm leading-loose text-ink-600/80 dark:text-ink-400/80">
							第 {idx} 段滚动占位内容：在宣纸与墨色之间寻找克制的呼吸感，让阅读本身成为主角，而不是被厚重的浮层控件打断注意力。
						</p>
					{/each}
				</div>
			</main>
		</div>
	{/snippet}
</Story>

<Story name="PlainPaper">
	{#snippet template()}
		<div class="relative min-h-[140vh] bg-ink-50 dark:bg-ink-900">
			<MobileNavBar {menuTree} />
			<main class="relative z-10 px-4 pt-18 pb-16">
				<div class="space-y-6">
					<p class="hidden font-mono text-micro text-amber-600 md:block dark:text-amber-400">
						提示：MobileNavBar 仅在 &lt; 768px 视口显示，请在 Storybook 顶栏切换为移动端视口。
					</p>
					<h1 class="font-serif text-2xl font-medium text-ink-950 dark:text-ink-50">
						无头图纯纸面顶部预览
					</h1>
					<p class="font-serif text-sm leading-loose text-ink-600 dark:text-ink-400">
						在无头图页面中，顶部初始态完全融入纸面，向下滚动后自然出现细线页眉。
					</p>
				</div>
			</main>
		</div>
	{/snippet}
</Story>
