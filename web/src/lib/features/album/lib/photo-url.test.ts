import { describe, expect, it } from 'vitest';
import {
	buildPhotoUrl,
	findPhotoIndex,
	getPhotoAspect,
	getPhotoThumbSrc,
	hasDedicatedThumbnail,
	readPhotoIdFromUrl
} from './photo-url';
import type { PhotoItem } from '#lib/features/album/types.ts';

const photo = (id: number, extra: Partial<PhotoItem> = {}): PhotoItem => ({
	id,
	url: `https://cdn.test/${id}.jpg`,
	sortOrder: id,
	createdAt: '2024-03-02T10:00:00Z',
	...extra
});

describe('photo urls', () => {
	it('builds trailing-slash query and path urls, and the closed url', () => {
		expect(buildPhotoUrl('kyoto', 12, 'query')).toBe('/albums/kyoto/?photo=12');
		expect(buildPhotoUrl('kyoto', 12, 'path')).toBe('/albums/kyoto/photo/12/');
		expect(buildPhotoUrl('kyoto', null, 'query')).toBe('/albums/kyoto/');
	});

	it('reads the photo id from a query url', () => {
		expect(readPhotoIdFromUrl(new URL('https://x.dev/albums/kyoto/?photo=12'), 'query')).toBe(12);
		expect(readPhotoIdFromUrl(new URL('https://x.dev/albums/kyoto/'), 'query')).toBeNull();
	});

	it('reads the photo id from a legacy path url', () => {
		expect(readPhotoIdFromUrl(new URL('https://x.dev/albums/kyoto/photo/12/'), 'path')).toBe(12);
		expect(readPhotoIdFromUrl(new URL('https://x.dev/albums/kyoto/'), 'path')).toBeNull();
	});

	it('rejects ids that are not positive integers', () => {
		expect(readPhotoIdFromUrl(new URL('https://x.dev/albums/kyoto?photo=abc'), 'query')).toBeNull();
		expect(readPhotoIdFromUrl(new URL('https://x.dev/albums/kyoto?photo=0'), 'query')).toBeNull();
		expect(readPhotoIdFromUrl(new URL('https://x.dev/albums/kyoto?photo=1.5'), 'query')).toBeNull();
		expect(readPhotoIdFromUrl(new URL('https://x.dev/albums/kyoto/photo/abc'), 'path')).toBeNull();
	});

	it('finds the index of a photo, or -1', () => {
		const photos = [photo(1), photo(2), photo(3)];
		expect(findPhotoIndex(photos, 2)).toBe(1);
		expect(findPhotoIndex(photos, 9)).toBe(-1);
		expect(findPhotoIndex(photos, null)).toBe(-1);
	});

	it('prefers the thumbnail and detects a dedicated one', () => {
		const withThumb = photo(1, { thumbnailUrl: 'https://cdn.test/1-thumb.jpg' });
		const withoutThumb = photo(2);

		expect(getPhotoThumbSrc(withThumb)).toBe('https://cdn.test/1-thumb.jpg');
		expect(getPhotoThumbSrc(withoutThumb)).toBe('https://cdn.test/2.jpg');
		expect(hasDedicatedThumbnail(withThumb)).toBe(true);
		expect(hasDedicatedThumbnail(withoutThumb)).toBe(false);
		expect(hasDedicatedThumbnail(photo(3, { thumbnailUrl: 'https://cdn.test/3.jpg' }))).toBe(false);
	});

	it('uses the EXIF ratio and falls back to 3:2', () => {
		expect(getPhotoAspect(photo(1, { exif: { imageWidth: 4000, imageHeight: 2000 } }))).toBe(2);
		expect(getPhotoAspect(photo(2))).toBe(1.5);
		expect(getPhotoAspect(photo(3, { exif: { imageWidth: 4000 } }))).toBe(1.5);
	});
});
