export type KeymapBindings = Record<string, (event: KeyboardEvent) => void>;

export type KeymapOptions = {
	bindings: KeymapBindings;
	/** Re-evaluated on every key press; return false to ignore the event. */
	enabled?: () => boolean;
};

const isEditable = (target: EventTarget | null): boolean => {
	if (!(target instanceof HTMLElement)) return false;
	const tag = target.tagName;
	return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable;
};

/**
 * Bind keyboard shortcuts to `window` for as long as the node lives.
 * Keys match `event.key` exactly first, then case-insensitively for single
 * characters, so `{ r: rotate }` also answers to Shift+R.
 * Modifier combinations (ctrl/meta/alt) are left to the browser.
 */
export function keymap(node: HTMLElement, options: KeymapOptions) {
	let current = options;

	const resolve = (key: string): ((event: KeyboardEvent) => void) | undefined =>
		current.bindings[key] ?? (key.length === 1 ? current.bindings[key.toLowerCase()] : undefined);

	const onKeydown = (event: KeyboardEvent) => {
		if (event.ctrlKey || event.metaKey || event.altKey) return;
		if (isEditable(event.target)) return;
		if (current.enabled && !current.enabled()) return;

		const handler = resolve(event.key);
		if (!handler) return;
		event.preventDefault();
		handler(event);
	};

	window.addEventListener('keydown', onKeydown);

	return {
		update(next: KeymapOptions) {
			current = next;
		},
		destroy() {
			window.removeEventListener('keydown', onKeydown);
		}
	};
}
