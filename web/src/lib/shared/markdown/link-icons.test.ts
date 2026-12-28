import { describe, expect, it } from 'vitest';
import { getSiteIconUrl, resolveLinkSite } from './link-icons';

describe('link-icons', () => {
	it('resolves known external sites and internal links', () => {
		expect(resolveLinkSite('https://github.com/grtsinry43/grtblog-v2')).toBe('github');
		expect(resolveLinkSite('https://www.bilibili.com/video/BV1xx411c7mD')).toBe('bilibili');
		expect(resolveLinkSite('https://leetcode.cn/problems/two-sum/')).toBe('leetcode');
		expect(resolveLinkSite('/posts/hello')).toBe('internal');
		expect(
			resolveLinkSite('https://blog.grtsinry43.com/posts/hello', 'https://blog.grtsinry43.com')
		).toBe('internal');
		expect(resolveLinkSite('https://example.com')).toBeNull();
	});

	it('generates valid SVG data URLs without undefined body for known sites', () => {
		for (const site of ['github', 'bilibili', 'leetcode'] as const) {
			const dataUrl = getSiteIconUrl(site);
			expect(dataUrl.startsWith('data:image/svg+xml;utf8,')).toBe(true);
			const decoded = decodeURIComponent(dataUrl.slice('data:image/svg+xml;utf8,'.length));
			expect(decoded).toContain('<svg ');
			expect(decoded).toContain('<path ');
			expect(decoded).not.toContain('undefined');
		}
	});

	it('returns provided favicon for internal links', () => {
		expect(getSiteIconUrl('internal', '/uploads/favicon.webp')).toBe('/uploads/favicon.webp');
		expect(getSiteIconUrl('internal')).toBe('');
		expect(getSiteIconUrl(null)).toBe('');
	});
});
