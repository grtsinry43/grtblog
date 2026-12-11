import { resolve } from '$app/paths';
import type { ResolvedPathname } from '$app/types';

export const isInternalPath = (value: string): value is `/${string}` => value.startsWith('/');

const resolveConcretePath = resolve as (path: string) => ResolvedPathname;

export const resolvePath = (path: string): ResolvedPathname => {
	const normalized = path.replace(/^\/+/, '');
	return resolveConcretePath(normalized);
};

export const resolveHref = (href: string): string =>
	isInternalPath(href) ? resolvePath(href) : href;
