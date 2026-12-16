export type ZoomTransform = { scale: number; tx: number; ty: number };

export type GestureZoomOptions = {
	/** Read at the start of every gesture. */
	getTransform: () => ZoomTransform;
	setTransform: (next: ZoomTransform) => void;
	minScale?: number;
	maxScale?: number;
	step?: number;
	/** Horizontal travel in px before a one-finger swipe counts as navigation. */
	swipeThreshold?: number;
	/** One-finger swipe while the image is not zoomed. */
	onSwipe?: (direction: 'prev' | 'next') => void;
	/** Click on the stage background while not zoomed. */
	onBackgroundTap?: () => void;
	onDragChange?: (dragging: boolean) => void;
};

const DEFAULT_MIN_SCALE = 1;
const DEFAULT_MAX_SCALE = 8;
const DEFAULT_STEP = 1.25;
const DEFAULT_SWIPE_THRESHOLD = 60;

/**
 * Pan / zoom gestures for an image stage.
 *
 * - wheel zooms towards the cursor
 * - drag pans while zoomed (mouse and one-finger touch)
 * - two-finger pinch zooms and pans
 * - one-finger swipe navigates while not zoomed
 * - a click on the stage background reports a background tap
 *
 * The action owns no state: it reads the current transform through
 * `getTransform` and writes every change through `setTransform`, so the host
 * component stays the single source of truth. Listeners are removed on destroy.
 */
export function gestureZoom(node: HTMLElement, options: GestureZoomOptions) {
	let opts = options;

	const minScale = () => opts.minScale ?? DEFAULT_MIN_SCALE;
	const maxScale = () => opts.maxScale ?? DEFAULT_MAX_SCALE;
	const step = () => opts.step ?? DEFAULT_STEP;
	const clampScale = (value: number) => Math.min(maxScale(), Math.max(minScale(), value));

	const center = () => {
		const rect = node.getBoundingClientRect();
		return { x: rect.left + rect.width / 2, y: rect.top + rect.height / 2 };
	};

	const apply = (scale: number, tx: number, ty: number) => {
		const atRest = scale <= minScale();
		opts.setTransform({ scale, tx: atRest ? 0 : tx, ty: atRest ? 0 : ty });
	};

	// --- wheel ---
	const onWheel = (event: WheelEvent) => {
		event.preventDefault();
		const { scale, tx, ty } = opts.getTransform();
		const next = clampScale(scale * (event.deltaY > 0 ? 1 / step() : step()));
		if (next === scale) return;

		const origin = center();
		const cx = event.clientX - origin.x;
		const cy = event.clientY - origin.y;
		const ratio = next / scale;
		apply(next, tx + cx * (1 - ratio), ty + cy * (1 - ratio));
	};

	// --- mouse drag ---
	let mouseDragging = false;
	let dragOrigin = { x: 0, y: 0 };
	let suppressNextClick = false;

	const onMouseDown = (event: MouseEvent) => {
		if (event.button !== 0) return;
		const { scale, tx, ty } = opts.getTransform();
		if (scale <= minScale()) return;
		mouseDragging = true;
		dragOrigin = { x: event.clientX - tx, y: event.clientY - ty };
		opts.onDragChange?.(true);
		event.preventDefault();
	};

	const onMouseMove = (event: MouseEvent) => {
		if (!mouseDragging) return;
		const { scale } = opts.getTransform();
		apply(scale, event.clientX - dragOrigin.x, event.clientY - dragOrigin.y);
	};

	const onMouseUp = () => {
		if (!mouseDragging) return;
		mouseDragging = false;
		suppressNextClick = true;
		opts.onDragChange?.(false);
	};

	// --- click on background ---
	const onClick = (event: MouseEvent) => {
		if (suppressNextClick) {
			suppressNextClick = false;
			return;
		}
		if (event.target !== node) return;
		if (opts.getTransform().scale > minScale()) return;
		opts.onBackgroundTap?.();
	};

	// --- touch ---
	let touchMoved = false;
	let touchDragging = false;
	let pinchDistance = 0;
	let pinchScale = 0;
	let pinchTx = 0;
	let pinchTy = 0;
	let pinchMid = { x: 0, y: 0 };
	let swipeStartX = 0;
	let swipeStartY = 0;

	const onTouchStart = (event: TouchEvent) => {
		touchMoved = false;

		if (event.touches.length === 2) {
			const [a, b] = [event.touches[0], event.touches[1]];
			const { scale, tx, ty } = opts.getTransform();
			pinchDistance = Math.hypot(b.clientX - a.clientX, b.clientY - a.clientY);
			pinchScale = scale;
			pinchTx = tx;
			pinchTy = ty;
			pinchMid = { x: (a.clientX + b.clientX) / 2, y: (a.clientY + b.clientY) / 2 };
			touchDragging = false;
			opts.onDragChange?.(false);
			return;
		}

		if (event.touches.length === 1) {
			const touch = event.touches[0];
			swipeStartX = touch.clientX;
			swipeStartY = touch.clientY;
			const { scale, tx, ty } = opts.getTransform();
			if (scale > minScale()) {
				touchDragging = true;
				dragOrigin = { x: touch.clientX - tx, y: touch.clientY - ty };
				opts.onDragChange?.(true);
			}
		}
	};

	const onTouchMove = (event: TouchEvent) => {
		touchMoved = true;

		if (event.touches.length === 2 && pinchDistance > 0) {
			event.preventDefault();
			const [a, b] = [event.touches[0], event.touches[1]];
			const distance = Math.hypot(b.clientX - a.clientX, b.clientY - a.clientY);
			const mid = { x: (a.clientX + b.clientX) / 2, y: (a.clientY + b.clientY) / 2 };
			const next = clampScale(pinchScale * (distance / pinchDistance));
			const origin = center();
			const ratio = pinchScale === 0 ? 1 : next / pinchScale;
			apply(
				next,
				pinchTx + (mid.x - pinchMid.x) + (pinchMid.x - origin.x) * (1 - ratio),
				pinchTy + (mid.y - pinchMid.y) + (pinchMid.y - origin.y) * (1 - ratio)
			);
			return;
		}

		if (event.touches.length === 1 && touchDragging) {
			event.preventDefault();
			const touch = event.touches[0];
			const { scale } = opts.getTransform();
			apply(scale, touch.clientX - dragOrigin.x, touch.clientY - dragOrigin.y);
		}
	};

	const onTouchEnd = (event: TouchEvent) => {
		if (event.touches.length < 2) pinchDistance = 0;

		if (event.touches.length > 0) return;

		const wasDragging = touchDragging;
		if (touchDragging) {
			touchDragging = false;
			opts.onDragChange?.(false);
		}

		const ended = event.changedTouches[0];
		if (!touchMoved || wasDragging || !ended) return;
		if (opts.getTransform().scale > minScale()) return;

		const dx = ended.clientX - swipeStartX;
		const dy = ended.clientY - swipeStartY;
		const threshold = opts.swipeThreshold ?? DEFAULT_SWIPE_THRESHOLD;
		if (Math.abs(dx) < threshold || Math.abs(dx) < Math.abs(dy)) return;

		opts.onSwipe?.(dx > 0 ? 'prev' : 'next');
	};

	node.addEventListener('wheel', onWheel, { passive: false });
	node.addEventListener('mousedown', onMouseDown);
	node.addEventListener('click', onClick);
	node.addEventListener('touchstart', onTouchStart, { passive: false });
	node.addEventListener('touchmove', onTouchMove, { passive: false });
	node.addEventListener('touchend', onTouchEnd);
	document.addEventListener('mousemove', onMouseMove);
	document.addEventListener('mouseup', onMouseUp);

	return {
		update(next: GestureZoomOptions) {
			opts = next;
		},
		destroy() {
			node.removeEventListener('wheel', onWheel);
			node.removeEventListener('mousedown', onMouseDown);
			node.removeEventListener('click', onClick);
			node.removeEventListener('touchstart', onTouchStart);
			node.removeEventListener('touchmove', onTouchMove);
			node.removeEventListener('touchend', onTouchEnd);
			document.removeEventListener('mousemove', onMouseMove);
			document.removeEventListener('mouseup', onMouseUp);
			if (mouseDragging || touchDragging) opts.onDragChange?.(false);
		}
	};
}
