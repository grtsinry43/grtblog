export type RectLike = {
	left: number;
	top: number;
	width: number;
	height: number;
};

export type FlipDelta = {
	dx: number;
	dy: number;
	sx: number;
	sy: number;
};

export type ViewTransform = {
	tx: number;
	ty: number;
	scale: number;
	rotation?: number;
};

export const FLIP_OPEN_DURATION = 320;
export const FLIP_CLOSE_DURATION = 280;
export const FLIP_OPEN_EASING = 'cubic-bezier(0.22, 1, 0.36, 1)';
export const FLIP_CLOSE_EASING = 'cubic-bezier(0.4, 0, 0.2, 1)';

export function prefersReducedMotion(): boolean {
	if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
		return false;
	}
	return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

export function isRectInViewport(
	rect: RectLike | null | undefined,
	viewport?: { width: number; height: number }
): boolean {
	if (!rect || rect.width <= 0 || rect.height <= 0) return false;
	const vw = viewport?.width ?? (typeof window !== 'undefined' ? window.innerWidth : 0);
	const vh = viewport?.height ?? (typeof window !== 'undefined' ? window.innerHeight : 0);
	if (vw <= 0 || vh <= 0) return false;
	return (
		rect.left + rect.width > 0 &&
		rect.left < vw &&
		rect.top + rect.height > 0 &&
		rect.top < vh
	);
}

export function computeFlipDelta(
	targetRect: RectLike | null | undefined,
	baseRect: RectLike | null | undefined
): FlipDelta | null {
	if (
		!targetRect ||
		!baseRect ||
		targetRect.width <= 0 ||
		targetRect.height <= 0 ||
		baseRect.width <= 0 ||
		baseRect.height <= 0
	) {
		return null;
	}
	const targetCx = targetRect.left + targetRect.width / 2;
	const targetCy = targetRect.top + targetRect.height / 2;
	const baseCx = baseRect.left + baseRect.width / 2;
	const baseCy = baseRect.top + baseRect.height / 2;
	return {
		dx: targetCx - baseCx,
		dy: targetCy - baseCy,
		sx: targetRect.width / baseRect.width,
		sy: targetRect.height / baseRect.height
	};
}

/**
 * Recover the element's untransformed layout box from its current visual rect
 * and active center-origin `translate(tx, ty) rotate(r) scale(s)` transform.
 */
export function getUntransformedRect(
	el: HTMLElement,
	transform: Partial<ViewTransform> = {}
): RectLike {
	const visual = el.getBoundingClientRect();
	const tx = transform.tx ?? 0;
	const ty = transform.ty ?? 0;
	const width = el.offsetWidth || visual.width;
	const height = el.offsetHeight || visual.height;
	const baseCx = visual.left + visual.width / 2 - tx;
	const baseCy = visual.top + visual.height / 2 - ty;
	return {
		left: baseCx - width / 2,
		top: baseCy - height / 2,
		width,
		height
	};
}

export function formatViewTransform(transform: ViewTransform): string {
	const rotation = transform.rotation ?? 0;
	return `translate(${transform.tx}px, ${transform.ty}px) rotate(${rotation}deg) scale(${transform.scale})`;
}

export function resolveShortestUnwindAngle(rotation: number): number {
	const normalized = ((rotation % 360) + 360) % 360;
	return normalized > 180 ? 360 : 0;
}

export function formatFlipTransform(delta: FlipDelta, rotationDeg = 0): string {
	return `translate(${delta.dx}px, ${delta.dy}px) rotate(${rotationDeg}deg) scale(${delta.sx}, ${delta.sy})`;
}

/**
 * Compute the actual painted image rectangle inside an `object-fit: contain` box.
 */
export function computeContainedRect(box: RectLike, naturalRatio: number): RectLike {
	if (box.width <= 0 || box.height <= 0 || !Number.isFinite(naturalRatio) || naturalRatio <= 0) {
		return box;
	}
	const boxRatio = box.width / box.height;
	let width: number;
	let height: number;
	if (naturalRatio > boxRatio) {
		width = box.width;
		height = box.width / naturalRatio;
	} else {
		height = box.height;
		width = box.height * naturalRatio;
	}
	return {
		left: box.left + (box.width - width) / 2,
		top: box.top + (box.height - height) / 2,
		width,
		height
	};
}

/**
 * Measure the true visible image DOMRect, accounting for `object-fit: contain`
 * letterboxing so FLIP transitions morph the image itself rather than its container.
 */
export function getPaintedImageRect(
	el: HTMLElement | null | undefined,
	fallbackAspect?: number
): DOMRect | null {
	if (!el) return null;
	const rect = el.getBoundingClientRect();
	if (rect.width <= 0 || rect.height <= 0) return null;
	if (typeof window === 'undefined' || !(el instanceof HTMLImageElement)) {
		return rect;
	}
	const fit = window.getComputedStyle(el).objectFit;
	if (fit !== 'contain') return rect;

	const ratio =
		el.naturalWidth > 0 && el.naturalHeight > 0
			? el.naturalWidth / el.naturalHeight
			: fallbackAspect;
	if (!ratio || ratio <= 0) return rect;

	const contained = computeContainedRect(rect, ratio);
	return new DOMRect(contained.left, contained.top, contained.width, contained.height);
}
