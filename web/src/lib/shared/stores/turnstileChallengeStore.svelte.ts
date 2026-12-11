import { browser } from '$app/environment';
import { BusinessError } from '$lib/shared/clients/types';
import { windowStore } from './windowStore.svelte';

export const DEFAULT_RATE_LIMIT_MESSAGE = '操作太快了，休息一下吧。';

export type TurnstileChallengeRequest = {
	siteKey: string;
	message?: string;
	scope?: string;
};

type QueuedChallenge = {
	siteKey: string;
	message: string;
	scope: string;
	resolve: (token: string) => void;
	reject: (err: unknown) => void;
};

class TurnstileChallengeStore {
	active = $state(false);
	siteKey = $state('');
	message = $state(DEFAULT_RATE_LIMIT_MESSAGE);
	scope = $state('');
	attempt = $state(0);

	private current: QueuedChallenge | null = null;
	private queue: QueuedChallenge[] = [];

	requestChallenge(req: TurnstileChallengeRequest): Promise<string> {
		if (!browser) {
			return Promise.reject(
				new BusinessError(429, req.message || DEFAULT_RATE_LIMIT_MESSAGE, 'TURNSTILE_REQUIRED')
			);
		}

		return new Promise<string>((resolve, reject) => {
			const item: QueuedChallenge = {
				siteKey: req.siteKey.trim(),
				message: req.message?.trim() || DEFAULT_RATE_LIMIT_MESSAGE,
				scope: req.scope?.trim() || '',
				resolve,
				reject
			};

			if (!this.current) {
				this.activate(item);
			} else {
				this.queue.push(item);
			}
		});
	}

	complete(token: string) {
		const normalized = token.trim();
		if (!normalized || !this.current) return;

		const done = this.current;
		this.current = null;
		this.active = false;

		if (this.queue.length > 0) {
			const next = this.queue.shift()!;
			this.activate(next);
		} else if (windowStore.kind === 'turnstile-challenge') {
			windowStore.close();
		}

		done.resolve(normalized);
	}

	cancel() {
		this.rejectAll();
		if (windowStore.kind === 'turnstile-challenge' && windowStore.isOpen) {
			windowStore.close();
		}
	}

	/** Sync external FloatingWindow close/switch without re-triggering windowStore.close(). */
	syncWindowClosed() {
		if (!this.active && !this.current) return;
		this.rejectAll();
	}

	private activate(item: QueuedChallenge) {
		this.current = item;
		this.siteKey = item.siteKey;
		this.message = item.message;
		this.scope = item.scope;
		this.attempt += 1;
		this.active = true;
		windowStore.open('安全验证', { scope: item.scope }, 'turnstile-challenge');
	}

	private rejectAll() {
		const pending: QueuedChallenge[] = [];
		if (this.current) {
			pending.push(this.current);
			this.current = null;
		}
		if (this.queue.length > 0) {
			pending.push(...this.queue);
			this.queue = [];
		}

		this.active = false;
		this.siteKey = '';
		this.scope = '';

		for (const item of pending) {
			item.reject(new BusinessError(429, item.message, 'TURNSTILE_REQUIRED'));
		}
	}
}

export const turnstileChallengeStore = new TurnstileChallengeStore();
