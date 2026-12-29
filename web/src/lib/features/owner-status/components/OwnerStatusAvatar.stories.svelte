<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import OwnerStatusAvatar from './OwnerStatusAvatar.svelte';

	const { Story } = defineMeta({
		title: 'Features/OwnerStatus/OwnerStatusAvatar',
		component: OwnerStatusAvatar,
		parameters: {
			layout: 'fullscreen'
		}
	});
</script>

<script lang="ts">
	import type { OwnerStatus } from '#lib/features/owner-status/types.ts';
	import { websiteInfoCtx } from '#lib/features/website-info/context.ts';

	websiteInfoCtx.mountModelData(() => ({
		website_name: '墨 手记'
	}));

	const nowSec = Math.floor(Date.now() / 1000);

	const mockAvatar = `data:image/svg+xml,${encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120">
			<defs>
				<linearGradient id="av" x1="0" y1="0" x2="1" y2="1">
					<stop offset="0%" stop-color="#0f766e"/>
					<stop offset="100%" stop-color="#1c1917"/>
				</linearGradient>
			</defs>
			<rect width="120" height="120" fill="url(#av)"/>
			<circle cx="60" cy="46" r="20" fill="#fbf9f5" fill-opacity="0.9"/>
			<path d="M24 108 C28 80 92 80 96 108" fill="#fbf9f5" fill-opacity="0.88"/>
		</svg>`
	)}`;

	const albumCover = `data:image/svg+xml,${encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200">
			<defs>
				<linearGradient id="m" x1="0" y1="0" x2="1" y2="1">
					<stop offset="0%" stop-color="#115e59"/>
					<stop offset="100%" stop-color="#292524"/>
				</linearGradient>
			</defs>
			<rect width="200" height="200" fill="url(#m)"/>
			<circle cx="100" cy="100" r="56" fill="none" stroke="#5eead4" stroke-opacity="0.35" stroke-width="2"/>
		</svg>`
	)}`;

	const gameCover = `data:image/svg+xml,${encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 320">
			<defs>
				<linearGradient id="gc" x1="0" y1="0" x2="1" y2="1">
					<stop offset="0%" stop-color="#1c1917"/>
					<stop offset="55%" stop-color="#0f766e"/>
					<stop offset="100%" stop-color="#134e4a"/>
				</linearGradient>
			</defs>
			<rect width="400" height="320" fill="url(#gc)"/>
			<circle cx="300" cy="96" r="38" fill="#99f6e4" fill-opacity="0.55"/>
			<path d="M0 228 L120 140 L230 212 L320 132 L400 198 L400 320 L0 320 Z" fill="#0c0a09" fill-opacity="0.72"/>
		</svg>`
	)}`;

	const onlineStatus: OwnerStatus = {
		ok: 1,
		process: 'Elden Ring',
		extend: '探索交界地，顺便听一张环境原声',
		category: 'game',
		game: {
			name: 'Elden Ring',
			cover: gameCover,
			slogan: '褪色者啊，踏上成为艾尔登之王的旅途',
			desc: '辽阔无缝的暗黑奇幻开放世界。',
			accent: '#0d9488',
			url: 'https://store.steampowered.com/'
		},
		media: {
			title: 'Limgrave Nightfall',
			artist: 'Tsukasa Saitoh',
			thumbnail: albumCover,
			position: 62,
			duration: 215,
			state: 'playing'
		},
		timestamp: nowSec - 10,
		adminPanelOnline: true
	};

	const offlineStatus: OwnerStatus = {
		ok: 0,
		timestamp: nowSec - 5400,
		adminPanelOnline: false
	};
</script>

<Story name="InteractiveHover">
	{#snippet template()}
		<div class="flex min-h-screen bg-ink-50 dark:bg-ink-900">
			<aside
				class="flex w-24 flex-col items-center border-r border-ink-200 bg-paper py-6 dark:border-ink-800 dark:bg-ink-900"
			>
				<OwnerStatusAvatar status={onlineStatus} avatarUrl={mockAvatar} />
			</aside>
			<main class="flex-1 p-10">
				<h2 class="font-serif text-lg font-medium text-ink-900 dark:text-ink-100">
					侧栏悬停与聚焦交互测试
				</h2>
				<p class="mt-2 max-w-md text-xs leading-relaxed text-ink-500 dark:text-ink-400">
					悬停左侧头像（或 Tab 聚焦）并移入弹层，验证 hover 桥接、120ms 关闭缓冲与平滑展开动效。
				</p>
			</main>
		</div>
	{/snippet}
</Story>

<Story name="ExpandedOnline">
	{#snippet template()}
		<div class="grid min-h-screen grid-cols-1 xl:grid-cols-2">
			<div class="flex bg-ink-50">
				<aside class="flex w-24 flex-col items-center border-r border-ink-200 bg-paper py-6">
					<OwnerStatusAvatar status={onlineStatus} avatarUrl={mockAvatar} initialOpen={true} />
				</aside>
				<div class="flex-1 p-6"></div>
			</div>

			<div class="dark flex bg-ink-950">
				<aside class="flex w-24 flex-col items-center border-r border-ink-800 bg-ink-900 py-6">
					<OwnerStatusAvatar status={onlineStatus} avatarUrl={mockAvatar} initialOpen={true} />
				</aside>
				<div class="flex-1 p-6"></div>
			</div>
		</div>
	{/snippet}
</Story>

<Story name="ExpandedOffline">
	{#snippet template()}
		<div class="flex min-h-screen bg-ink-50 dark:bg-ink-900">
			<aside
				class="flex w-24 flex-col items-center border-r border-ink-200 bg-paper py-6 dark:border-ink-800 dark:bg-ink-900"
			>
				<OwnerStatusAvatar status={offlineStatus} avatarUrl={mockAvatar} initialOpen={true} />
			</aside>
			<div class="flex-1 p-6"></div>
		</div>
	{/snippet}
</Story>
