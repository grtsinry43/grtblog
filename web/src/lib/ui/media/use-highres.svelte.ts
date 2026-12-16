type HighResTarget = { id: string | number; src: string };

const isAbortError = (error: unknown): boolean =>
	error instanceof DOMException && error.name === 'AbortError';

const decode = async (src: string, signal: AbortSignal): Promise<void> => {
	if (signal.aborted) throw new DOMException('Aborted', 'AbortError');

	const image = new Image();
	image.decoding = 'async';
	image.src = src;

	if (typeof image.decode === 'function') {
		await image.decode().catch(() => undefined);
		return;
	}

	await new Promise<void>((resolve, reject) => {
		image.onload = () => resolve();
		image.onerror = () => reject(new Error('image decode failed'));
	});
};

/**
 * Thumb-first image upgrade with real download progress.
 *
 * The host paints the thumbnail immediately; this loader fetches the original
 * in the background, exposes progress, and hands back a blob URL. Requests are
 * aborted when the target changes or the loader is destroyed.
 */
export class HighResLoader {
	blobUrl = $state<string | null>(null);
	loading = $state(false);
	/** 0-100 when the server sent a content-length, otherwise 0. */
	progress = $state(0);
	loadedBytes = $state(0);
	totalBytes = $state(0);
	/** True once the upgraded image has actually painted. */
	rendered = $state(false);

	#controller: AbortController | null = null;
	#targetId: string | number | null = null;

	reset(): void {
		this.#controller?.abort();
		this.#controller = null;
		this.#targetId = null;
		if (this.blobUrl?.startsWith('blob:')) URL.revokeObjectURL(this.blobUrl);
		this.blobUrl = null;
		this.loading = false;
		this.progress = 0;
		this.loadedBytes = 0;
		this.totalBytes = 0;
		this.rendered = false;
	}

	/** Abort an in-flight request without discarding what is already shown. */
	abort(): void {
		this.#controller?.abort();
		this.#controller = null;
		this.loading = false;
	}

	async load(target: HighResTarget): Promise<void> {
		if (this.#targetId === target.id && (this.loading || this.blobUrl)) return;

		this.reset();
		this.#targetId = target.id;
		this.loading = true;

		const controller = new AbortController();
		this.#controller = controller;

		try {
			const response = await fetch(target.src, { signal: controller.signal });
			if (!response.ok) throw new Error(`high-res fetch failed: ${response.status}`);

			this.totalBytes = Number.parseInt(response.headers.get('content-length') ?? '0', 10) || 0;

			if (!response.body) {
				await decode(target.src, controller.signal);
				if (controller.signal.aborted) return;
				this.#commit(target.id, target.src);
				return;
			}

			const reader = response.body.getReader();
			const chunks: Uint8Array[] = [];
			let loaded = 0;

			while (true) {
				const { done, value } = await reader.read();
				if (done) break;
				if (!value) continue;
				chunks.push(value);
				loaded += value.length;
				this.loadedBytes = loaded;
				if (this.totalBytes > 0) {
					this.progress = Math.min(100, Math.round((loaded / this.totalBytes) * 100));
				}
			}
			if (controller.signal.aborted) return;

			const blobUrl = URL.createObjectURL(new Blob(chunks as BlobPart[]));
			try {
				await decode(blobUrl, controller.signal);
			} catch (error) {
				URL.revokeObjectURL(blobUrl);
				throw error;
			}
			if (controller.signal.aborted) {
				URL.revokeObjectURL(blobUrl);
				return;
			}
			this.#commit(target.id, blobUrl);
		} catch (error) {
			if (!isAbortError(error)) {
				console.error('[lightbox] high-res upgrade failed', error);
			}
		} finally {
			if (this.#controller === controller) this.#controller = null;
			if (this.#targetId === target.id) this.loading = false;
		}
	}

	markRendered(): void {
		this.rendered = true;
	}

	#commit(id: string | number, url: string): void {
		if (this.#targetId !== id) {
			if (url.startsWith('blob:')) URL.revokeObjectURL(url);
			return;
		}
		this.blobUrl = url;
		this.progress = 100;
		this.loadedBytes = Math.max(this.loadedBytes, this.totalBytes);
		this.rendered = false;
	}
}
