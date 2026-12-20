import { describe, expect, it, vi } from 'vitest';
import {
	UploadChallengeCoordinator,
	buildUploadRetryUrl,
	extractSameOriginUploadPath
} from './upload-challenge';

describe('upload-challenge helpers', () => {
	it('extracts same-origin /uploads paths and rejects external or non-upload URLs', () => {
		expect(extractSameOriginUploadPath('/uploads/2025/05/a.webp?_uc=1', 'https://blog.test')).toBe(
			'/uploads/2025/05/a.webp'
		);
		expect(
			extractSameOriginUploadPath('https://blog.test/uploads/2025/05/b.png#top', 'https://blog.test')
		).toBe('/uploads/2025/05/b.png');
		expect(
			extractSameOriginUploadPath('https://cdn.other.com/uploads/2025/05/b.png', 'https://blog.test')
		).toBeNull();
		expect(extractSameOriginUploadPath('/assets/logo.png', 'https://blog.test')).toBeNull();
		expect(extractSameOriginUploadPath('data:image/png;base64,abc', 'https://blog.test')).toBeNull();
	});

	it('appends or updates retry query param without losing existing query/hash', () => {
		expect(buildUploadRetryUrl('/uploads/2025/a.webp', 1)).toBe('/uploads/2025/a.webp?_uc=1');
		expect(buildUploadRetryUrl('/uploads/2025/a.webp?_uc=1', 2)).toBe('/uploads/2025/a.webp?_uc=2');
		expect(buildUploadRetryUrl('/uploads/2025/a.webp?v=3#sec', 1)).toBe(
			'/uploads/2025/a.webp?v=3&_uc=1#sec'
		);
	});
});

describe('UploadChallengeCoordinator', () => {
	it('does not trigger Turnstile popup on plain 404 errors', async () => {
		const requestChallenge = vi.fn();
		const fetchFn = vi.fn().mockResolvedValue(new Response(null, { status: 404 }));
		const coordinator = new UploadChallengeCoordinator({
			fetchFn: fetchFn as unknown as typeof fetch,
			requestChallenge,
			getOrigin: () => 'https://blog.test'
		});

		const recovered = await coordinator.handleImageError('/uploads/2025/missing.webp');
		expect(recovered).toBe(false);
		expect(requestChallenge).not.toHaveBeenCalled();
	});

	it('deduplicates concurrent image 429s into one Turnstile popup and batch-resets all paths', async () => {
		let resolveChallenge!: (token: string) => void;
		const requestChallenge = vi.fn(
			() =>
				new Promise<string>((resolve) => {
					resolveChallenge = resolve;
				})
		);

		const verifyBodies: Array<{ token: string; paths: string[] }> = [];
		const fetchFn = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
			const url = String(input);
			if (init?.method === 'HEAD') {
				return new Response(null, {
					status: 429,
					headers: {
						'X-Upload-Challenge': 'turnstile',
						'X-Turnstile-Site-Key': 'site-key-123',
						'X-Upload-Challenge-Path': url
					}
				});
			}
			if (url === '/api/v2/uploads/challenge/verify' && init?.method === 'POST') {
				verifyBodies.push(JSON.parse(String(init.body)));
				return new Response(JSON.stringify({ code: 0, data: { verified: true } }), {
					status: 200,
					headers: { 'Content-Type': 'application/json' }
				});
			}
			return new Response(null, { status: 500 });
		});

		const coordinator = new UploadChallengeCoordinator({
			fetchFn: fetchFn as unknown as typeof fetch,
			requestChallenge,
			getOrigin: () => 'https://blog.test'
		});

		const p1 = coordinator.handleImageError('/uploads/2025/a.webp');
		const p2 = coordinator.handleImageError('/uploads/2025/b.webp');
		const p3 = coordinator.handleImageError('/uploads/2025/c.webp');

		// Flush microtasks so all three HEAD probes complete and join the single active batch
		await new Promise((r) => setTimeout(r, 0));

		expect(requestChallenge).toHaveBeenCalledTimes(1);
		expect(requestChallenge).toHaveBeenCalledWith(
			expect.objectContaining({ siteKey: 'site-key-123', scope: 'uploads' })
		);

		resolveChallenge('cf-token-ok');
		const results = await Promise.all([p1, p2, p3]);
		expect(results).toEqual([true, true, true]);
		expect(verifyBodies).toHaveLength(1);
		expect(verifyBodies[0].token).toBe('cf-token-ok');
		expect(verifyBodies[0].paths.sort()).toEqual([
			'/uploads/2025/a.webp',
			'/uploads/2025/b.webp',
			'/uploads/2025/c.webp'
		]);
	});

	it('returns false gracefully when user cancels the Turnstile popup', async () => {
		const requestChallenge = vi.fn().mockRejectedValue(new Error('cancelled'));
		const fetchFn = vi.fn().mockResolvedValue(
			new Response(null, {
				status: 429,
				headers: {
					'X-Upload-Challenge': 'turnstile',
					'X-Turnstile-Site-Key': 'site-key-123'
				}
			})
		);

		const coordinator = new UploadChallengeCoordinator({
			fetchFn: fetchFn as unknown as typeof fetch,
			requestChallenge,
			getOrigin: () => 'https://blog.test'
		});

		expect(await coordinator.handleImageError('/uploads/2025/a.webp')).toBe(false);
	});
});
