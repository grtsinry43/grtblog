import { createHash } from 'node:crypto';
import { existsSync, readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { join, relative, resolve } from 'node:path';
import { EXTENSION_SCHEMA_VERSION } from './constants.js';
import type { ExtensionLockfile, ExtensionLockfileEntry } from './manifest.js';
import { validateExtensionManifest, validateLockfile } from './validator.js';

export interface ViteResolvedConfigLike {
  root?: string;
  build?: {
    outDir?: string;
  };
}

export interface VitePluginLike {
  name: string;
  apply?: 'build' | 'serve';
  config?(): Record<string, unknown>;
  configResolved?(config: ViteResolvedConfigLike): void;
  closeBundle?(): void | Promise<void>;
}

export interface GenerateExtensionLockfileOptions {
  /** Build output directory relative to `pkgDir`, or absolute path. Defaults to `'dist'`. */
  outDir?: string;
  /** Lockfile destination path relative to `pkgDir`, or absolute path. Defaults to `'manifest.lock.json'`. */
  lockfilePath?: string;
  /** Extension manifest path relative to `pkgDir`, or absolute path. Defaults to `'extension.json'`. */
  manifestPath?: string;
  /** Validate `extension.json` & generated lockfile if `extension.json` exists. Defaults to `true`. */
  validate?: boolean;
  /** Check built entry file for forbidden bare-specifier external imports. Defaults to `true`. */
  checkBareImports?: boolean;
}

export type GrtblogExtensionPluginOptions = GenerateExtensionLockfileOptions;

function walkDistFiles(pkgDir: string, distDir: string): Record<string, ExtensionLockfileEntry> {
  if (!existsSync(distDir)) {
    throw new Error(`[grtblog-extension] Build output directory not found: ${distDir}`);
  }

  const collected: Array<[string, ExtensionLockfileEntry]> = [];
  const walk = (dir: string) => {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const fullPath = join(dir, entry.name);
      if (entry.isDirectory()) {
        walk(fullPath);
      } else if (entry.isFile()) {
        const relPosix = relative(pkgDir, fullPath).split('\\').join('/');
        const buf = readFileSync(fullPath);
        const st = statSync(fullPath);
        collected.push([
          relPosix,
          {
            sha256: createHash('sha256').update(buf).digest('hex'),
            size: st.size,
          },
        ]);
      }
    }
  };
  walk(distDir);

  collected.sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
  return Object.fromEntries(collected);
}

export function generateExtensionLockfile(
  pkgDir: string,
  options: GenerateExtensionLockfileOptions = {},
): ExtensionLockfile {
  const rootDir = resolve(pkgDir);
  const outDir = resolve(rootDir, options.outDir ?? 'dist');
  const lockfilePath = resolve(rootDir, options.lockfilePath ?? 'manifest.lock.json');
  const manifestPath = resolve(rootDir, options.manifestPath ?? 'extension.json');

  const files = walkDistFiles(rootDir, outDir);
  const lockfile: ExtensionLockfile = {
    schemaVersion: EXTENSION_SCHEMA_VERSION,
    algorithm: 'sha256',
    files,
  };

  const lockRes = validateLockfile(lockfile);
  if (!lockRes.ok) {
    const summary = lockRes.errors.map((e) => `${e.path}: ${e.message}`).join('; ');
    throw new Error(`[grtblog-extension] Invalid generated lockfile: ${summary}`);
  }

  if (options.validate !== false && existsSync(manifestPath)) {
    const manifestRaw: unknown = JSON.parse(readFileSync(manifestPath, 'utf8'));
    const manifestRes = validateExtensionManifest(manifestRaw);
    if (!manifestRes.ok) {
      const summary = manifestRes.errors.map((e) => `${e.path}: ${e.message}`).join('; ');
      throw new Error(`[grtblog-extension] Invalid extension.json: ${summary}`);
    }

    const { entry, style } = manifestRes.data;
    if (!(entry in lockRes.data.files)) {
      throw new Error(
        `[grtblog-extension] Manifest entry "${entry}" was not emitted into ${relative(rootDir, outDir)}`,
      );
    }
    if (style !== undefined && !(style in lockRes.data.files)) {
      throw new Error(
        `[grtblog-extension] Manifest style "${style}" was not emitted into ${relative(rootDir, outDir)}`,
      );
    }

    if (options.checkBareImports !== false) {
      const entryCode = readFileSync(resolve(rootDir, entry), 'utf8');
      if (/(?:^|\n)\s*import\s+[^'"]*['"][^./]/.test(entryCode)) {
        throw new Error(
          `[grtblog-extension] Entry "${entry}" contains forbidden bare-specifier external imports. Extensions must bundle all dependencies into self-contained ESM.`,
        );
      }
    }
  }

  writeFileSync(lockfilePath, `${JSON.stringify(lockRes.data, null, 2)}\n`, 'utf8');
  return lockRes.data;
}

export function grtblogExtensionPlugin(
  options: GrtblogExtensionPluginOptions = {},
): VitePluginLike {
  let resolvedRoot = process.cwd();
  let resolvedOutDir = options.outDir ?? 'dist';

  return {
    name: 'grtblog-extension',
    apply: 'build',
    config() {
      return {
        server: { cors: true },
        preview: { cors: true },
      };
    },
    configResolved(config) {
      if (config.root) {
        resolvedRoot = config.root;
      }
      if (!options.outDir && config.build?.outDir) {
        resolvedOutDir = config.build.outDir;
      }
    },
    closeBundle() {
      generateExtensionLockfile(resolvedRoot, {
        ...options,
        outDir: resolvedOutDir,
      });
    },
  };
}
