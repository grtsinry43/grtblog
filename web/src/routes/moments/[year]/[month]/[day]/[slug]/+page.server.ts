import { error } from '@sveltejs/kit';
import { getMomentDetail, getMomentRelatedPosts } from '#lib/features/moment/api.ts';
import type { MomentRelatedPost } from '#lib/features/moment/types.ts';
import { trackISRDeps } from '#lib/server/isr-deps.ts';
import { collectExtensionISRDeps } from '#lib/shared/extensions/isr.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { fetch, params } = event;
	const detail = await getMomentDetail(fetch, params.slug);
	if (!detail) {
		error(404, 'Moment not found');
	}

	const matched = detail.createdAt.match(/^(\d{4})-(\d{2})-(\d{2})/);
	if (!matched) {
		error(404, 'Moment not found');
	}
	const [, year, month, day] = matched;
	if (
		params.year !== year ||
		params.month !== month ||
		params.day !== day ||
		params.slug !== detail.shortUrl
	) {
		error(404, 'Moment not found');
	}
	trackISRDeps(
		event,
		`moment:detail:${detail.id}`,
		...collectExtensionISRDeps(detail.content, detail.extensions)
	);

	const relatedPosts: MomentRelatedPost[] = await getMomentRelatedPosts(fetch, detail.id).catch(
		() => []
	);

	return {
		moment: {
			...detail,
			relatedPosts
		}
	};
};
