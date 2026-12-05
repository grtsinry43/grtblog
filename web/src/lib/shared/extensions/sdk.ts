import {
	EXTENSION_SDK_VERSION,
	isSafeRelativePosixPath,
	type ExtensionHostContext,
	type ExtensionTheme,
	type ExtensionToastVariant,
	type HostSDKv1
} from '$shared/extensions';

export function isSafeExtensionAssetUrl(url: string): boolean {
	if (typeof url !== 'string' || !url.startsWith('/ext/')) {
		return false;
	}
	if (url.startsWith('//') || url.includes('\\') || url.includes('\0')) {
		return false;
	}
	const rest = url.slice('/ext/'.length);
	return isSafeRelativePosixPath(rest);
}

export function isAllowedDevExtensionUrl(url: string): boolean {
	if (typeof url !== 'string' || url.trim() === '') {
		return false;
	}
	if (/\s|\\|\0/.test(url)) {
		return false;
	}
	try {
		const parsed = new URL(url);
		if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
			return false;
		}
		if (parsed.username || parsed.password) {
			return false;
		}
		const host = parsed.hostname.toLowerCase();
		return host === 'localhost' || host === '127.0.0.1' || host === '[::1]';
	} catch {
		return false;
	}
}

export function isSafeExtensionUrl(url: string, allowDevOverride = false): boolean {
	return isSafeExtensionAssetUrl(url) || (allowDevOverride && isAllowedDevExtensionUrl(url));
}

export function appendCacheBust(url: string, nonce: string | number): string {
	const sep = url.includes('?') ? '&' : '?';
	return `${url}${sep}_grt_dev=${encodeURIComponent(String(nonce))}`;
}

export function resolveExtensionAssetUrl(
	assetBase: string,
	relPath: string,
	allowDevOverride = false
): string {
	if (!isSafeExtensionUrl(assetBase, allowDevOverride)) {
		throw new Error(`Unsafe extension assetBase: "${assetBase}"`);
	}
	const cleanRel = relPath.startsWith('dist/') ? relPath.slice('dist/'.length) : relPath;
	if (!isSafeRelativePosixPath(cleanRel)) {
		throw new Error(`Unsafe extension asset path: "${relPath}"`);
	}
	return `${assetBase.replace(/\/+$/, '')}/${cleanRel}`;
}

export interface CreateHostSDKOptions {
	extensionId: string;
	assetBase: string;
	allowDevOverride?: boolean;
	signal: AbortSignal;
	context: ExtensionHostContext;
	getTheme: () => ExtensionTheme;
	subscribeTheme: (cb: (theme: ExtensionTheme) => void) => () => void;
	getReducedMotion?: () => boolean;
	subscribeReducedMotion?: (cb: (reduced: boolean) => void) => () => void;
	notifyToast?: (message: string, variant?: ExtensionToastVariant) => void;
}

export function createHostSDKv1(options: CreateHostSDKOptions): HostSDKv1 {
	const frozenContext: ExtensionHostContext = Object.freeze({ ...options.context });

	const getReducedMotion = options.getReducedMotion ?? (() => false);
	const subscribeReducedMotion = options.subscribeReducedMotion ?? (() => () => {});
	const notifyToast = options.notifyToast ?? (() => {});

	const sdk: HostSDKv1 = {
		apiVersion: EXTENSION_SDK_VERSION,
		extensionId: options.extensionId,
		get theme(): ExtensionTheme {
			return options.getTheme();
		},
		onThemeChange(cb) {
			if (options.signal.aborted) return () => {};
			const unsub = options.subscribeTheme(cb);
			const onAbort = () => unsub();
			options.signal.addEventListener('abort', onAbort, { once: true });
			return () => {
				options.signal.removeEventListener('abort', onAbort);
				unsub();
			};
		},
		get reducedMotion(): boolean {
			return getReducedMotion();
		},
		onReducedMotionChange(cb) {
			if (options.signal.aborted) return () => {};
			const unsub = subscribeReducedMotion(cb);
			const onAbort = () => unsub();
			options.signal.addEventListener('abort', onAbort, { once: true });
			return () => {
				options.signal.removeEventListener('abort', onAbort);
				unsub();
			};
		},
		signal: options.signal,
		context: frozenContext,
		assetUrl(relativePath: string): string {
			return resolveExtensionAssetUrl(
				options.assetBase,
				relativePath,
				options.allowDevOverride ?? false
			);
		},
		ui: Object.freeze({
			toast(message: string, variant?: ExtensionToastVariant) {
				notifyToast(message, variant);
			}
		})
	};

	return sdk;
}

export function createSubscriberHub<T>() {
	const listeners = new Set<(value: T) => void>();
	return {
		subscribe(cb: (value: T) => void): () => void {
			listeners.add(cb);
			return () => {
				listeners.delete(cb);
			};
		},
		notify(value: T, onError?: (err: unknown) => void) {
			for (const cb of listeners) {
				try {
					cb(value);
				} catch (err) {
					onError?.(err);
				}
			}
		},
		clear() {
			listeners.clear();
		}
	};
}
