import { describe, expect, it } from 'vitest';
import { groupPhotosByMonth, getPhotoDate, getPhotoMonthKey } from './group-photos';
import type { PhotoItem } from '#lib/features/album/types.ts';

const photo = (id: number, createdAt: string, dateTimeOriginal?: string): PhotoItem => ({
	id,
	url: `https://cdn.test/${id}.jpg`,
	sortOrder: id,
	createdAt,
	exif: dateTimeOriginal ? { dateTimeOriginal } : null
});

describe('groupPhotosByMonth', () => {
	it('keeps photo order and groups by first appearance', () => {
		const groups = groupPhotosByMonth([
			photo(1, '2024-03-02T10:00:00Z'),
			photo(2, '2024-03-18T10:00:00Z'),
			photo(3, '2024-01-05T10:00:00Z')
		]);

		expect(groups.map((group) => group.key)).toEqual(['2024-03', '2024-01']);
		expect(groups[0].items.map((item) => item.photo.id)).toEqual([1, 2]);
		expect(groups[1].items.map((item) => item.photo.id)).toEqual([3]);
	});

	it('keeps the original index so callers can mark the first screenful', () => {
		const groups = groupPhotosByMonth([
			photo(1, '2024-03-02T10:00:00Z'),
			photo(2, '2024-01-05T10:00:00Z')
		]);

		expect(groups[0].items[0].index).toBe(0);
		expect(groups[1].items[0].index).toBe(1);
	});

	it('merges non-adjacent photos of the same month into one group', () => {
		const groups = groupPhotosByMonth([
			photo(1, '2024-03-02T10:00:00Z'),
			photo(2, '2024-01-05T10:00:00Z'),
			photo(3, '2024-03-20T10:00:00Z')
		]);

		expect(groups).toHaveLength(2);
		expect(groups[0].items.map((item) => item.photo.id)).toEqual([1, 3]);
	});

	it('prefers the EXIF capture time over the upload time', () => {
		const item = photo(1, '2024-03-02T10:00:00Z', '2023-12-24T08:30:00Z');

		expect(getPhotoMonthKey(item)).toBe('2023-12');
		expect(getPhotoDate(item)?.getFullYear()).toBe(2023);
	});

	it('falls back to a single unknown group for unparsable dates', () => {
		const groups = groupPhotosByMonth([photo(1, 'not-a-date'), photo(2, '')]);

		expect(groups).toHaveLength(1);
		expect(groups[0].key).toBe('unknown');
		expect(groups[0].label).toBe('未知时间');
		expect(getPhotoDate(photo(1, 'not-a-date'))).toBeNull();
	});

	it('returns an empty list for an empty album', () => {
		expect(groupPhotosByMonth([])).toEqual([]);
	});
});
