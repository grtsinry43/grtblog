export const EXTENSION_SCHEMA_VERSION = 1 as const;
export const EXTENSION_SDK_VERSION = 1 as const;

export const EXTENSION_KINDS = ["block", "page-effect", "site-effect"] as const;
export const EXTENSION_ISOLATIONS = ["shadow", "light"] as const;
export const EXTENSION_PERMISSIONS = [
  "network",
  "storage",
  "clipboard",
] as const;

export const NAMESPACE_REGEX = /^[a-z0-9][a-z0-9-]{1,31}$/;
export const EXTENSION_NAME_REGEX = /^[a-z0-9][a-z0-9-]{1,47}$/;
export const EXTENSION_ID_REGEX =
  /^[a-z0-9][a-z0-9-]{1,31}\/[a-z0-9][a-z0-9-]{1,47}$/;
export const SEMVER_REGEX =
  /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$/;
export const SHA256_REGEX = /^[a-f0-9]{64}$/;

export const ALLOWED_ASSET_EXTENSIONS = [
  ".js",
  ".mjs",
  ".css",
  ".json",
  ".svg",
  ".png",
  ".jpg",
  ".jpeg",
  ".webp",
  ".avif",
  ".woff2",
  ".wasm",
] as const;

export const ALLOWED_ENTRY_EXTENSIONS = [".js", ".mjs"] as const;
export const ALLOWED_STYLE_EXTENSIONS = [".css"] as const;

export const EXTENSION_LIMITS = {
  maxRepoBytes: 50 * 1024 * 1024,
  maxExtensionBytes: 10 * 1024 * 1024,
  maxSingleFileBytes: 5 * 1024 * 1024,
  maxFileCount: 100,
} as const;
