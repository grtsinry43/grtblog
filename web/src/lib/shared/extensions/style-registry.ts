import { browser } from '$app/environment';
import { isSafeExtensionAssetUrl } from './sdk';

interface SheetEntry {
	link: HTMLLinkElement;
	count: number;
	ready: Promise<void>;
}

const activeSheets = new Map<string, SheetEntry>();

export function acquireLightStylesheet(href: string): {
	ready: Promise<void>;
	release: () => void;
} {
	if (!browser || !isSafeExtensionAssetUrl(href)) {
		return {
			ready: Promise.resolve(),
			release: () => {}
		};
	}

	const existing = activeSheets.get(href);
	if (existing) {
		existing.count += 1;
		return {
			ready: existing.ready,
			release: () => releaseLightStylesheet(href)
		};
	}

	const link = document.createElement('link');
	link.rel = 'stylesheet';
	link.href = href;
	link.dataset.grtExtensionStyle = href;

	const ready = new Promise<void>((resolve) => {
		link.addEventListener('load', () => resolve(), { once: true });
		link.addEventListener('error', () => resolve(), { once: true });
	});

	document.head.appendChild(link);
	activeSheets.set(href, { link, count: 1, ready });

	return {
		ready,
		release: () => releaseLightStylesheet(href)
	};
}

function releaseLightStylesheet(href: string) {
	const entry = activeSheets.get(href);
	if (!entry) return;
	entry.count -= 1;
	if (entry.count <= 0) {
		entry.link.remove();
		activeSheets.delete(href);
	}
}
