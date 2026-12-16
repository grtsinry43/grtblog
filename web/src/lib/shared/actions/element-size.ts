export type ElementSizeOptions = {
	/** Prefix for the written custom properties, e.g. `stage` -> `--stage-w`. */
	prefix?: string;
};

/**
 * Publish the observed size of an element as CSS custom properties
 * (`--<prefix>-w` / `--<prefix>-h`, default prefix `el`), so descendants can
 * size themselves with `calc()` without hard-coding the surrounding chrome.
 * Layout stays correct before hydration through the caller's viewport-unit
 * fallbacks. No-op during SSR; the observer is disconnected on destroy.
 */
export function elementSize(node: HTMLElement, options: ElementSizeOptions = {}) {
	let prefix = options.prefix ?? 'el';

	const write = (width: number, height: number) => {
		node.style.setProperty(`--${prefix}-w`, `${width}px`);
		node.style.setProperty(`--${prefix}-h`, `${height}px`);
	};

	write(node.clientWidth, node.clientHeight);

	if (typeof ResizeObserver === 'undefined') {
		return {
			update(next: ElementSizeOptions = {}) {
				prefix = next.prefix ?? 'el';
				write(node.clientWidth, node.clientHeight);
			},
			destroy() {}
		};
	}

	const observer = new ResizeObserver((entries) => {
		const entry = entries[entries.length - 1];
		if (!entry) return;
		write(entry.contentRect.width, entry.contentRect.height);
	});
	observer.observe(node);

	return {
		update(next: ElementSizeOptions = {}) {
			prefix = next.prefix ?? 'el';
			write(node.clientWidth, node.clientHeight);
		},
		destroy() {
			observer.disconnect();
		}
	};
}
