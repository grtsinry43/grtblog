<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import Sidebar from './Sidebar.svelte';

	const { Story } = defineMeta({
		title: 'Layout/Sidebar',
		component: Sidebar,
		parameters: {
			layout: 'fullscreen'
		}
	});
</script>

<script lang="ts">
	import type { NavMenuItem } from '#lib/features/navigation/types.ts';
	import { websiteInfoCtx } from '#lib/features/website-info/context.ts';

	websiteInfoCtx.mountModelData(() => ({
		website_name: '墨 手记'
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
		},
		{ id: 5, name: '友链', url: '/friends', icon: 'users' }
	];
</script>

<Story name="Default">
	{#snippet template()}
		<div class="min-h-screen bg-ink-50 dark:bg-ink-900">
			<Sidebar {menuTree} />
			<main class="pl-24">
				<div class="mx-auto max-w-3xl space-y-4 px-8 py-16">
					<h1 class="font-serif text-2xl font-medium text-ink-900 dark:text-ink-100">
						桌面端侧边导航栏预览
					</h1>
					<p class="font-serif text-sm leading-relaxed text-ink-600 dark:text-ink-400">
						将鼠标悬停在左侧图标上，可预览青瓷滑动指示条与「归档」二级弹出菜单；底部包含搜索、全局窗口与主题切换控件。
					</p>
				</div>
			</main>
		</div>
	{/snippet}
</Story>
