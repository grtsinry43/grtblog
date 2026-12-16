import { describe, expect, it } from 'vitest';
import {
	formatBytes,
	formatCaptureDate,
	formatDevice,
	formatDimensions,
	formatLocation,
	formatShooting,
	getExifRows
} from './exif';
import type { PhotoExif } from '#lib/features/album/types.ts';

const exif: PhotoExif = {
	make: 'Fujifilm',
	model: 'X-T5',
	lensModel: 'XF 35mm F1.4 R',
	focalLength: '35mm',
	fNumber: '1.4',
	exposureTime: '1/500',
	iso: 200,
	gpsLatitude: 31.2304,
	gpsLongitude: 121.4737,
	dateTimeOriginal: '2024-03-15T09:30:00Z',
	imageWidth: 4000,
	imageHeight: 2667
};

describe('exif formatters', () => {
	it('joins make and model, and returns null when both are missing', () => {
		expect(formatDevice(exif)).toBe('Fujifilm X-T5');
		expect(formatDevice({})).toBeNull();
		expect(formatDevice(null)).toBeNull();
	});

	it('builds the shooting line only from the values that exist', () => {
		expect(formatShooting(exif)).toBe('35mm  f/1.4  1/500s  ISO 200');
		expect(formatShooting({ fNumber: '2.8' })).toBe('f/2.8');
		expect(formatShooting({})).toBeNull();
	});

	it('formats coordinates to four decimals', () => {
		expect(formatLocation(exif)).toBe('31.2304°, 121.4737°');
		expect(formatLocation({ gpsLatitude: 31.2304 })).toBeNull();
	});

	it('formats dimensions and capture date', () => {
		expect(formatDimensions(exif)).toBe('4000 × 2667');
		expect(formatDimensions({ imageWidth: 4000 })).toBeNull();
		expect(formatCaptureDate('2024-03-15T09:30:00Z')).toBe('2024年3月15日');
		expect(formatCaptureDate('nope')).toBeNull();
		expect(formatCaptureDate(undefined)).toBeNull();
	});

	it('formats byte counts', () => {
		expect(formatBytes(512)).toBe('512 B');
		expect(formatBytes(2048)).toBe('2.0 KB');
		expect(formatBytes(5 * 1024 * 1024)).toBe('5.00 MB');
		expect(formatBytes(0)).toBe('0 B');
		expect(formatBytes(-1)).toBe('0 B');
	});

	it('drops empty rows from the info panel list', () => {
		const rows = getExifRows(exif);
		expect(rows.map((row) => row.key)).toEqual([
			'camera',
			'aperture',
			'sliders',
			'map-pin',
			'clock',
			'maximize'
		]);

		expect(getExifRows({ make: 'Fujifilm' }).map((row) => row.key)).toEqual(['camera']);
		expect(getExifRows(null)).toEqual([]);
	});
});
