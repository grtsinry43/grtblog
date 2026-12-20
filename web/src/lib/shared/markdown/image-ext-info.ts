import { createModelDataContext } from 'svatoms';

export interface ImageExtInfoItem {
	id: string;
	width?: number;
	height?: number;
	color?: string;
	blur?: string;
	thumbnail?: string;
}

export interface ContentExtInfo {
	images?: ImageExtInfoItem[];
}

export type ImageExtInfoState = {
	images: ImageExtInfoItem[];
	map: Map<string, ImageExtInfoItem>;
	normalizedMap: Map<string, ImageExtInfoItem>;
};

export const normalizeImageExtInfoKey = (raw: string | null | undefined): string => {
	const trimmed = (raw ?? '').trim();
	if (!trimmed) return '';

	let candidate = trimmed;
	try {
		const parsed = new URL(trimmed, 'http://local.invalid');
		if (parsed.pathname) {
			// For site-local /uploads/ paths (whether stored relative or with full origin),
			// normalize to pathname so relative Markdown links match absolute img.src seamlessly.
			if (parsed.pathname.startsWith('/uploads/')) {
				candidate = parsed.pathname;
			} else if (/^https?:/i.test(trimmed)) {
				candidate = `${parsed.origin}${parsed.pathname}`;
			} else {
				candidate = parsed.pathname;
			}
		}
	} catch {
		const qIdx = candidate.search(/[?#]/);
		if (qIdx >= 0) candidate = candidate.slice(0, qIdx);
	}

	try {
		return decodeURI(candidate);
	} catch {
		return candidate;
	}
};

export const buildImageExtInfoState = (
	extInfo?: ContentExtInfo | null
): ImageExtInfoState | null => {
	if (!extInfo?.images?.length) return null;
	const images = extInfo.images.filter((item) => item?.id);
	if (!images.length) return null;

	const map = new Map<string, ImageExtInfoItem>();
	const normalizedMap = new Map<string, ImageExtInfoItem>();
	for (const item of images) {
		map.set(item.id, item);
		const norm = normalizeImageExtInfoKey(item.id);
		if (norm && !normalizedMap.has(norm)) {
			normalizedMap.set(norm, item);
		}
	}
	return { images, map, normalizedMap };
};

export const resolveImageExtInfo = (
	state: ImageExtInfoState | null | undefined,
	src: string | null | undefined
): ImageExtInfoItem | null => {
	if (!state || !src) return null;
	const direct = state.map.get(src);
	if (direct) return direct;
	const norm = normalizeImageExtInfoKey(src);
	if (!norm) return null;
	return state.normalizedMap.get(norm) ?? null;
};

export const imageExtInfoCtx = createModelDataContext<ImageExtInfoState | null>({
	name: 'imageExtInfoCtx',
	initial: null
});
