import type {
  EXTENSION_ISOLATIONS,
  EXTENSION_KINDS,
  EXTENSION_PERMISSIONS,
  EXTENSION_SCHEMA_VERSION,
  EXTENSION_SDK_VERSION,
} from './constants.js';

export interface MarkdownComponentAttribute {
  key: string;
  label: string;
  placeholder?: string;
  defaultValue?: string;
  inputType?: 'text' | 'switch' | 'number';
}

export interface MarkdownComponentBody {
  label?: string;
  placeholder?: string;
  defaultValue?: string;
}

export type ExtensionKind = (typeof EXTENSION_KINDS)[number];
export type ExtensionIsolation = (typeof EXTENSION_ISOLATIONS)[number];
export type ExtensionPermission = (typeof EXTENSION_PERMISSIONS)[number];

export interface ExtensionRepoEntry {
  name: string;
  path: string;
}

export interface ExtensionRepoManifest {
  schemaVersion: typeof EXTENSION_SCHEMA_VERSION;
  namespace: string;
  repository?: string;
  extensions: ExtensionRepoEntry[];
}

export interface ExtensionEngine {
  grtblog?: string;
  sdk: typeof EXTENSION_SDK_VERSION;
}

export interface ExtensionBlockMeta {
  label: string;
  attrs: MarkdownComponentAttribute[];
  body?: MarkdownComponentBody;
  insertTemplate: string;
  reserveHeight?: string;
  fallbackText?: string;
}

export type ExtensionParamDefinition = MarkdownComponentAttribute;

export interface ExtensionManifest {
  schemaVersion: typeof EXTENSION_SCHEMA_VERSION;
  name: string;
  version: string;
  kind: ExtensionKind;
  displayName: string;
  description?: string;
  author?: string;
  license?: string;
  engine: ExtensionEngine;
  entry: string;
  style?: string;
  isolation?: ExtensionIsolation;
  permissions?: ExtensionPermission[];
  block?: ExtensionBlockMeta;
  params?: ExtensionParamDefinition[];
}

export interface ExtensionLockfileEntry {
  sha256: string;
  size: number;
}

export interface ExtensionLockfile {
  schemaVersion: typeof EXTENSION_SCHEMA_VERSION;
  algorithm: 'sha256';
  files: Record<string, ExtensionLockfileEntry>;
}

export interface ExtensionResolvedRef {
  id: string;
  version: string;
  kind: ExtensionKind;
  isolation: ExtensionIsolation;
  entry: string;
  style?: string;
  assetBase: string;
  digest: string;
  reserveHeight?: string;
  fallbackText?: string;
}

export function formatExtensionId(namespace: string, name: string): string {
  return `${namespace}/${name}`;
}
