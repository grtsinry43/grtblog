import { describe, expect, it } from 'vitest';
import { toMediaItem } from './media-item';
import type { PhotoItem } from '#lib/features/album/types.ts';

const photo: PhotoItem = {
	id: 7,
	url: 'https://cdn.test/7.jpg',
	thumbnailUrl: 'https://cdn.test/7-thumb.jpg',
	caption: '鸭川的傍晚',
	description: '散步时顺手拍的',
	sortOrder: 1,
	createdAt: '2024-03-02T10:00:00Z',
	exif: {
		make: 'Fujifilm',
		model: 'X-T5',
		fNumber: '1.4',
		imageWidth: 4000,
		imageHeight: 2667,
		dominantColor: '#2b3a42'
	}
};

describe('toMediaItem', () => {
	it('maps the sources, caption and placeholder', () => {
		const item = toMediaItem(photo);

		expect(item.id).toBe(7);
		expect(item.src).toBe('https://cdn.test/7.jpg');
		expect(item.thumbSrc).toBe('https://cdn.test/7-thumb.jpg');
		expect(item.alt).toBe('鸭川的傍晚');
		expect(item.caption).toBe('鸭川的傍晚');
		expect(item.description).toBe('散步时顺手拍的');
		expect(item.placeholderColor).toBe('#2b3a42');
		expect(item.aspect).toBeCloseTo(4000 / 2667, 5);
	});

	it('carries the EXIF rows through', () => {
		const item = toMediaItem(photo);
		expect(item.meta?.map((row) => row.key)).toEqual(['camera', 'sliders', 'maximize']);
	});

	it('degrades gracefully without EXIF, caption or thumbnail', () => {
		const bare: PhotoItem = {
			id: 8,
			url: 'https://cdn.test/8.jpg',
			sortOrder: 2,
			createdAt: '2024-03-02T10:00:00Z'
		};
		const item = toMediaItem(bare);

		expect(item.thumbSrc).toBe('https://cdn.test/8.jpg');
		expect(item.alt).toBe('');
		expect(item.caption).toBeNull();
		expect(item.description).toBeNull();
		expect(item.placeholderColor).toBeUndefined();
		expect(item.aspect).toBe(1.5);
		expect(item.meta).toEqual([]);
	});
});
