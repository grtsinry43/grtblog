/**
 * Track the pointer inside an element and expose it as `--mouse-x` / `--mouse-y`
 * CSS variables, for cursor-following highlights. Writes go straight to the style
 * (no component state), throttled to one per animation frame.
 */
export function pointerGlow(node: HTMLElement) {
	if (typeof window === 'undefined') return {};

	let frame = 0;
	let x = 0;
	let y = 0;

	const flush = () => {
		frame = 0;
		node.style.setProperty('--mouse-x', `${x}px`);
		node.style.setProperty('--mouse-y', `${y}px`);
	};

	const onMove = (event: PointerEvent) => {
		if (event.pointerType === 'touch') return;
		const rect = node.getBoundingClientRect();
		x = event.clientX - rect.left;
		y = event.clientY - rect.top;
		if (!frame) frame = requestAnimationFrame(flush);
	};

	node.addEventListener('pointermove', onMove, { passive: true });

	return {
		destroy() {
			if (frame) cancelAnimationFrame(frame);
			node.removeEventListener('pointermove', onMove);
		}
	};
}
