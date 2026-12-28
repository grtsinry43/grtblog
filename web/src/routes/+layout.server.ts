import { fetchNavMenuTree } from '#lib/features/navigation/api.ts';
import type { NavMenuItem } from '#lib/features/navigation/types.ts';
import type { HealthSSRData } from '#lib/features/site-health/store.svelte.ts';
import { trackISRDeps } from '#lib/server/isr-deps.ts';
import { fetchWebsiteInfo } from '#lib/features/website-info/api.ts';
import type { WebsiteInfoMap } from '#lib/features/website-info/types.ts';
import type { LayoutServerLoad } from './$types';

const defaultInternalBaseURL = 'http://localhost:8080';

function resolveInternalBaseURL(): string {
	if (typeof process === 'undefined' || !process.env) return defaultInternalBaseURL;
	const raw = (process.env.INTERNAL_API_BASE_URL || '').trim();
	if (!raw) return defaultInternalBaseURL;
	// Strip /api/v2 suffix if present to get the root.
	return raw.replace(/\/api\/v2\/?$/, '').replace(/\/+$/, '') || defaultInternalBaseURL;
}

export const load: LayoutServerLoad = async (event) => {
	const { fetch } = event;
	trackISRDeps(event, 'layout:nav', 'layout:website-info');

	const baseURL = resolveInternalBaseURL();
	const [navMenus, websiteInfo, healthData] = await Promise.all([
		fetchNavMenuTree(fetch).catch((error) => {
			console.error('Failed to load nav menus:', error);
			return [] as NavMenuItem[];
		}),
		fetchWebsiteInfo(fetch).catch((error) => {
			console.error('Failed to load website info:', error);
			return {} as WebsiteInfoMap;
		}),
		fetch(`${baseURL}/health/readiness`, {
			signal: AbortSignal.timeout(2000)
		})
			.then(async (resp): Promise<HealthSSRData> => {
				if (!resp.ok) {
					return { maintenance: false, healthMode: 'healthy', isDev: false };
				}
				const envelope = await resp.json();
				const data = envelope?.data;
				if (!data) {
					return { maintenance: false, healthMode: 'healthy', isDev: false };
				}
				return {
					maintenance: data.maintenance === true,
					healthMode: typeof data.healthMode === 'string' ? data.healthMode : 'healthy',
					isDev: data.isDev === true
				};
			})
			.catch((): HealthSSRData => ({ maintenance: false, healthMode: 'healthy', isDev: false }))
	]);

	return {
		navMenus,
		websiteInfo,
		healthData
	};
};
