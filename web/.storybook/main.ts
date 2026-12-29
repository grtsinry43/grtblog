import type { StorybookConfig } from '@storybook/sveltekit';

const config: StorybookConfig = {
	stories: ['../src/**/*.mdx', '../src/**/*.stories.@(js|ts|svelte)'],
	addons: [
		'@storybook/addon-svelte-csf',
		'@chromatic-com/storybook',
		'@storybook/addon-vitest',
		'@storybook/addon-a11y',
		'@storybook/addon-docs'
	],
	framework: '@storybook/sveltekit',
	viteFinal: async (config) => {
		const apiTarget = process.env.STORYBOOK_API_TARGET?.trim();
		if (!apiTarget) return config;

		return {
			...config,
			server: {
				...config.server,
				proxy: {
					...config.server?.proxy,
					'/api': {
						target: apiTarget,
						changeOrigin: true,
						secure: true
					},
					'/uploads': {
						target: apiTarget,
						changeOrigin: true,
						secure: true
					}
				}
			}
		};
	}
};
export default config;
