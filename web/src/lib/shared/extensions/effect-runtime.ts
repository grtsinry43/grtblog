import type { ContentPresentation } from '$shared/extensions';

export const EFFECT_LOAD_TIMEOUT_MS = 5000;
export const EFFECT_CIRCUIT_BREAKER_THRESHOLD = 2;

const CIRCUIT_STORAGE_PREFIX = 'grtblog:ext-fail:';

export function hasPresentation(presentation: ContentPresentation | null | undefined): boolean {
	if (!presentation) return false;
	const hasEffects = Array.isArray(presentation.effects) && presentation.effects.length > 0;
	const hasCss = Boolean(presentation.inline?.css?.trim());
	const hasJs = Boolean(presentation.inline?.js?.trim());
	return hasEffects || hasCss || hasJs;
}

export function isEffectsDisabledByUrl(search?: string): boolean {
	const raw =
		search !== undefined ? search : typeof window !== 'undefined' ? window.location.search : '';
	if (!raw) return false;
	try {
		const params = new URLSearchParams(raw);
		const val = params.get('ext')?.trim().toLowerCase();
		return val === 'off' || val === '0' || val === 'false';
	} catch {
		return false;
	}
}

export function scheduleIdle(fn: () => void, timeoutMs = 200): () => void {
	if (typeof window === 'undefined') {
		return () => {};
	}
	const w = window as Window & {
		requestIdleCallback?: (cb: () => void, opts?: { timeout: number }) => number;
		cancelIdleCallback?: (id: number) => void;
	};
	if (typeof w.requestIdleCallback === 'function') {
		const id = w.requestIdleCallback(fn, { timeout: timeoutMs });
		return () => {
			if (typeof w.cancelIdleCallback === 'function') {
				w.cancelIdleCallback(id);
			}
		};
	}
	const timer = window.setTimeout(fn, Math.min(timeoutMs, 150));
	return () => window.clearTimeout(timer);
}

export function withTimeout<T>(
	promise: Promise<T>,
	timeoutMs = EFFECT_LOAD_TIMEOUT_MS,
	label = 'extension load'
): Promise<T> {
	let timer: ReturnType<typeof setTimeout> | undefined;
	const timeoutPromise = new Promise<never>((_, reject) => {
		timer = setTimeout(() => {
			reject(new Error(`${label} timed out after ${timeoutMs}ms`));
		}, timeoutMs);
	});
	return Promise.race([promise, timeoutPromise]).finally(() => {
		if (timer !== undefined) clearTimeout(timer);
	});
}

function getSessionStorage(): Storage | null {
	if (typeof window === 'undefined') return null;
	try {
		const storage = window.sessionStorage;
		if (
			storage &&
			typeof storage.getItem === 'function' &&
			typeof storage.setItem === 'function' &&
			typeof storage.removeItem === 'function'
		) {
			return storage;
		}
	} catch {
		// ignore restricted storage
	}
	return null;
}

export function getFailureCount(extId: string): number {
	const storage = getSessionStorage();
	if (!storage) return 0;
	const raw = storage.getItem(`${CIRCUIT_STORAGE_PREFIX}${extId}`);
	const parsed = Number.parseInt(raw ?? '0', 10);
	return Number.isFinite(parsed) && parsed > 0 ? parsed : 0;
}

export function isCircuitBroken(extId: string): boolean {
	return getFailureCount(extId) >= EFFECT_CIRCUIT_BREAKER_THRESHOLD;
}

export function recordEffectFailure(extId: string): number {
	const next = getFailureCount(extId) + 1;
	const storage = getSessionStorage();
	if (storage) {
		try {
			storage.setItem(`${CIRCUIT_STORAGE_PREFIX}${extId}`, String(next));
		} catch {
			// ignore quota errors
		}
	}
	return next;
}

export function recordEffectSuccess(extId: string): void {
	const storage = getSessionStorage();
	if (storage) {
		try {
			storage.removeItem(`${CIRCUIT_STORAGE_PREFIX}${extId}`);
		} catch {
			// ignore
		}
	}
}

/**
 * Wraps user-authored per-content CSS in native `@scope ([data-content-scope="..."])`
 * so styles are isolated to the active content container and never leak to site chrome.
 * Supports `:post` shorthand as an alias for `:scope`.
 */
export function buildScopedInlineCss(rawCss: string, scopeId: string): string {
	const trimmed = rawCss.trim();
	if (!trimmed) return '';
	const safeScope = scopeId.replace(/[^a-zA-Z0-9_-]/g, '');
	if (!safeScope) return '';
	const normalized = trimmed.replace(/:post\b/g, ':scope');
	return `@scope ([data-content-scope="${safeScope}"]) {\n${normalized}\n}`;
}
