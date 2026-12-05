#!/usr/bin/env node
import { createServer, type IncomingMessage, type Server, type ServerResponse } from 'node:http';
import { existsSync, readFileSync, realpathSync, statSync } from 'node:fs';
import { extname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import type { ExtensionManifest, ExtensionRepoManifest } from './manifest.js';

const MIME_BY_EXT: Record<string, string> = {
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.webp': 'image/webp',
  '.avif': 'image/avif',
  '.woff2': 'font/woff2',
  '.wasm': 'application/wasm',
};

export interface ExtensionDevPackageMeta {
  extId: string;
  name: string;
  entry: string;
  style: string;
  isolation: 'shadow' | 'light';
  manifest: ExtensionManifest | null;
  hasDist: boolean;
}

export interface ExtensionDevMetadata {
  mode: 'repo' | 'package';
  extId: string;
  entry: string;
  style: string;
  isolation: 'shadow' | 'light';
  manifest: ExtensionManifest | null;
  packages: ExtensionDevPackageMeta[];
  warning?: string;
}

export interface ExtensionDevServerOptions {
  pkgDir: string;
  port?: number;
  namespace?: string;
  defaultExt?: string;
}

interface ResolvedPackage {
  name: string;
  extId: string;
  manifest: ExtensionManifest | null;
  distDir: string;
  entryRel: string;
  styleRel: string;
  isolation: 'shadow' | 'light';
  hasDist: boolean;
}

function readJsonIfExists<T>(filePath: string): T | null {
  if (!existsSync(filePath)) return null;
  try {
    return JSON.parse(readFileSync(filePath, 'utf8')) as T;
  } catch {
    return null;
  }
}

function stripDistPrefix(relPath: string): string {
  return relPath.startsWith('dist/') ? relPath.slice('dist/'.length) : relPath;
}

function inferNamespace(pkgDir: string, explicit?: string): string {
  if (explicit && explicit.trim()) return explicit.trim();
  const candidates = [
    resolve(pkgDir, 'grtblog-extensions.json'),
    resolve(pkgDir, '../grtblog-extensions.json'),
    resolve(pkgDir, '../../grtblog-extensions.json'),
  ];
  for (const candidate of candidates) {
    const repo = readJsonIfExists<Partial<ExtensionRepoManifest>>(candidate);
    if (typeof repo?.namespace === 'string' && repo.namespace.trim()) {
      return repo.namespace.trim();
    }
  }
  return 'dev';
}

function sendCorsHeaders(res: ServerResponse) {
  res.setHeader('Access-Control-Allow-Origin', '*');
  res.setHeader('Access-Control-Allow-Methods', 'GET, OPTIONS');
  res.setHeader('Access-Control-Allow-Headers', '*');
  res.setHeader('Cache-Control', 'no-store');
}

function isSafeSubPath(relPosix: string): boolean {
  if (!relPosix || relPosix.includes('\0') || relPosix.includes('\\')) return false;
  const segments = relPosix.split('/').filter(Boolean);
  if (segments.length === 0) return false;
  return segments.every((seg) => seg !== '.' && seg !== '..');
}

function buildResolvedPackage(
  packageRoot: string,
  namespace: string,
  fallbackName: string,
): ResolvedPackage {
  const manifest = readJsonIfExists<ExtensionManifest>(resolve(packageRoot, 'extension.json'));
  const name =
    typeof manifest?.name === 'string' && manifest.name.trim()
      ? manifest.name.trim()
      : fallbackName;
  const entryRel = stripDistPrefix(
    typeof manifest?.entry === 'string' && manifest.entry.trim()
      ? manifest.entry.trim()
      : 'dist/entry.js',
  );
  const styleRel =
    typeof manifest?.style === 'string' && manifest.style.trim()
      ? stripDistPrefix(manifest.style.trim())
      : '';
  const distDir = resolve(packageRoot, 'dist');
  return {
    name,
    extId: `${namespace}/${name}`,
    manifest,
    distDir,
    entryRel,
    styleRel,
    isolation: manifest?.isolation === 'light' ? 'light' : 'shadow',
    hasDist: existsSync(join(distDir, entryRel)),
  };
}

function resolveTargets(options: ExtensionDevServerOptions): {
  mode: 'repo' | 'package';
  packages: ResolvedPackage[];
  defaultPkg: ResolvedPackage | null;
  warning?: string;
} {
  const rootDir = resolve(options.pkgDir);
  const singleManifestPath = resolve(rootDir, 'extension.json');
  const repoManifestPath = resolve(rootDir, 'grtblog-extensions.json');

  if (existsSync(singleManifestPath)) {
    const namespace = inferNamespace(rootDir, options.namespace);
    const pkg = buildResolvedPackage(rootDir, namespace, 'preview-block');
    return {
      mode: 'package',
      packages: [pkg],
      defaultPkg: pkg,
      ...(pkg.hasDist
        ? {}
        : { warning: `未找到构建产物 (${pkg.name}/dist/${pkg.entryRel})，请先执行构建` }),
    };
  }

  if (existsSync(repoManifestPath)) {
    const repo = readJsonIfExists<ExtensionRepoManifest>(repoManifestPath);
    const namespace =
      options.namespace?.trim() ||
      (typeof repo?.namespace === 'string' && repo.namespace.trim() ? repo.namespace.trim() : 'dev');
    const entries = Array.isArray(repo?.extensions) ? repo.extensions : [];
    const packages = entries
      .filter((entry) => entry && isSafeSubPath(entry.path))
      .map((entry) => buildResolvedPackage(resolve(rootDir, entry.path), namespace, entry.name));

    const defaultPkg =
      (options.defaultExt
        ? packages.find(
            (pkg) => pkg.name === options.defaultExt || pkg.extId === options.defaultExt,
          )
        : undefined) ??
      packages[0] ??
      null;

    if (!defaultPkg) {
      return {
        mode: 'repo',
        packages: [],
        defaultPkg: null,
        warning: 'grtblog-extensions.json 中未列出可用扩展包',
      };
    }

    return {
      mode: 'repo',
      packages,
      defaultPkg,
      ...(defaultPkg.hasDist
        ? {}
        : { warning: `未找到构建产物 (${defaultPkg.name}/dist/${defaultPkg.entryRel})，请先执行 pnpm build` }),
    };
  }

  return {
    mode: 'package',
    packages: [],
    defaultPkg: null,
    warning: '当前目录未找到 extension.json 或 grtblog-extensions.json，请确认启动目录或先构建产物',
  };
}

export function createExtensionDevHandler(options: ExtensionDevServerOptions): {
  handler: (req: IncomingMessage, res: ServerResponse) => void;
  getMetadata: (origin: string) => ExtensionDevMetadata;
} {
  const getMetadata = (origin: string): ExtensionDevMetadata => {
    const base = origin.replace(/\/+$/, '');
    const resolved = resolveTargets(options);
    const toMeta = (pkg: ResolvedPackage): ExtensionDevPackageMeta => {
      const prefix = resolved.mode === 'repo' ? `${base}/${pkg.name}` : base;
      return {
        extId: pkg.extId,
        name: pkg.name,
        entry: `${prefix}/${pkg.entryRel}`,
        style: pkg.styleRel ? `${prefix}/${pkg.styleRel}` : '',
        isolation: pkg.isolation,
        manifest: pkg.manifest,
        hasDist: pkg.hasDist,
      };
    };

    const packagesMeta = resolved.packages.map(toMeta);
    const defaultMeta = resolved.defaultPkg ? toMeta(resolved.defaultPkg) : null;

    return {
      mode: resolved.mode,
      extId: defaultMeta?.extId ?? `${inferNamespace(resolve(options.pkgDir), options.namespace)}/preview-block`,
      entry: defaultMeta?.entry ?? `${base}/entry.js`,
      style: defaultMeta?.style ?? '',
      isolation: defaultMeta?.isolation ?? 'shadow',
      manifest: defaultMeta?.manifest ?? null,
      packages: packagesMeta,
      ...(resolved.warning ? { warning: resolved.warning } : {}),
    };
  };

  const handler = (req: IncomingMessage, res: ServerResponse) => {
    sendCorsHeaders(res);

    if (req.method === 'OPTIONS') {
      res.writeHead(204);
      res.end();
      return;
    }

    if (req.method !== 'GET' && req.method !== 'HEAD') {
      res.writeHead(405, { 'Content-Type': 'text/plain; charset=utf-8' });
      res.end('Method Not Allowed');
      return;
    }

    const host = req.headers.host || `127.0.0.1:${options.port ?? 5174}`;
    const origin = `http://${host}`;
    let pathname = '/';
    try {
      pathname = new URL(req.url || '/', origin).pathname;
    } catch {
      res.writeHead(400, { 'Content-Type': 'text/plain; charset=utf-8' });
      res.end('Bad Request');
      return;
    }

    if (pathname === '/__grtblog_dev.json') {
      const body = JSON.stringify(getMetadata(origin), null, 2);
      res.writeHead(200, { 'Content-Type': 'application/json; charset=utf-8' });
      res.end(req.method === 'HEAD' ? undefined : body);
      return;
    }

    let decodedPath = '';
    try {
      decodedPath = decodeURIComponent(pathname).replace(/^\/+/, '');
    } catch {
      res.writeHead(400, { 'Content-Type': 'text/plain; charset=utf-8' });
      res.end('Bad Request');
      return;
    }

    const resolved = resolveTargets(options);
    const segments = decodedPath.split('/').filter(Boolean);
    let targetDistDir = resolved.defaultPkg?.distDir ?? resolve(options.pkgDir, 'dist');
    let rawRel = decodedPath;

    if (segments.length >= 2) {
      const matchedPkg = resolved.packages.find((pkg) => pkg.name === segments[0]);
      if (matchedPkg) {
        targetDistDir = matchedPkg.distDir;
        rawRel = segments.slice(1).join('/');
      }
    }

    const relFromDist = stripDistPrefix(rawRel);
    if (!isSafeSubPath(relFromDist)) {
      res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
      res.end('Not Found');
      return;
    }

    const filePath = join(targetDistDir, relFromDist);
    if (!existsSync(filePath)) {
      res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
      res.end('Not Found');
      return;
    }

    const st = statSync(filePath);
    if (!st.isFile()) {
      res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
      res.end('Not Found');
      return;
    }

    const mime = MIME_BY_EXT[extname(filePath).toLowerCase()] ?? 'application/octet-stream';
    res.writeHead(200, { 'Content-Type': mime });
    if (req.method === 'HEAD') {
      res.end();
      return;
    }
    res.end(readFileSync(filePath));
  };

  return { handler, getMetadata };
}

export function createExtensionDevServer(options: ExtensionDevServerOptions): {
  server: Server;
  getMetadata: (origin: string) => ExtensionDevMetadata;
} {
  const { handler, getMetadata } = createExtensionDevHandler(options);
  const server = createServer(handler);
  return { server, getMetadata };
}

function parseCliArgs(argv: string[]): {
  command: string;
  port: number;
  dir: string;
  namespace?: string;
  defaultExt?: string;
} {
  const args = [...argv];
  const command = args[0] && !args[0].startsWith('-') ? args.shift()! : 'dev';
  let port = 5174;
  let dir = process.cwd();
  let namespace: string | undefined;
  let defaultExt: string | undefined;

  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if ((arg === '--port' || arg === '-p') && args[i + 1]) {
      const parsed = Number.parseInt(args[++i]!, 10);
      if (Number.isFinite(parsed) && parsed > 0 && parsed < 65536) {
        port = parsed;
      }
    } else if ((arg === '--dir' || arg === '-d') && args[i + 1]) {
      dir = resolve(args[++i]!);
    } else if ((arg === '--namespace' || arg === '-n') && args[i + 1]) {
      namespace = args[++i];
    } else if ((arg === '--ext' || arg === '-e') && args[i + 1]) {
      defaultExt = args[++i];
    }
  }

  return { command, port, dir, namespace, defaultExt };
}

function isMainEntry(): boolean {
  if (!process.argv[1]) return false;
  try {
    return realpathSync(process.argv[1]) === realpathSync(fileURLToPath(import.meta.url));
  } catch {
    return false;
  }
}

if (isMainEntry()) {
  const { command, port, dir, namespace, defaultExt } = parseCliArgs(process.argv.slice(2));
  if (command !== 'dev') {
    console.error(
      `Unknown command: ${command}\nUsage: grtblog-ext dev [--port 5174] [--dir .] [--ext <name>] [--namespace <ns>]`,
    );
    process.exit(1);
  }

  const { server, getMetadata } = createExtensionDevServer({
    pkgDir: dir,
    port,
    namespace,
    defaultExt,
  });
  server.listen(port, '127.0.0.1', () => {
    const origin = `http://localhost:${port}`;
    const meta = getMetadata(origin);
    console.log('');
    console.log('  GrtBlog Extension Dev Server');
    console.log(`  目录:     ${dir}`);
    console.log(`  模式:     ${meta.mode === 'repo' ? '多包仓库根目录' : '单扩展包目录'}`);
    console.log(`  连接地址: ${origin}  （可在后台「扩展开发 → 实时调试台」直接填入）`);
    if (meta.packages.length > 0) {
      console.log('  可用扩展:');
      for (const pkg of meta.packages) {
        const status = pkg.hasDist ? '✓' : '✗ 缺少 dist/';
        console.log(`    - ${pkg.extId} [${status}] -> ${pkg.entry}`);
      }
    } else {
      console.log(`  入口 ESM: ${meta.entry}`);
    }
    if (meta.warning) {
      console.warn(`  ⚠️  提示: ${meta.warning}`);
    }
    console.log('');
  });
}
