<script lang="ts">
	import { resolvePath } from '$lib/shared/utils/resolve-path';
	import type { PostSummary } from '$lib/features/post/types';
	import { formatRelativeTime } from '$lib/shared/utils/date';
	import { buildPostPath } from '$lib/shared/utils/content-path';
	import HomeListItem from '$lib/ui/common/HomeListItem.svelte';

	let { post }: { post: PostSummary } = $props();
</script>

<HomeListItem
	href={resolvePath(buildPostPath(post.shortUrl))}
	title={post.title}
	time={formatRelativeTime(post.createdAt)}
	isTop={post.isTop}
	accent="jade"
	side="left"
/>
