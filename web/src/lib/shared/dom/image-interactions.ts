type ImageInteractionHandlers = {
	onClick?: () => void;
	onLoad?: () => void;
};

const observerPool = new Map<
	string,
	{
		observer: IntersectionObserver;
		callbacks: WeakMap<Element, () => void>;
	}
>();

export const observeNearViewport = (
	node: Element,
	onEnter: () => void,
	rootMargin = '50% 0px'
): (() => void) => {
	if (typeof window === 'undefined') return () => {};
	if (typeof IntersectionObserver === 'undefined') {
		onEnter();
		return () => {};
	}

	let entry = observerPool.get(rootMargin);
	if (!entry) {
		const callbacks = new WeakMap<Element, () => void>();
		const observer = new IntersectionObserver(
			(entries) => {
				for (const item of entries) {
					if (!item.isIntersecting) continue;
					const cb = callbacks.get(item.target);
					callbacks.delete(item.target);
					observer.unobserve(item.target);
					cb?.();
				}
			},
			{ rootMargin }
		);
		entry = { observer, callbacks };
		observerPool.set(rootMargin, entry);
	}

	entry.callbacks.set(node, onEnter);
	entry.observer.observe(node);

	return () => {
		entry.callbacks.delete(node);
		entry.observer.unobserve(node);
	};
};

export const bindImageInteractions = (
	node: HTMLImageElement,
	handlers: ImageInteractionHandlers = {}
) => {
	if (typeof window === 'undefined') return () => {};

	const handleClick = () => handlers.onClick?.();
	const handleLoad = () => handlers.onLoad?.();

	if (handlers.onClick) {
		node.addEventListener('click', handleClick);
	}
	if (handlers.onLoad) {
		node.addEventListener('load', handleLoad);
	}

	return () => {
		if (handlers.onClick) node.removeEventListener('click', handleClick);
		if (handlers.onLoad) node.removeEventListener('load', handleLoad);
	};
};
