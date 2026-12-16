import type { PhotoExif } from '#lib/features/album/types.ts';

export type ExifIcon = 'camera' | 'aperture' | 'sliders' | 'map-pin' | 'clock' | 'maximize';

export type ExifRow = {
	key: ExifIcon;
	value: string;
	/** Render the value in the mono face (numeric specs). */
	mono?: boolean;
};

const join = (parts: Array<string | null | undefined>, separator = '  '): string | null => {
	const kept = parts.filter((part): part is string => Boolean(part && part.trim()));
	return kept.length ? kept.join(separator) : null;
};

export const formatDevice = (exif?: PhotoExif | null): string | null => {
	if (!exif) return null;
	return join([exif.make, exif.model], ' ');
};

export const formatLens = (exif?: PhotoExif | null): string | null => {
	if (!exif?.lensModel) return null;
	return String(exif.lensModel);
};

export const formatShooting = (exif?: PhotoExif | null): string | null => {
	if (!exif) return null;
	return join([
		exif.focalLength ? String(exif.focalLength) : null,
		exif.fNumber ? `f/${exif.fNumber}` : null,
		exif.exposureTime ? `${exif.exposureTime}s` : null,
		exif.iso ? `ISO ${exif.iso}` : null
	]);
};

export const formatLocation = (exif?: PhotoExif | null): string | null => {
	if (!exif?.gpsLatitude || !exif?.gpsLongitude) return null;
	return `${exif.gpsLatitude.toFixed(4)}°, ${exif.gpsLongitude.toFixed(4)}°`;
};

export const formatDimensions = (exif?: PhotoExif | null): string | null => {
	if (!exif?.imageWidth || !exif?.imageHeight) return null;
	return `${exif.imageWidth} × ${exif.imageHeight}`;
};

/** "2024年3月15日" — locale independent so it is safe to assert in tests. */
export const formatCaptureDate = (value?: string | null): string | null => {
	if (!value) return null;
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) return null;
	return `${date.getFullYear()}年${date.getMonth() + 1}月${date.getDate()}日`;
};

export const formatBytes = (bytes: number): string => {
	if (!Number.isFinite(bytes) || bytes <= 0) return '0 B';
	if (bytes < 1024) return `${Math.round(bytes)} B`;
	if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
	return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
};

/** Rows for the info panel, already filtered to the values that exist. */
export const getExifRows = (exif?: PhotoExif | null): ExifRow[] => {
	if (!exif) return [];
	const rows: ExifRow[] = [
		{ key: 'camera', value: formatDevice(exif) ?? '' },
		{ key: 'aperture', value: formatLens(exif) ?? '' },
		{ key: 'sliders', value: formatShooting(exif) ?? '', mono: true },
		{ key: 'map-pin', value: formatLocation(exif) ?? '', mono: true },
		{ key: 'clock', value: formatCaptureDate(exif.dateTimeOriginal) ?? '', mono: true },
		{ key: 'maximize', value: formatDimensions(exif) ?? '', mono: true }
	];
	return rows.filter((row) => row.value);
};
