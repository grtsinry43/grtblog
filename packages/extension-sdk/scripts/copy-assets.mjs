import { chmodSync, copyFileSync, existsSync, mkdirSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const srcCss = resolve(root, 'src/tokens.css');
const distCss = resolve(root, 'dist/tokens.css');
const distCli = resolve(root, 'dist/cli.js');

mkdirSync(dirname(distCss), { recursive: true });
copyFileSync(srcCss, distCss);
if (existsSync(distCli)) {
  chmodSync(distCli, 0o755);
}
