import type { PhotoItem } from '#lib/features/album/types.ts';

export type PhotoGroupItem = { photo: PhotoItem; index: number };

export type PhotoGroup = {
	/** Stable identity for keyed rendering. */
	key: string;
	/** Human readable month, e.g. "2024年3月". */
	label: string;
	items: PhotoGroupItem[];
};

export const UNKNOWN_MONTH_KEY = 'unknown';
export const UNKNOWN_MONTH_LABEL = '未知时间';

/** EXIF capture time wins; fall back to the upload time. */
export const getPhotoDate = (photo: PhotoItem): Date | null => {
	const raw = photo.exif?.dateTimeOriginal || photo.createdAt;
	if (!raw) return null;
	const date = new Date(raw);
	return Number.isNaN(date.getTime()) ? null : date;
};

export const getPhotoMonthKey = (photo: PhotoItem): string => {
	const date = getPhotoDate(photo);
	if (!date) return UNKNOWN_MONTH_KEY;
	return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`;
};

export const getPhotoMonthLabel = (photo: PhotoItem): string => {
	const date = getPhotoDate(photo);
	if (!date) return UNKNOWN_MONTH_LABEL;
	return `${date.getFullYear()}年${date.getMonth() + 1}月`;
};

/**
 * Group photos by month, keeping the original order of both photos and groups.
 * Groups are ordered by first appearance; photos with the same month always
 * land in the same group even when they are not adjacent.
 */
export const groupPhotosByMonth = (photos: PhotoItem[]): PhotoGroup[] => {
	const groups = new Map<string, PhotoGroup>();

	photos.forEach((photo, index) => {
		const key = getPhotoMonthKey(photo);
		let group = groups.get(key);
		if (!group) {
			group = { key, label: getPhotoMonthLabel(photo), items: [] };
			groups.set(key, group);
		}
		group.items.push({ photo, index });
	});

	return Array.from(groups.values());
};
