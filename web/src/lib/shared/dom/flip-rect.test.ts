import { describe, expect, it } from 'vitest';
import {
	computeContainedRect,
	computeFlipDelta,
	formatFlipTransform,
	formatViewTransform,
	isRectInViewport,
	resolveShortestUnwindAngle
} from './flip-rect';

describe('flip-rect', () => {
	it('computes centered translation and scale deltas between origin and base rect', () => {
		const delta = computeFlipDelta(
			{ left: 100, top: 80, width: 200, height: 100 },
			{ left: 300, top: 200, width: 800, height: 400 }
		);
		expect(delta).toEqual({
			dx: -500,
			dy: -270,
			sx: 0.25,
			sy: 0.25
		});
	});

	it('returns null for empty or invalid rects', () => {
		expect(
			computeFlipDelta({ left: 0, top: 0, width: 0, height: 100 }, { left: 0, top: 0, width: 200, height: 100 })
		).toBeNull();
		expect(computeFlipDelta(null, { left: 0, top: 0, width: 200, height: 100 })).toBeNull();
	});

	it('detects whether a rect intersects the viewport', () => {
		const viewport = { width: 1280, height: 720 };
		expect(isRectInViewport({ left: 10, top: 10, width: 100, height: 80 }, viewport)).toBe(true);
		expect(isRectInViewport({ left: -50, top: 10, width: 100, height: 80 }, viewport)).toBe(true);
		expect(isRectInViewport({ left: 0, top: 800, width: 100, height: 80 }, viewport)).toBe(false);
		expect(isRectInViewport({ left: 0, top: -100, width: 100, height: 80 }, viewport)).toBe(false);
		expect(isRectInViewport({ left: 10, top: 10, width: 0, height: 80 }, viewport)).toBe(false);
	});

	it('unwinds rotations via the shortest angle and formats transforms cleanly', () => {
		expect(resolveShortestUnwindAngle(0)).toBe(0);
		expect(resolveShortestUnwindAngle(90)).toBe(0);
		expect(resolveShortestUnwindAngle(180)).toBe(0);
		expect(resolveShortestUnwindAngle(270)).toBe(360);
		expect(formatViewTransform({ tx: 10, ty: -20, rotation: 90, scale: 1.5 })).toBe(
			'translate(10px, -20px) rotate(90deg) scale(1.5)'
		);
		expect(formatFlipTransform({ dx: 12, dy: -8, sx: 0.5, sy: 0.5 }, 360)).toBe(
			'translate(12px, -8px) rotate(360deg) scale(0.5, 0.5)'
		);
	});

	it('computes the painted image rect inside an object-fit: contain box', () => {
		// Portrait 1:2 image inside an 800x400 gallery box -> 200x400 centered
		expect(computeContainedRect({ left: 100, top: 50, width: 800, height: 400 }, 0.5)).toEqual({
			left: 400,
			top: 50,
			width: 200,
			height: 400
		});
		// Wide 4:1 image inside an 800x400 gallery box -> 800x200 centered
		expect(computeContainedRect({ left: 100, top: 50, width: 800, height: 400 }, 4)).toEqual({
			left: 100,
			top: 150,
			width: 800,
			height: 200
		});
	});
});
