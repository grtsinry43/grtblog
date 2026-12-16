let lockCount = 0;
let previousOverflow = '';

/**
 * Freeze `body` scrolling while an overlay is open. Nested locks are counted,
 * so the page only unlocks when the last overlay closes.
 * SSR safe: returns a no-op when there is no document.
 */
export const lockScroll = (): (() => void) => {
	if (typeof document === 'undefined') return () => {};

	if (lockCount === 0) {
		previousOverflow = document.body.style.overflow;
		document.body.style.overflow = 'hidden';
	}
	lockCount += 1;

	let released = false;
	return () => {
		if (released) return;
		released = true;
		lockCount = Math.max(0, lockCount - 1);
		if (lockCount === 0) {
			document.body.style.overflow = previousOverflow;
			previousOverflow = '';
		}
	};
};
