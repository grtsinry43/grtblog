import { EXTENSION_ID_REGEX, type ExtensionResolvedRef } from '$shared/extensions';
import { parseMarkdown } from 'svmarkdown';
import { markdownParseOptions } from '#lib/shared/markdown/svmarkdown.ts';

export function collectExtensionISRDeps(
	content: string | null | undefined,
	extensions: ExtensionResolvedRef[] | null | undefined
): string[] {
	const deps = new Set<string>();
	if (Array.isArray(extensions)) {
		for (const ext of extensions) {
			if (ext?.id && EXTENSION_ID_REGEX.test(ext.id)) {
				deps.add(`ext:${ext.id}`);
			}
		}
	}
	if (content && content.includes(':::')) {
		const ast = parseMarkdown(content, markdownParseOptions);
		const walk = (nodes: typeof ast.children) => {
			for (const node of nodes) {
				if (node.kind === 'component' && node.name === 'ext') {
					const use = typeof node.props?.use === 'string' ? node.props.use.trim() : '';
					if (EXTENSION_ID_REGEX.test(use)) {
						deps.add(`ext:${use}`);
					}
				}
				if ('children' in node && node.children?.length) {
					walk(node.children);
				}
			}
		};
		walk(ast.children);
	}
	return [...deps];
}
