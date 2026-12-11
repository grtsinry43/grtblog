import { writable } from 'svelte/store';
import type {
	ExtensionResolvedRef,
	PublicSiteEffectsResponse,
	SiteEffectRule,
	SiteEffectSchedule
} from '$shared/extensions';

export const SITE_EFFECTS_MUTE_STORAGE_KEY = 'grtblog:site-effects-muted';

export interface ActiveSiteEffectMatch {
	rule: SiteEffectRule;
	ref: ExtensionResolvedRef;
}

export interface SiteEffectUIState {
	hasEligibleEffect: boolean;
	muted: boolean;
}

const MMDD_RE = /^(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$/;
const YYYYMMDD_RE = /^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$/;

function pad2(n: number): string {
	return n < 10 ? `0${n}` : String(n);
}

function formatLocalYYYYMMDD(date: Date): string {
	return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`;
}

function formatLocalMMDD(date: Date): string {
	return `${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`;
}

export function isSaveDataEnabled(): boolean {
	if (typeof navigator === 'undefined') return false;
	const conn = (navigator as Navigator & { connection?: { saveData?: boolean } }).connection;
	return Boolean(conn?.saveData);
}

/**
 * Checks whether `now` falls within `schedule` (inclusive on both ends).
 * Supports `always`, `YYYY-MM-DD` exact date ranges, and `MM-DD` annual ranges
 * including cross-year ranges such as `12-20` -> `01-15`.
 */
export function isWithinSchedule(
	schedule: SiteEffectSchedule | undefined,
	now: Date = new Date()
): boolean {
	if (!schedule || schedule.type === 'always') {
		return true;
	}
	if (schedule.type !== 'range') {
		return false;
	}
	const start = (schedule.start ?? '').trim();
	const end = (schedule.end ?? '').trim();
	if (!start || !end) {
		return false;
	}

	if (YYYYMMDD_RE.test(start) && YYYYMMDD_RE.test(end)) {
		const today = formatLocalYYYYMMDD(now);
		return today >= start && today <= end;
	}

	if (MMDD_RE.test(start) && MMDD_RE.test(end)) {
		const today = formatLocalMMDD(now);
		if (start <= end) {
			return today >= start && today <= end;
		}
		// Cross-year range (e.g. 12-20 .. 01-15)
		return today >= start || today <= end;
	}

	return false;
}

function normalizePathname(raw: string): string {
	const stripped = raw.split(/[?#]/, 1)[0]?.trim() ?? '/';
	if (!stripped) return '/';
	const withLeading = stripped.startsWith('/') ? stripped : `/${stripped}`;
	if (withLeading.length > 1 && withLeading.endsWith('/')) {
		return withLeading.slice(0, -1);
	}
	return withLeading;
}

/**
 * Matches a route pathname against rule route patterns (`*`, exact `/foo`, or prefix `/posts/*`).
 */
export function matchesRoute(routes: string[] | undefined, pathname: string): boolean {
	if (!routes || routes.length === 0) {
		return true;
	}
	const path = normalizePathname(pathname);
	for (const rawPattern of routes) {
		const pattern = rawPattern.trim();
		if (!pattern) continue;
		if (pattern === '*' || pattern === '/*') {
			return true;
		}
		if (pattern.endsWith('/*')) {
			const prefix = normalizePathname(pattern.slice(0, -2));
			if (prefix === '/') return true;
			if (path === prefix || path.startsWith(`${prefix}/`)) {
				return true;
			}
			continue;
		}
		if (path === normalizePathname(pattern)) {
			return true;
		}
	}
	return false;
}

/**
 * Resolves at most one active `site-effect` matching the current pathname and time.
 * First matching rule in priority order wins.
 */
export function resolveActiveSiteEffect(
	resp: PublicSiteEffectsResponse | null | undefined,
	pathname: string,
	now: Date = new Date()
): ActiveSiteEffectMatch | null {
	if (!resp || !resp.enabled || !Array.isArray(resp.rules) || !Array.isArray(resp.extensions)) {
		return null;
	}

	const extById = new Map<string, ExtensionResolvedRef>();
	for (const ref of resp.extensions) {
		if (ref && ref.kind === 'site-effect' && ref.id) {
			extById.set(ref.id, ref);
		}
	}
	if (extById.size === 0) {
		return null;
	}

	for (const rule of resp.rules) {
		if (!rule || !rule.enabled) continue;
		const ref = extById.get(rule.use);
		if (!ref) continue;
		if (!isWithinSchedule(rule.schedule, now)) continue;
		if (!matchesRoute(rule.routes, pathname)) continue;
		return { rule, ref };
	}

	return null;
}

function getLocalStorage(): Storage | null {
	if (typeof window === 'undefined') return null;
	try {
		const storage = window.localStorage;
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

export function readSiteEffectsMuted(): boolean {
	const storage = getLocalStorage();
	if (!storage) return false;
	return storage.getItem(SITE_EFFECTS_MUTE_STORAGE_KEY) === '1';
}

export function writeSiteEffectsMuted(muted: boolean): void {
	const storage = getLocalStorage();
	if (!storage) return;
	try {
		if (muted) {
			storage.setItem(SITE_EFFECTS_MUTE_STORAGE_KEY, '1');
		} else {
			storage.removeItem(SITE_EFFECTS_MUTE_STORAGE_KEY);
		}
	} catch {
		// ignore quota errors
	}
}

export const siteEffectState = writable<SiteEffectUIState>({
	hasEligibleEffect: false,
	muted: false
});

export function initSiteEffectMuteState(): void {
	const muted = readSiteEffectsMuted();
	siteEffectState.update((prev) => ({ ...prev, muted }));
}

export function setSiteEffectEligible(hasEligibleEffect: boolean): void {
	siteEffectState.update((prev) =>
		prev.hasEligibleEffect === hasEligibleEffect ? prev : { ...prev, hasEligibleEffect }
	);
}

export function setSiteEffectsMuted(muted: boolean): void {
	writeSiteEffectsMuted(muted);
	siteEffectState.update((prev) => ({ ...prev, muted }));
}

export function toggleSiteEffectsMuted(): void {
	siteEffectState.update((prev) => {
		const nextMuted = !prev.muted;
		writeSiteEffectsMuted(nextMuted);
		return { ...prev, muted: nextMuted };
	});
}
