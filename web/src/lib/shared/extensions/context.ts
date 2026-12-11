import { createModelDataContext } from 'svatoms';
import {
	EXTENSION_ID_REGEX,
	type ExtensionContentType,
	type ExtensionResolvedRef
} from '$shared/extensions';
import { getApi } from '#lib/shared/clients/api.ts';

export interface ExtensionContextData {
	contentType: ExtensionContentType;
	contentId?: number;
	slug?: string;
	title?: string;
	locale?: string;
	extensions: ExtensionResolvedRef[];
	allowClientResolve?: boolean;
	allowDevOverride?: boolean;
	devOverrides?: Record<string, ExtensionResolvedRef>;
	devReloadNonce?: number;
}

export const extensionRefsCtx = createModelDataContext<ExtensionContextData | null>({
	name: 'extensionRefsCtx',
	initial: null
});

const resolvedCache = new Map<string, ExtensionResolvedRef | null>();
const inflightRequests = new Map<string, Promise<ExtensionResolvedRef | null>>();

export async function resolveExtensionByIdClient(
	extId: string
): Promise<ExtensionResolvedRef | null> {
	if (!EXTENSION_ID_REGEX.test(extId)) {
		return null;
	}
	if (resolvedCache.has(extId)) {
		return resolvedCache.get(extId) ?? null;
	}
	const inflight = inflightRequests.get(extId);
	if (inflight) {
		return inflight;
	}

	const promise = (async () => {
		try {
			const api = getApi();
			const refs = await api<ExtensionResolvedRef[]>('/public/extensions/resolve', {
				query: { ids: extId }
			});
			const found = Array.isArray(refs) ? (refs.find((item) => item.id === extId) ?? null) : null;
			if (found !== null) {
				resolvedCache.set(extId, found);
			}
			return found;
		} catch {
			return null;
		} finally {
			inflightRequests.delete(extId);
		}
	})();

	inflightRequests.set(extId, promise);
	return promise;
}
