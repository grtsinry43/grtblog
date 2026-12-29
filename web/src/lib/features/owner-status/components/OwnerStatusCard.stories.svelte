<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import OwnerStatusCard from './OwnerStatusCard.svelte';

	const { Story } = defineMeta({
		title: 'Features/OwnerStatus/OwnerStatusCard',
		component: OwnerStatusCard,
		parameters: {
			layout: 'centered'
		}
	});
</script>

<script lang="ts">
	import { getOwnerStatus } from '#lib/features/owner-status/api.ts';
	import type { OwnerStatus } from '#lib/features/owner-status/types.ts';

	const nowSec = Math.floor(Date.now() / 1000);

	const albumCover = `data:image/svg+xml,${encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200">
			<defs>
				<linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
					<stop offset="0%" stop-color="#0f766e"/>
					<stop offset="55%" stop-color="#1e293b"/>
					<stop offset="100%" stop-color="#b45309"/>
				</linearGradient>
			</defs>
			<rect width="200" height="200" fill="url(#g)"/>
			<circle cx="100" cy="100" r="64" fill="none" stroke="#f5f5f4" stroke-opacity="0.22" stroke-width="2"/>
			<circle cx="100" cy="100" r="36" fill="#fef3c7" fill-opacity="0.22"/>
			<path d="M24 148 Q74 114 122 138 T200 120 L200 200 L0 200 Z" fill="#0c0a09" fill-opacity="0.45"/>
		</svg>`
	)}`;

	const gameCover = `data:image/svg+xml,${encodeURIComponent(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 320">
			<defs>
				<linearGradient id="sky" x1="0" y1="0" x2="1" y2="1">
					<stop offset="0%" stop-color="#181210"/>
					<stop offset="42%" stop-color="#7c2d12"/>
					<stop offset="78%" stop-color="#c2410c"/>
					<stop offset="100%" stop-color="#451a03"/>
				</linearGradient>
				<radialGradient id="moon" cx="28%" cy="32%" r="36%">
					<stop offset="0%" stop-color="#fef3c7" stop-opacity="0.95"/>
					<stop offset="40%" stop-color="#fdba74" stop-opacity="0.45"/>
					<stop offset="100%" stop-color="#fdba74" stop-opacity="0"/>
				</radialGradient>
			</defs>
			<rect width="640" height="320" fill="url(#sky)"/>
			<rect width="640" height="320" fill="url(#moon)"/>
			<circle cx="152" cy="96" r="34" fill="#fef3c7" fill-opacity="0.92"/>
			<path d="M0 228 L88 156 L168 206 L248 134 L344 196 L462 126 L640 184 L640 320 L0 320 Z" fill="#1c1917" fill-opacity="0.72"/>
			<path d="M96 320 L118 192 L134 192 L152 320 Z" fill="#0c0a09" fill-opacity="0.88"/>
			<path d="M0 264 Q180 226 360 256 T640 242 L640 320 L0 320 Z" fill="#0c0a09" fill-opacity="0.9"/>
		</svg>`
	)}`;

	const codingStatus: OwnerStatus = {
		ok: 1,
		process: 'Neovim · grtblog-v2',
		extend: '把站点状态卡片从垂直堆叠改成左右分栏宽笺',
		category: 'code',
		timestamp: nowSec - 28,
		adminPanelOnline: true
	};

	const onlineWithMusicStatus: OwnerStatus = {
		ok: 1,
		process: 'Chrome',
		extend: 'Lighthouse跑分专用浏览器，只要关掉插件，我的网站就天下第一',
		category: 'browser',
		media: {
			title: '為你寫詩',
			artist: 'Kenji Wu',
			thumbnail: albumCover,
			position: 79,
			duration: 285,
			state: 'playing'
		},
		timestamp: nowSec - 18,
		adminPanelOnline: true
	};

	const gameAndMusicStatus: OwnerStatus = {
		ok: 1,
		process: 'Hollow Knight: Silksong',
		extend: '深巢迷路第 40 分钟，但配乐实在好听',
		category: 'game',
		game: {
			name: 'Hollow Knight: Silksong',
			cover: gameCover,
			slogan: '于丝线与钟声之间攀登失落王国',
			desc: '扮演大黄蜂探索由丝绸与歌声统治的陌生国度。',
			accent: '#d97706',
			url: 'https://store.steampowered.com/'
		},
		media: {
			title: 'City of Tears (Piano Collections)',
			artist: 'Christopher Larkin',
			thumbnail: albumCover,
			position: 94,
			duration: 248,
			state: 'playing'
		},
		timestamp: nowSec - 6,
		adminPanelOnline: true
	};

	const pausedMediaStatus: OwnerStatus = {
		ok: 1,
		process: 'Firefox Developer Edition',
		extend: '核对合成层动画与纸面对比度',
		category: 'browser',
		media: {
			title: '夜の踊り子',
			artist: 'サカナクション',
			thumbnail: albumCover,
			position: 142,
			duration: 304,
			state: 'paused'
		},
		timestamp: nowSec - 210,
		adminPanelOnline: false
	};

	const noCoverMediaStatus: OwnerStatus = {
		ok: 1,
		process: 'Spotify',
		category: 'music',
		media: {
			title: 'Midnight Paper Rain',
			artist: 'Ambient Tape Archive',
			position: 48,
			duration: 196,
			state: 'playing'
		},
		timestamp: nowSec - 12,
		adminPanelOnline: true
	};

	const gameNoCoverStatus: OwnerStatus = {
		ok: 1,
		process: 'Celeste',
		category: 'game',
		game: {
			name: 'Celeste',
			slogan: '你只需要呼吸',
			desc: '无封面时自动退化为左右正体排版与窄索引栏。',
			accent: '#0d9488'
		},
		timestamp: nowSec - 90,
		adminPanelOnline: false
	};

	const offlineStatus: OwnerStatus = {
		ok: 0,
		timestamp: nowSec - 3600 * 3,
		adminPanelOnline: false
	};

	let interactivePlaying = $state(true);
	const interactiveMusicStatus = $derived<OwnerStatus>({
		...onlineWithMusicStatus,
		media: {
			...onlineWithMusicStatus.media,
			state: interactivePlaying ? 'playing' : 'paused'
		}
	});

	let liveStatus = $state<OwnerStatus | null>(null);
	let liveLoading = $state(false);
	let liveError = $state('');

	async function fetchLiveStatus() {
		liveLoading = true;
		liveError = '';
		try {
			liveStatus = await getOwnerStatus();
		} catch (err) {
			liveError = err instanceof Error ? err.message : '拉取失败';
		} finally {
			liveLoading = false;
		}
	}
</script>

<Story name="OnlineWithMusic">
	{#snippet template()}
		<div class="w-[392px] space-y-3">
			<div class="flex justify-end">
				<button
					type="button"
					onclick={() => (interactivePlaying = !interactivePlaying)}
					class="rounded-default border border-ink-200 bg-paper px-2.5 py-1 font-mono text-[11px] text-ink-600 transition-colors hover:border-jade-400 hover:text-ink-900 dark:border-ink-700 dark:bg-ink-900 dark:text-ink-300"
				>
					{interactivePlaying ? '切换为暂停（收回黑胶）' : '切换为播放（滑出黑胶）'}
				</button>
			</div>
			<OwnerStatusCard variant="popover" status={interactiveMusicStatus} />
		</div>
	{/snippet}
</Story>

<Story name="OnlineCoding">
	{#snippet template()}
		<div class="w-[392px]">
			<OwnerStatusCard variant="popover" status={codingStatus} />
		</div>
	{/snippet}
</Story>

<Story name="PlayingGameAndMusic">
	{#snippet template()}
		<div class="w-[392px]">
			<OwnerStatusCard variant="popover" status={gameAndMusicStatus} />
		</div>
	{/snippet}
</Story>

<Story name="MediaPaused">
	{#snippet template()}
		<div class="w-[392px]">
			<OwnerStatusCard variant="popover" status={pausedMediaStatus} />
		</div>
	{/snippet}
</Story>

<Story name="MediaNoCover">
	{#snippet template()}
		<div class="w-[392px]">
			<OwnerStatusCard variant="popover" status={noCoverMediaStatus} />
		</div>
	{/snippet}
</Story>

<Story name="GameFallbackNoCover">
	{#snippet template()}
		<div class="w-[392px]">
			<OwnerStatusCard variant="popover" status={gameNoCoverStatus} />
		</div>
	{/snippet}
</Story>

<Story name="Offline">
	{#snippet template()}
		<div class="w-[392px]">
			<OwnerStatusCard variant="popover" status={offlineStatus} />
		</div>
	{/snippet}
</Story>

<Story name="InlineMobile">
	{#snippet template()}
		<div class="w-[344px] space-y-3 rounded-default bg-ink-50 p-3 dark:bg-ink-950">
			<OwnerStatusCard variant="inline" status={onlineWithMusicStatus} />
			<OwnerStatusCard variant="inline" status={gameAndMusicStatus} />
			<OwnerStatusCard variant="inline" status={offlineStatus} />
		</div>
	{/snippet}
</Story>

<Story name="LightAndDarkShowcase" parameters={{ layout: 'fullscreen' }}>
	{#snippet template()}
		<div class="grid min-h-screen grid-cols-1 lg:grid-cols-2">
			<section
				class="flex flex-col items-center gap-5 p-8"
				style="background: radial-gradient(circle at 22% 18%, rgb(20 184 166 / 0.14), transparent 42%), radial-gradient(circle at 82% 65%, rgb(217 119 6 / 0.1), transparent 45%), var(--color-ink-50);"
			>
				<p class="font-mono text-[11px] tracking-[0.12em] text-ink-400">Light · 纸墨日间</p>
				<div class="w-[392px] space-y-5">
					<OwnerStatusCard variant="popover" status={onlineWithMusicStatus} />
					<OwnerStatusCard variant="popover" status={gameAndMusicStatus} />
					<OwnerStatusCard variant="popover" status={codingStatus} />
					<OwnerStatusCard variant="popover" status={offlineStatus} />
				</div>
			</section>

			<section
				class="dark flex flex-col items-center gap-5 p-8"
				style="background: radial-gradient(circle at 22% 18%, rgb(20 184 166 / 0.18), transparent 42%), radial-gradient(circle at 82% 65%, rgb(217 119 6 / 0.14), transparent 45%), var(--color-ink-950);"
			>
				<p class="font-mono text-[11px] tracking-[0.12em] text-ink-500">Dark · 夜墨暗色</p>
				<div class="w-[392px] space-y-5">
					<OwnerStatusCard variant="popover" status={onlineWithMusicStatus} />
					<OwnerStatusCard variant="popover" status={gameAndMusicStatus} />
					<OwnerStatusCard variant="popover" status={pausedMediaStatus} />
					<OwnerStatusCard variant="popover" status={offlineStatus} />
				</div>
			</section>
		</div>
	{/snippet}
</Story>

<Story name="LiveProductionProxy">
	{#snippet template()}
		<div class="w-[392px] space-y-3">
			<div
				class="flex items-center justify-between rounded-default border border-ink-200 bg-paper px-3 py-2 text-xs text-ink-600 dark:border-ink-800 dark:bg-ink-900 dark:text-ink-300"
			>
				<span class="font-mono text-[11px]">GET /api/v2/onlineStatus</span>
				<button
					type="button"
					onclick={fetchLiveStatus}
					disabled={liveLoading}
					class="rounded-default border border-ink-300 bg-ink-50 px-2.5 py-1 text-[11px] font-medium text-ink-700 transition-colors hover:border-jade-500 hover:text-jade-700 disabled:opacity-50 dark:border-ink-700 dark:bg-ink-800 dark:text-ink-200"
				>
					{liveLoading ? '拉取中…' : '拉取线上'}
				</button>
			</div>

			{#if liveError}
				<div
					class="rounded-default border border-amber-300/80 bg-amber-50/80 p-2.5 text-[11px] leading-relaxed text-amber-800 dark:border-amber-800/70 dark:bg-amber-950/50 dark:text-amber-200"
				>
					<p class="font-medium">未能直连代理接口：{liveError}</p>
					<p class="mt-1 font-mono text-[10px] opacity-85">
						STORYBOOK_API_TARGET=https://blog.grtsinry43.com pnpm storybook
					</p>
				</div>
			{/if}

			{#if liveStatus}
				<OwnerStatusCard variant="popover" status={liveStatus} />
				<details
					class="rounded-default border border-ink-200/80 bg-ink-50/70 p-2 dark:border-ink-800 dark:bg-ink-950/60"
				>
					<summary class="cursor-pointer font-mono text-[11px] text-ink-500">查看原始 JSON</summary>
					<pre
						class="mt-1.5 max-h-48 overflow-auto font-mono text-[10px] text-ink-600 dark:text-ink-300">{JSON.stringify(
							liveStatus,
							null,
							2
						)}</pre>
				</details>
			{:else}
				<div
					class="rounded-default border border-ink-200/80 bg-paper p-4 text-center text-xs text-ink-500 dark:border-ink-800 dark:bg-ink-900 dark:text-ink-400"
				>
					点击右上角「拉取线上」测试实时接口数据；启动时加
					<code class="font-mono text-[11px] text-jade-700 dark:text-jade-400">
						STORYBOOK_API_TARGET=https://blog.grtsinry43.com
					</code>
					即可经本地代理转发。
				</div>
			{/if}
		</div>
	{/snippet}
</Story>
