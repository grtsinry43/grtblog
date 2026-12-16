import type { PhotoItem } from '#lib/features/album/types.ts';

export const PHOTO_QUERY_KEY = 'photo';

/**
 * `query`: the album detail page keeps the lightbox state in `?photo=<id>`.
 * `path`:  the legacy `/albums/<slug>/photo/<id>` route stays addressable.
 */
export type PhotoUrlMode = 'query' | 'path';

/** Pages are served with `trailingSlash: 'always'` (see routes/+layout.js). */
export const getAlbumBasePath = (albumSlug: string): string => `/albums/${albumSlug}/`;

export const buildPhotoUrl = (
	albumSlug: string,
	photoId: number | null,
	mode: PhotoUrlMode
): string => {
	const base = getAlbumBasePath(albumSlug);
	if (photoId == null) return base;
	return mode === 'path' ? `${base}photo/${photoId}/` : `${base}?${PHOTO_QUERY_KEY}=${photoId}`;
};

const parsePhotoId = (raw: string | null | undefined): number | null => {
	if (!raw) return null;
	const id = Number(raw);
	return Number.isInteger(id) && id > 0 ? id : null;
};

/**
 * Structural view of a URL, so both `URL` and SvelteKit's readonly `page.url`
 * are accepted without casting.
 */
export type PhotoUrlLike = {
	pathname: string;
	searchParams: { get(name: string): string | null };
};

/** Read the lightbox photo id out of the current URL, or null when closed. */
export const readPhotoIdFromUrl = (url: PhotoUrlLike, mode: PhotoUrlMode): number | null => {
	if (mode === 'path') {
		const match = /\/photo\/([^/?#]+)/.exec(url.pathname);
		return parsePhotoId(match?.[1]);
	}
	return parsePhotoId(url.searchParams.get(PHOTO_QUERY_KEY));
};

export const findPhotoIndex = (photos: PhotoItem[], photoId: number | null): number => {
	if (photoId == null) return -1;
	return photos.findIndex((photo) => photo.id === photoId);
};

/** Thumbnail first: it is what the grid and the lightbox first paint. */
export const getPhotoThumbSrc = (photo: PhotoItem): string => photo.thumbnailUrl || photo.url;

export const getPhotoOriginalSrc = (photo: PhotoItem): string => photo.url;

export const hasDedicatedThumbnail = (photo: PhotoItem): boolean =>
	Boolean(photo.thumbnailUrl && photo.thumbnailUrl !== photo.url);

/** EXIF ratio when known, otherwise a neutral 3:2 frame. */
export const getPhotoAspect = (photo: PhotoItem): number => {
	const width = photo.exif?.imageWidth;
	const height = photo.exif?.imageHeight;
	return width && height ? width / height : 3 / 2;
};
