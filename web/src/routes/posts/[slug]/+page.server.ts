import { getPostDetail, getPostRelatedMoments } from '#lib/features/post/api.ts';
import type { PostRelatedMoment } from '#lib/features/post/types.ts';
import { trackISRDeps } from '#lib/server/isr-deps.ts';
import { collectExtensionISRDeps } from '#lib/shared/extensions/isr.ts';
import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { fetch, params } = event;
	const post = await getPostDetail(fetch, params.slug);
	if (!post) {
		error(404, 'Post not found');
	}
	trackISRDeps(
		event,
		`post:detail:${post.id}`,
		...collectExtensionISRDeps(post.content, post.extensions)
	);

	const relatedMoments: PostRelatedMoment[] = await getPostRelatedMoments(fetch, post.id).catch(
		() => []
	);

	return {
		post: {
			...post,
			relatedMoments
		}
	};
};
