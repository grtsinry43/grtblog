# @grtblog/extension-sdk

Official SDK, design tokens, manifest validators, and Vite lockfile plugin for building self-contained GrtBlog v2 ESM extensions.

## Installation

```bash
pnpm add -D @grtblog/extension-sdk
```

## Quick Start

```ts
// src/entry.ts
import { defineBlock } from '@grtblog/extension-sdk';
import './style.css';

export default defineBlock({
  mount(target, props, sdk) {
    const btn = document.createElement('button');
    btn.textContent = props.attrs.label || 'Click me';
    const onClick = () => sdk.ui.toast(`Theme: ${sdk.theme}`, 'success');
    btn.addEventListener('click', onClick);
    target.appendChild(btn);

    return () => {
      btn.removeEventListener('click', onClick);
      target.replaceChildren();
    };
  },
});
```

### Design Tokens (`@grtblog/extension-sdk/tokens.css`)

```css
@import '@grtblog/extension-sdk/tokens.css';

.card {
  border-radius: var(--grt-radius-default);
  border: 1px solid var(--grt-border);
  background: var(--grt-surface);
  color: var(--grt-text);
  font-family: var(--grt-font-sans);
}
```

### Vite Plugin (`@grtblog/extension-sdk/vite`)

Automatically generates `manifest.lock.json` after `vite build`, validates `extension.json`, and checks that `dist/entry.js` contains no bare-specifier imports:

```ts
import { defineConfig } from 'vite';
import { grtblogExtensionPlugin } from '@grtblog/extension-sdk/vite';

export default defineConfig({
  build: {
    lib: {
      entry: 'src/entry.ts',
      formats: ['es'],
      fileName: () => 'entry.js',
    },
    outDir: 'dist',
    emptyOutDir: true,
    cssFileName: 'style',
  },
  plugins: [grtblogExtensionPlugin()],
});
```
