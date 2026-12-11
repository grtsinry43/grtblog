import { error } from '@sveltejs/kit';
import { getAlbumDetail } from '#lib/features/album/api.ts';
import { trackISRDeps } from '#lib/server/isr-deps.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { fetch, params } = event;
	const album = await getAlbumDetail(fetch, params.slug);
	if (!album) {
		error(404, '相册不存在');
	}
	trackISRDeps(event, `album:detail:${album.id}`);

	const photoId = Number(params.photoId);
	const photoIndex = album.photos.findIndex((p) => p.id === photoId);
	if (photoIndex === -1) {
		error(404, '照片不存在');
	}

	return {
		album,
		photo: album.photos[photoIndex],
		photoIndex,
		totalPhotos: album.photos.length
	};
};
