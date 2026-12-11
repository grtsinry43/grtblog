<script lang="ts">
	import { resolvePath } from '#lib/shared/utils/resolve-path.ts';
	import type { MomentSummary } from '#lib/features/moment/types.ts';
	import { formatRelativeTime } from '#lib/shared/utils/date.ts';
	import { buildMomentPath } from '#lib/shared/utils/content-path.ts';
	import HomeListItem from '#lib/ui/common/HomeListItem.svelte';

	let { moment }: { moment: MomentSummary } = $props();
</script>

<HomeListItem
	href={resolvePath(buildMomentPath(moment.shortUrl, moment.createdAt))}
	title={moment.title}
	time={formatRelativeTime(moment.createdAt)}
	isTop={moment.isTop}
	accent="cinnabar"
	side="right"
/>
