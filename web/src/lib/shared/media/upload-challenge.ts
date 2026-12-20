import {
	DEFAULT_RATE_LIMIT_MESSAGE,
	turnstileChallengeStore,
	type TurnstileChallengeRequest
} from '#lib/shared/stores/turnstileChallengeStore.svelte.ts';

export const MAX_UPLOAD_CHALLENGE_RETRIES = 2;

const HEADER_UPLOAD_CHALLENGE = 'x-upload-challenge';
const HEADER_UPLOAD_CHALLENGE_PATH = 'x-upload-challenge-path';
const HEADER_TURNSTILE_SITE_KEY = 'x-turnstile-site-key';
const VERIFY_ENDPOINT = '/api/v2/uploads/challenge/verify';

export type UploadChallengeProbeResult = {
	siteKey: string;
	path: string;
};

type FetchLike = typeof fetch;

export type UploadChallengeCoordinatorDeps = {
	fetchFn: FetchLike;
	requestChallenge: (req: TurnstileChallengeRequest) => Promise<string>;
	getOrigin: () => string;
};

type ActiveChallengeBatch = {
	pendingPaths: Set<string>;
	promise: Promise<boolean>;
};

export function extractSameOriginUploadPath(
	src: string | null | undefined,
	currentOrigin?: string
): string | null {
	const raw = (src ?? '').trim();
	if (!raw || raw.startsWith('data:') || raw.startsWith('blob:')) return null;

	const origin = currentOrigin ?? (typeof window !== 'undefined' ? window.location.origin : '');
	if (!origin) {
		if (!raw.startsWith('/uploads/')) return null;
		const clean = raw.split(/[?#]/, 1)[0];
		return clean.startsWith('/uploads/') ? clean : null;
	}

	try {
		const parsed = new URL(raw, origin);
		if (parsed.origin !== origin) return null;
		if (!parsed.pathname.startsWith('/uploads/')) return null;
		return parsed.pathname;
	} catch {
		return null;
	}
}

export function buildUploadRetryUrl(src: string, attempt: number): string {
	const trimmed = src.trim();
	if (!trimmed || attempt <= 0) return trimmed;
	const isRelative = trimmed.startsWith('/');
	const baseOrigin =
		typeof window !== 'undefined' && window.location?.origin
			? window.location.origin
			: 'http://localhost';
	try {
		const parsed = new URL(trimmed, baseOrigin);
		parsed.searchParams.set('_uc', String(attempt));
		if (isRelative) {
			return `${parsed.pathname}${parsed.search}${parsed.hash}`;
		}
		return parsed.toString();
	} catch {
		const sep = trimmed.includes('?') ? '&' : '?';
		return `${trimmed}${sep}_uc=${attempt}`;
	}
}

export class UploadChallengeCoordinator {
	private deps: UploadChallengeCoordinatorDeps;
	private activeBatch: ActiveChallengeBatch | null = null;

	constructor(deps: UploadChallengeCoordinatorDeps) {
		this.deps = deps;
	}

	async probe(src: string): Promise<UploadChallengeProbeResult | null> {
		const uploadPath = extractSameOriginUploadPath(src, this.deps.getOrigin());
		if (!uploadPath) return null;

		try {
			const res = await this.deps.fetchFn(uploadPath, {
				method: 'HEAD',
				cache: 'no-store',
				credentials: 'same-origin'
			});
			if (res.status !== 429) return null;
			const kind = res.headers.get(HEADER_UPLOAD_CHALLENGE)?.trim().toLowerCase();
			const siteKey = res.headers.get(HEADER_TURNSTILE_SITE_KEY)?.trim() ?? '';
			if (kind !== 'turnstile' || !siteKey) return null;
			const challengedPath = res.headers.get(HEADER_UPLOAD_CHALLENGE_PATH)?.trim() || uploadPath;
			return { siteKey, path: challengedPath };
		} catch {
			return null;
		}
	}

	async handleImageError(src: string): Promise<boolean> {
		const probeResult = await this.probe(src);
		if (!probeResult) return false;

		if (this.activeBatch) {
			this.activeBatch.pendingPaths.add(probeResult.path);
			return this.activeBatch.promise;
		}

		const pendingPaths = new Set<string>([probeResult.path]);
		const batchPromise = (async (): Promise<boolean> => {
			let token: string;
			try {
				token = await this.deps.requestChallenge({
					siteKey: probeResult.siteKey,
					scope: 'uploads',
					message: DEFAULT_RATE_LIMIT_MESSAGE
				});
			} catch {
				this.activeBatch = null;
				return false;
			}

			// Snapshot paths and clear activeBatch before verify so late arrivals don't join a sent batch.
			const pathsToReset = Array.from(pendingPaths);
			this.activeBatch = null;

			try {
				const verifyRes = await this.deps.fetchFn(VERIFY_ENDPOINT, {
					method: 'POST',
					credentials: 'same-origin',
					headers: {
						'Content-Type': 'application/json'
					},
					body: JSON.stringify({
						token,
						paths: pathsToReset
					})
				});
				if (!verifyRes.ok) return false;
				const body = (await verifyRes.json().catch(() => null)) as { code?: number } | null;
				return Boolean(body && body.code === 0);
			} catch {
				return false;
			}
		})();

		this.activeBatch = {
			pendingPaths,
			promise: batchPromise
		};

		return batchPromise;
	}
}

const defaultCoordinator = new UploadChallengeCoordinator({
	fetchFn: (...args) => fetch(...args),
	requestChallenge: (req) => turnstileChallengeStore.requestChallenge(req),
	getOrigin: () => (typeof window !== 'undefined' ? window.location.origin : '')
});

export function handleUploadImageError(src: string): Promise<boolean> {
	if (typeof window === 'undefined') return Promise.resolve(false);
	return defaultCoordinator.handleImageError(src);
}

/**
 * Capture-phase global fallback for any same-origin `/uploads/` `<img>` not
 * already managed by `MarkdownImage.svelte` (covers, albums, avatars, etc.).
 */
export function bindGlobalUploadImageGuard(): () => void {
	if (typeof document === 'undefined' || typeof window === 'undefined') {
		return () => {};
	}

	const onError = (event: Event) => {
		const target = event.target;
		if (!(target instanceof HTMLImageElement)) return;
		if (target.dataset.uploadGuard === 'managed') return;
		if (target.dataset.uploadChallengeBusy === 'true') return;

		const rawSrc = target.getAttribute('src') || target.currentSrc || '';
		if (!extractSameOriginUploadPath(rawSrc, window.location.origin)) return;

		const retries = Number.parseInt(target.dataset.uploadChallengeRetries ?? '0', 10) || 0;
		if (retries >= MAX_UPLOAD_CHALLENGE_RETRIES) return;

		target.dataset.uploadChallengeBusy = 'true';
		void handleUploadImageError(rawSrc)
			.then((recovered) => {
				if (!recovered || !target.isConnected) return;
				const nextAttempt = retries + 1;
				target.dataset.uploadChallengeRetries = String(nextAttempt);
				target.src = buildUploadRetryUrl(rawSrc, nextAttempt);
			})
			.finally(() => {
				delete target.dataset.uploadChallengeBusy;
			});
	};

	document.addEventListener('error', onError, true);
	return () => {
		document.removeEventListener('error', onError, true);
	};
}
