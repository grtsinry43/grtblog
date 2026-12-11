import { ofetch, FetchError } from 'ofetch';

import type { $Fetch, FetchOptions, FetchRequest, MappedResponseType, ResponseType } from 'ofetch';

import { browser } from '$app/env';
import { getToken } from '#lib/shared/token/index.ts';
import { type ApiResponse, BusinessError } from '#lib/shared/clients/types.ts';
import { authModalStore } from '#lib/shared/stores/authModalStore.ts';
import {
	DEFAULT_RATE_LIMIT_MESSAGE,
	turnstileChallengeStore
} from '#lib/shared/stores/turnstileChallengeStore.svelte.ts';
import { getOrCreateVisitorId } from '#lib/shared/visitor/visitor-id.ts';

const VISITOR_ID_HEADER = 'X-Visitor-Id';
const TURNSTILE_TOKEN_HEADER = 'X-Turnstile-Token';

type TurnstileChallengeData = {
	turnstileRequired?: boolean;
	siteKey?: string;
	scope?: string;
};

function isTurnstileRequiredError(err: unknown): err is BusinessError {
	return err instanceof BusinessError && err.code === 429 && err.bizErr === 'TURNSTILE_REQUIRED';
}

function extractTurnstileChallenge(err: BusinessError): { siteKey: string; scope: string } {
	const payload = (err.data ?? {}) as TurnstileChallengeData;
	return {
		siteKey: typeof payload.siteKey === 'string' ? payload.siteKey.trim() : '',
		scope: typeof payload.scope === 'string' ? payload.scope.trim() : ''
	};
}

function hasTurnstileTokenHeader(headers: FetchOptions['headers']): boolean {
	if (!headers) return false;
	const normalized = new Headers(headers as HeadersInit);
	return Boolean(normalized.get(TURNSTILE_TOKEN_HEADER)?.trim());
}

/**
 * 执行 API 调用，当后端返回 404 时返回 null 而非抛出异常。
 * 同时处理 BusinessError（onResponse 抛出）和 FetchError（ofetch 原生错误）两种情况。
 */
export async function fetchOrNull<T>(fn: () => Promise<T>): Promise<T | null> {
	try {
		return await fn();
	} catch (e) {
		if (e instanceof BusinessError && e.code === 404) {
			return null;
		}
		if (e instanceof FetchError && e.response?.status === 404) {
			return null;
		}
		throw e;
	}
}

const defaults: FetchOptions = {
	baseURL: '/api/v2',
	headers: {
		'Content-Type': 'application/json'
	},
	// 响应拦截：统一处理错误
	async onResponseError({ response }) {
		if (response.status === 401 && browser) {
			// 客户端收到 401，打开登录弹窗
			authModalStore.open('unauthorized');
		}

		if (browser && response.status >= 500) {
			console.error('服务器炸了:', response._data);
			// toast.error('服务器开小差了');
		}
	},
	async onResponse({ response }) {
		const res = response._data as ApiResponse<never>;

		if (typeof res?.code !== 'number') {
			return;
		}

		if (res.code === 0) {
			response._data = res.data;
		} else // 业务错误分支 (code != 0)
		{
			throw new BusinessError(
				res.code,
				res.msg || '未知错误',
				res.bizErr || '', // 业务调试信息
				res.data
			);
		}
	},
	async onRequest({ options }) {
		if (!browser) return;
		const headers = new Headers(options.headers as HeadersInit | undefined);
		const token = getToken();
		if (token && !headers.has('Authorization')) {
			headers.set('Authorization', `Bearer ${token}`);
		}
		if (!headers.has(VISITOR_ID_HEADER)) {
			const visitorId = getOrCreateVisitorId();
			if (visitorId) {
				headers.set(VISITOR_ID_HEADER, visitorId);
			}
		}
		options.headers = headers;
	}
};

const rawApi = ofetch.create(defaults);

async function fetchFallbackTurnstileSiteKey(): Promise<string> {
	try {
		const state = await rawApi<{ enabled?: boolean; siteKey?: string }>('/auth/turnstile');
		if (state?.enabled && typeof state.siteKey === 'string') {
			return state.siteKey.trim();
		}
	} catch {
		// Ignore fallback errors; caller will propagate original 429 error.
	}
	return '';
}

const clientApi = (async <T = unknown, R extends ResponseType = 'json'>(
	request: FetchRequest,
	options?: FetchOptions<R>
): Promise<MappedResponseType<R, T>> => {
	try {
		return await rawApi<T, R>(request, options);
	} catch (err) {
		if (!browser || !isTurnstileRequiredError(err) || hasTurnstileTokenHeader(options?.headers)) {
			throw err;
		}
		const challenge = extractTurnstileChallenge(err);
		const siteKey = challenge.siteKey || (await fetchFallbackTurnstileSiteKey());
		if (!siteKey) {
			throw err;
		}
		const token = await turnstileChallengeStore.requestChallenge({
			siteKey,
			message: err.message || DEFAULT_RATE_LIMIT_MESSAGE,
			scope: challenge.scope
		});
		const retryHeaders = new Headers(options?.headers as HeadersInit | undefined);
		retryHeaders.set(TURNSTILE_TOKEN_HEADER, token);
		return await rawApi<T, R>(request, {
			...options,
			headers: retryHeaders
		});
	}
}) as $Fetch;

clientApi.raw = rawApi.raw;
clientApi.native = rawApi.native;
clientApi.create = rawApi.create;

export const api: $Fetch = clientApi;

const defaultInternalApiBaseURL = 'http://localhost:8080/api/v2';

function resolveInternalApiBaseURL(): string {
	if (typeof process === 'undefined' || !process.env) {
		return defaultInternalApiBaseURL;
	}
	const raw = (process.env.INTERNAL_API_BASE_URL || '').trim();
	if (!raw) {
		return defaultInternalApiBaseURL;
	}
	if (raw.endsWith('/api/v2')) {
		return raw;
	}
	return `${raw.replace(/\/+$/, '')}/api/v2`;
}

export const createServerApi = (svelteFetch: typeof fetch) => {
	return ofetch.create({
		...defaults,
		// eslint-disable-next-line @typescript-eslint/ban-ts-comment
		// @ts-expect-error
		// eslint-disable-next-line
		fetch: svelteFetch as any, // 替换底层 fetch 为 SvelteKit 的特供版
		// 服务端优先走容器内网地址；默认回退到 localhost 便于本地开发
		baseURL: resolveInternalApiBaseURL()
	});
};

export const getApi = (svelteFetch?: typeof fetch) => {
	return svelteFetch ? createServerApi(svelteFetch) : api;
};
