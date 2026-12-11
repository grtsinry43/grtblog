import {
	EXTENSION_SDK_VERSION,
	type BlockExtensionModule,
	type PageEffectExtensionModule,
	type SiteEffectExtensionModule
} from '$shared/extensions';
import { appendCacheBust, isSafeExtensionUrl } from './sdk';

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null;
}

function validateExtensionModuleBase(raw: unknown, expectedKind: string): Record<string, unknown> {
	const candidate = isRecord(raw) && 'default' in raw ? raw.default : raw;
	if (!isRecord(candidate)) {
		throw new Error('Extension entry did not export an object');
	}
	if (candidate.apiVersion !== EXTENSION_SDK_VERSION) {
		throw new Error(`Unsupported extension apiVersion: ${String(candidate.apiVersion)}`);
	}
	if (candidate.kind !== expectedKind) {
		throw new Error(`Unexpected extension kind: ${String(candidate.kind)}`);
	}
	if (typeof candidate.mount !== 'function') {
		throw new Error('Extension module is missing mount()');
	}
	return candidate;
}

export function validateBlockModule(raw: unknown): BlockExtensionModule {
	return validateExtensionModuleBase(raw, 'block') as unknown as BlockExtensionModule;
}

export function validatePageEffectModule(raw: unknown): PageEffectExtensionModule {
	return validateExtensionModuleBase(raw, 'page-effect') as unknown as PageEffectExtensionModule;
}

export function validateSiteEffectModule(raw: unknown): SiteEffectExtensionModule {
	return validateExtensionModuleBase(raw, 'site-effect') as unknown as SiteEffectExtensionModule;
}

export interface LoadExtensionOptions {
	allowDevOverride?: boolean;
	cacheBust?: string | number;
}

export type LoadBlockExtensionOptions = LoadExtensionOptions;

async function importExtensionEntry(
	entryUrl: string,
	options: LoadExtensionOptions = {}
): Promise<unknown> {
	const allowDev = options.allowDevOverride ?? false;
	if (!isSafeExtensionUrl(entryUrl, allowDev)) {
		throw new Error(`Blocked unsafe extension entry URL: "${entryUrl}"`);
	}
	const targetUrl =
		allowDev && options.cacheBust !== undefined
			? appendCacheBust(entryUrl, options.cacheBust)
			: entryUrl;
	return import(/* @vite-ignore */ targetUrl);
}

export async function loadBlockExtension(
	entryUrl: string,
	options: LoadExtensionOptions = {}
): Promise<BlockExtensionModule> {
	const imported = await importExtensionEntry(entryUrl, options);
	return validateBlockModule(imported);
}

export async function loadPageEffectExtension(
	entryUrl: string,
	options: LoadExtensionOptions = {}
): Promise<PageEffectExtensionModule> {
	const imported = await importExtensionEntry(entryUrl, options);
	return validatePageEffectModule(imported);
}

export async function loadSiteEffectExtension(
	entryUrl: string,
	options: LoadExtensionOptions = {}
): Promise<SiteEffectExtensionModule> {
	const imported = await importExtensionEntry(entryUrl, options);
	return validateSiteEffectModule(imported);
}
