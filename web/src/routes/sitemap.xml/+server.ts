import { proxyDiscovery } from '#lib/server/discovery-proxy.ts';

export const prerender = false;
export const trailingSlash = 'never';
export const GET = proxyDiscovery;
export const HEAD = proxyDiscovery;
