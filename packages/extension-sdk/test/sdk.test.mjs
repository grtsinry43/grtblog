import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import {
  EXTENSION_SDK_VERSION,
  defineBlock,
  definePageEffect,
  defineSiteEffect,
  validateExtensionPackage,
  validateRepoManifest,
} from '../dist/index.js';
import { createExtensionDevHandler } from '../dist/cli.js';
import { generateExtensionLockfile, grtblogExtensionPlugin } from '../dist/vite.js';

const pkgRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..');

test('exports runtime factories and validators cleanly', () => {
  const block = defineBlock({
    mount() {
      return () => {};
    },
  });
  const pageEffect = definePageEffect({
    mount() {},
  });
  const siteEffect = defineSiteEffect({
    mount() {},
  });

  assert.equal(block.apiVersion, EXTENSION_SDK_VERSION);
  assert.equal(block.kind, 'block');
  assert.equal(pageEffect.kind, 'page-effect');
  assert.equal(siteEffect.kind, 'site-effect');

  const repoCheck = validateRepoManifest({
    schemaVersion: 1,
    namespace: 'demo-ns',
    extensions: [{ name: 'hello-card', path: 'packages/hello-card' }],
  });
  assert.equal(repoCheck.ok, true);
});

test('ships GrtBlog design tokens in dist/tokens.css', () => {
  const css = readFileSync(join(pkgRoot, 'dist/tokens.css'), 'utf8');
  assert.match(css, /--grt-radius-default:\s*3px/);
  assert.match(css, /:host\(\[data-theme='dark'\]\)/);
  assert.match(css, /--grt-jade-500/);
});

test('vite plugin generates valid manifest.lock.json and rejects bare external imports', async () => {
  const tempRepo = mkdtempSync(join(tmpdir(), 'grtblog-sdk-test-'));
  try {
    const repoManifest = {
      schemaVersion: 1,
      namespace: 'demo-ns',
      extensions: [{ name: 'hello-card', path: 'packages/hello-card' }],
    };

    const pkgDir = join(tempRepo, 'packages/hello-card');
    const distDir = join(pkgDir, 'dist');
    mkdirSync(distDir, { recursive: true });

    const manifest = {
      schemaVersion: 1,
      name: 'hello-card',
      version: '0.1.0',
      kind: 'block',
      displayName: 'Hello Card',
      engine: { sdk: 1 },
      entry: 'dist/entry.js',
      style: 'dist/style.css',
      block: {
        label: 'Hello Card',
        attrs: [],
        insertTemplate: '::: ext use="demo-ns/hello-card"\n\n:::',
      },
    };
    writeFileSync(join(pkgDir, 'extension.json'), JSON.stringify(manifest, null, 2));
    writeFileSync(
      join(distDir, 'entry.js'),
      'const mod = { apiVersion: 1, kind: "block", mount() {} };\nexport { mod as default };\n',
    );
    writeFileSync(join(distDir, 'style.css'), '.hello { color: var(--grt-text); }\n');

    const plugin = grtblogExtensionPlugin();
    plugin.configResolved?.({ root: pkgDir, build: { outDir: 'dist' } });
    await plugin.closeBundle?.();

    const lockfile = JSON.parse(readFileSync(join(pkgDir, 'manifest.lock.json'), 'utf8'));
    const pkgCheck = validateExtensionPackage({
      repoManifest,
      extensionName: 'hello-card',
      extensionManifest: manifest,
      lockfile,
    });
    assert.equal(pkgCheck.ok, true);

    // Bare specifier external import must fail lockfile generation
    writeFileSync(
      join(distDir, 'entry.js'),
      'import { mount } from "svelte";\nexport default { apiVersion: 1, kind: "block", mount() {} };\n',
    );
    assert.throws(() => generateExtensionLockfile(pkgDir), /bare-specifier external imports/);
  } finally {
    rmSync(tempRepo, { recursive: true, force: true });
  }
});

function invokeDevHandler(handler, method, url, host = 'localhost:5174') {
  const headers = new Map();
  let statusCode = 200;
  let body = '';
  const res = {
    setHeader(name, value) {
      headers.set(name.toLowerCase(), String(value));
    },
    writeHead(code, extraHeaders) {
      statusCode = code;
      if (extraHeaders && typeof extraHeaders === 'object') {
        for (const [k, v] of Object.entries(extraHeaders)) {
          headers.set(k.toLowerCase(), String(v));
        }
      }
      return res;
    },
    end(chunk) {
      if (chunk !== undefined) {
        body += Buffer.isBuffer(chunk) ? chunk.toString('utf8') : String(chunk);
      }
    },
  };
  handler({ method, url, headers: { host } }, res);
  return { statusCode, headers, body };
}

test('dev server exposes CORS-enabled metadata and dist artifacts under both /entry.js and /dist/entry.js', () => {
  const tempRepo = mkdtempSync(join(tmpdir(), 'grtblog-dev-srv-'));
  try {
    writeFileSync(
      join(tempRepo, 'grtblog-extensions.json'),
      JSON.stringify({
        schemaVersion: 1,
        namespace: 'demo-ns',
        extensions: [{ name: 'hello-card', path: 'packages/hello-card' }],
      }),
    );
    const pkgDir = join(tempRepo, 'packages/hello-card');
    const distDir = join(pkgDir, 'dist');
    mkdirSync(distDir, { recursive: true });
    writeFileSync(
      join(pkgDir, 'extension.json'),
      JSON.stringify({
        schemaVersion: 1,
        name: 'hello-card',
        version: '0.1.0',
        kind: 'block',
        displayName: 'Hello Card',
        engine: { sdk: 1 },
        entry: 'dist/entry.js',
        style: 'dist/style.css',
        block: { label: 'Hello', attrs: [], insertTemplate: '::: ext use="demo-ns/hello-card"\n\n:::' },
      }),
    );
    writeFileSync(join(distDir, 'entry.js'), 'export default { apiVersion: 1, kind: "block", mount() {} };');
    writeFileSync(join(distDir, 'style.css'), '.hello { color: red; }');

    const { handler } = createExtensionDevHandler({ pkgDir, port: 5174 });

    const metaRes = invokeDevHandler(handler, 'GET', '/__grtblog_dev.json');
    assert.equal(metaRes.statusCode, 200);
    assert.equal(metaRes.headers.get('access-control-allow-origin'), '*');
    const meta = JSON.parse(metaRes.body);
    assert.equal(meta.extId, 'demo-ns/hello-card');
    assert.equal(meta.entry, 'http://localhost:5174/entry.js');
    assert.equal(meta.style, 'http://localhost:5174/style.css');

    const entryRes = invokeDevHandler(handler, 'GET', '/entry.js');
    assert.equal(entryRes.statusCode, 200);
    assert.equal(entryRes.headers.get('access-control-allow-origin'), '*');
    assert.match(entryRes.headers.get('content-type') || '', /text\/javascript/);

    const distPrefixedRes = invokeDevHandler(handler, 'GET', '/dist/entry.js');
    assert.equal(distPrefixedRes.statusCode, 200);
    assert.equal(distPrefixedRes.headers.get('access-control-allow-origin'), '*');

    const traversalRes = invokeDevHandler(handler, 'GET', '/../extension.json');
    assert.equal(traversalRes.statusCode, 404);
  } finally {
    rmSync(tempRepo, { recursive: true, force: true });
  }
});

test('dev server supports launching from multi-package repository root', () => {
  const tempRepo = mkdtempSync(join(tmpdir(), 'grtblog-dev-repo-'));
  try {
    writeFileSync(
      join(tempRepo, 'grtblog-extensions.json'),
      JSON.stringify({
        schemaVersion: 1,
        namespace: 'demo-ns',
        extensions: [
          { name: 'svelte-counter', path: 'packages/svelte-counter' },
          { name: 'vanilla-note', path: 'packages/vanilla-note' },
        ],
      }),
    );

    for (const pkgName of ['svelte-counter', 'vanilla-note']) {
      const pkgDir = join(tempRepo, 'packages', pkgName);
      const distDir = join(pkgDir, 'dist');
      mkdirSync(distDir, { recursive: true });
      writeFileSync(
        join(pkgDir, 'extension.json'),
        JSON.stringify({
          schemaVersion: 1,
          name: pkgName,
          version: '0.1.0',
          kind: 'block',
          displayName: pkgName,
          engine: { sdk: 1 },
          entry: 'dist/entry.js',
          style: 'dist/style.css',
          block: { label: pkgName, attrs: [], insertTemplate: `::: ext use="demo-ns/${pkgName}"\n\n:::` },
        }),
      );
      writeFileSync(
        join(distDir, 'entry.js'),
        `export default { apiVersion: 1, kind: "block", mount() { return "${pkgName}"; } };`,
      );
      writeFileSync(join(distDir, 'style.css'), `.${pkgName} {}`);
    }

    const { handler } = createExtensionDevHandler({ pkgDir: tempRepo, port: 5174 });

    const metaRes = invokeDevHandler(handler, 'GET', '/__grtblog_dev.json');
    assert.equal(metaRes.statusCode, 200);
    const meta = JSON.parse(metaRes.body);
    assert.equal(meta.mode, 'repo');
    assert.equal(meta.packages.length, 2);
    assert.equal(meta.extId, 'demo-ns/svelte-counter');
    assert.equal(meta.entry, 'http://localhost:5174/svelte-counter/entry.js');

    const firstRes = invokeDevHandler(handler, 'GET', '/svelte-counter/entry.js');
    assert.equal(firstRes.statusCode, 200);
    assert.match(firstRes.body, /svelte-counter/);

    const secondRes = invokeDevHandler(handler, 'GET', '/vanilla-note/entry.js');
    assert.equal(secondRes.statusCode, 200);
    assert.match(secondRes.body, /vanilla-note/);

    const aliasRes = invokeDevHandler(handler, 'GET', '/entry.js');
    assert.equal(aliasRes.statusCode, 200);
    assert.match(aliasRes.body, /svelte-counter/);
  } finally {
    rmSync(tempRepo, { recursive: true, force: true });
  }
});
