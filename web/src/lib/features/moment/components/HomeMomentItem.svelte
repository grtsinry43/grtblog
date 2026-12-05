<script lang="ts">
	import { resolvePath } from '$lib/shared/utils/resolve-path';
	import type { MomentSummary } from '$lib/features/moment/types';
	import { formatRelativeTime } from '$lib/shared/utils/date';
	import { buildMomentPath } from '$lib/shared/utils/content-path';
	import HomeListItem from '$lib/ui/common/HomeListItem.svelte';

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
