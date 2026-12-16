import { getExifRows } from '#lib/features/album/lib/exif.ts';
import {
	getPhotoAspect,
	getPhotoOriginalSrc,
	getPhotoThumbSrc
} from '#lib/features/album/lib/photo-url.ts';
import type { PhotoItem } from '#lib/features/album/types.ts';
import type { MediaItem } from '#lib/ui/media/types.ts';

/** Map an album photo onto the viewer's data-source agnostic shape. */
export const toMediaItem = (photo: PhotoItem): MediaItem => ({
	id: photo.id,
	src: getPhotoOriginalSrc(photo),
	thumbSrc: getPhotoThumbSrc(photo),
	alt: photo.caption || photo.description || '',
	caption: photo.caption ?? null,
	description: photo.description ?? null,
	placeholderColor: photo.exif?.dominantColor,
	aspect: getPhotoAspect(photo),
	meta: getExifRows(photo.exif)
});

export const toMediaItems = (photos: PhotoItem[]): MediaItem[] => photos.map(toMediaItem);
