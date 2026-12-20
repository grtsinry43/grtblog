import { describe, expect, it } from 'vitest';
import {
	buildImageExtInfoState,
	normalizeImageExtInfoKey,
	resolveImageExtInfo
} from './image-ext-info';

describe('image-ext-info', () => {
	it('matches relative /uploads path against absolute origin URL and query strings', () => {
		const state = buildImageExtInfoState({
			images: [
				{
					id: '/uploads/2025/05/26/demo.webp',
					width: 1920,
					height: 1080,
					color: '#2c3e50',
					thumbnail: '/uploads/thumbnails/2025/05/26/demo.webp'
				}
			]
		});

		expect(resolveImageExtInfo(state, '/uploads/2025/05/26/demo.webp')?.thumbnail).toBe(
			'/uploads/thumbnails/2025/05/26/demo.webp'
		);
		expect(
			resolveImageExtInfo(state, 'https://blog.grtsinry43.com/uploads/2025/05/26/demo.webp?v=2')
				?.color
		).toBe('#2c3e50');
	});

	it('matches percent-encoded paths and preserves external URLs distinctly', () => {
		const state = buildImageExtInfoState({
			images: [
				{
					id: '/uploads/2025/05/26/中文 图.webp',
					width: 800,
					height: 600,
					color: '#aabbcc'
				},
				{
					id: 'https://cdn.example.com/a/pic.jpg',
					width: 1024,
					height: 768,
					color: '#112233'
				}
			]
		});

		expect(resolveImageExtInfo(state, '/uploads/2025/05/26/%E4%B8%AD%E6%96%87%20%E5%9B%BE.webp')?.width).toBe(
			800
		);
		expect(resolveImageExtInfo(state, 'https://cdn.example.com/a/pic.jpg?w=800')?.color).toBe(
			'#112233'
		);
		expect(resolveImageExtInfo(state, 'https://other.example.com/a/pic.jpg')).toBeNull();
	});

	it('normalizes empty input safely', () => {
		expect(normalizeImageExtInfoKey('')).toBe('');
		expect(buildImageExtInfoState(null)).toBeNull();
		expect(resolveImageExtInfo(null, '/uploads/a.webp')).toBeNull();
	});
});
