import { error } from '@sveltejs/kit';
import { getPageDetail } from '#lib/features/page/api.ts';
import { trackISRDeps } from '#lib/server/isr-deps.ts';
import { collectExtensionISRDeps } from '#lib/shared/extensions/isr.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { fetch, params } = event;
	const page = await getPageDetail(fetch, params.slug);
	if (!page || !page.isEnabled) {
		error(404, 'Page not found');
	}
	trackISRDeps(
		event,
		`page:detail:${page.id}`,
		...collectExtensionISRDeps(page.content, page.extensions)
	);

	return { page };
};
