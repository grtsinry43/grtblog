import { browser } from '$app/environment';

export function getReducedMotionPreference(): boolean {
	if (!browser || typeof window.matchMedia !== 'function') return false;
	return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

export function subscribeReducedMotionPreference(cb: (reduced: boolean) => void): () => void {
	if (!browser || typeof window.matchMedia !== 'function') return () => {};
	const media = window.matchMedia('(prefers-reduced-motion: reduce)');
	const onChange = () => cb(media.matches);
	media.addEventListener('change', onChange);
	return () => media.removeEventListener('change', onChange);
}

export function subscribeSystemDarkPreference(cb: (isDark: boolean) => void): () => void {
	if (!browser || typeof window.matchMedia !== 'function') return () => {};
	const media = window.matchMedia('(prefers-color-scheme: dark)');
	const onChange = () => cb(media.matches);
	media.addEventListener('change', onChange);
	return () => media.removeEventListener('change', onChange);
}
