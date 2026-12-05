import { EXTENSION_SDK_VERSION, type BlockExtensionModule } from '$shared/extensions';
import { appendCacheBust, isSafeExtensionUrl } from './sdk';

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null;
}

export function validateBlockModule(raw: unknown): BlockExtensionModule {
	const candidate = isRecord(raw) && 'default' in raw ? raw.default : raw;
	if (!isRecord(candidate)) {
		throw new Error('Extension entry did not export an object');
	}
	if (candidate.apiVersion !== EXTENSION_SDK_VERSION) {
		throw new Error(`Unsupported extension apiVersion: ${String(candidate.apiVersion)}`);
	}
	if (candidate.kind !== 'block') {
		throw new Error(`Unexpected extension kind: ${String(candidate.kind)}`);
	}
	if (typeof candidate.mount !== 'function') {
		throw new Error('Extension module is missing mount()');
	}
	return candidate as unknown as BlockExtensionModule;
}

export interface LoadBlockExtensionOptions {
	allowDevOverride?: boolean;
	cacheBust?: string | number;
}

export async function loadBlockExtension(
	entryUrl: string,
	options: LoadBlockExtensionOptions = {}
): Promise<BlockExtensionModule> {
	const allowDev = options.allowDevOverride ?? false;
	if (!isSafeExtensionUrl(entryUrl, allowDev)) {
		throw new Error(`Blocked unsafe extension entry URL: "${entryUrl}"`);
	}
	const targetUrl =
		allowDev && options.cacheBust !== undefined
			? appendCacheBust(entryUrl, options.cacheBust)
			: entryUrl;
	const imported: unknown = await import(/* @vite-ignore */ targetUrl);
	return validateBlockModule(imported);
}
