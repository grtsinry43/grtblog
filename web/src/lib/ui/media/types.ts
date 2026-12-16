export type MediaMetaIcon = 'camera' | 'aperture' | 'sliders' | 'map-pin' | 'clock' | 'maximize';

export type MediaMetaRow = {
	/** Stable key for keyed rendering. */
	key: string;
	value: string;
	/** Render the value in the mono face (numeric specs). */
	mono?: boolean;
	icon?: MediaMetaIcon;
};

/**
 * A single viewable image, independent of where it came from (album, post
 * body, moment). The viewer only ever sees this shape.
 */
export type MediaItem = {
	id: string | number;
	/** Full resolution source. */
	src: string;
	/** Lighter source for the first paint; falls back to `src`. */
	thumbSrc?: string;
	alt?: string;
	caption?: string | null;
	description?: string | null;
	/** Placeholder colour behind the image while it loads. */
	placeholderColor?: string;
	/** Intrinsic width / height, used to size the frame before load. */
	aspect?: number;
	meta?: MediaMetaRow[];
};

export const getMediaThumbSrc = (item: MediaItem): string => item.thumbSrc || item.src;

export const hasDedicatedThumb = (item: MediaItem): boolean =>
	Boolean(item.thumbSrc && item.thumbSrc !== item.src);
