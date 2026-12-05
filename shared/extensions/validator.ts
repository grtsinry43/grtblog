import type {
  MarkdownComponentAttribute,
  MarkdownComponentBody,
} from "../markdown/components";
import {
  ALLOWED_ASSET_EXTENSIONS,
  ALLOWED_ENTRY_EXTENSIONS,
  ALLOWED_STYLE_EXTENSIONS,
  EXTENSION_ISOLATIONS,
  EXTENSION_KINDS,
  EXTENSION_LIMITS,
  EXTENSION_NAME_REGEX,
  EXTENSION_PERMISSIONS,
  EXTENSION_SCHEMA_VERSION,
  EXTENSION_SDK_VERSION,
  NAMESPACE_REGEX,
  SEMVER_REGEX,
  SHA256_REGEX,
} from "./constants";
import type {
  ExtensionBlockMeta,
  ExtensionEngine,
  ExtensionIsolation,
  ExtensionKind,
  ExtensionLockfile,
  ExtensionLockfileEntry,
  ExtensionManifest,
  ExtensionParamDefinition,
  ExtensionPermission,
  ExtensionRepoEntry,
  ExtensionRepoManifest,
} from "./manifest";

export interface ValidationIssue {
  path: string;
  code: string;
  message: string;
}

export type ValidationResult<T> =
  { ok: true; data: T } | { ok: false; errors: ValidationIssue[] };

export interface ActualFileStat {
  sha256: string;
  size: number;
}

const VALID_INPUT_TYPES = ["text", "switch", "number"] as const;

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function getLowerExt(filePath: string): string {
  const lastSlash = filePath.lastIndexOf("/");
  const base = lastSlash >= 0 ? filePath.slice(lastSlash + 1) : filePath;
  const dot = base.lastIndexOf(".");
  if (dot <= 0) return "";
  return base.slice(dot).toLowerCase();
}

function hasAllowedExtension(
  filePath: string,
  allowed: readonly string[],
): boolean {
  const ext = getLowerExt(filePath);
  return ext !== "" && allowed.includes(ext);
}

export function isSafeRelativePosixPath(
  value: unknown,
  options?: { mustStartWith?: string },
): value is string {
  if (typeof value !== "string" || value.length === 0) return false;
  if (value.includes("\0") || value.includes("\\")) return false;
  if (value.startsWith("/") || value.endsWith("/")) return false;
  if (value.includes("//")) return false;

  const segments = value.split("/");
  for (const seg of segments) {
    if (seg === "" || seg === "." || seg === "..") {
      return false;
    }
  }

  if (options?.mustStartWith !== undefined) {
    if (!value.startsWith(options.mustStartWith)) return false;
    if (value.length <= options.mustStartWith.length) return false;
  }

  return true;
}

export function isAllowedAssetFile(relPath: string): boolean {
  if (!isSafeRelativePosixPath(relPath)) return false;
  return hasAllowedExtension(relPath, ALLOWED_ASSET_EXTENSIONS);
}

function validateAttributeList(
  raw: unknown,
  basePath: string,
  errors: ValidationIssue[],
): MarkdownComponentAttribute[] {
  if (!Array.isArray(raw)) {
    errors.push({
      path: basePath,
      code: "invalid_type",
      message: "Must be an array",
    });
    return [];
  }

  const result: MarkdownComponentAttribute[] = [];
  const seenKeys = new Set<string>();

  for (let i = 0; i < raw.length; i++) {
    const itemPath = `${basePath}[${i}]`;
    const item = raw[i];
    if (!isPlainObject(item)) {
      errors.push({
        path: itemPath,
        code: "invalid_type",
        message: "Must be an object",
      });
      continue;
    }
    if (typeof item.key !== "string" || item.key.trim() === "") {
      errors.push({
        path: `${itemPath}.key`,
        code: "invalid_string",
        message: "Attribute key must be a non-empty string",
      });
      continue;
    }
    if (seenKeys.has(item.key)) {
      errors.push({
        path: `${itemPath}.key`,
        code: "duplicate_key",
        message: `Duplicate attribute key "${item.key}"`,
      });
      continue;
    }
    seenKeys.add(item.key);

    if (typeof item.label !== "string" || item.label.trim() === "") {
      errors.push({
        path: `${itemPath}.label`,
        code: "invalid_string",
        message: "Attribute label must be a non-empty string",
      });
      continue;
    }

    const attr: MarkdownComponentAttribute = {
      key: item.key,
      label: item.label,
    };

    if (item.placeholder !== undefined) {
      if (typeof item.placeholder !== "string") {
        errors.push({
          path: `${itemPath}.placeholder`,
          code: "invalid_type",
          message: "placeholder must be a string",
        });
      } else {
        attr.placeholder = item.placeholder;
      }
    }

    if (item.defaultValue !== undefined) {
      if (typeof item.defaultValue !== "string") {
        errors.push({
          path: `${itemPath}.defaultValue`,
          code: "invalid_type",
          message: "defaultValue must be a string",
        });
      } else {
        attr.defaultValue = item.defaultValue;
      }
    }

    if (item.inputType !== undefined) {
      if (
        typeof item.inputType !== "string" ||
        !(VALID_INPUT_TYPES as readonly string[]).includes(item.inputType)
      ) {
        errors.push({
          path: `${itemPath}.inputType`,
          code: "invalid_enum",
          message: `inputType must be one of ${VALID_INPUT_TYPES.join(", ")}`,
        });
      } else {
        attr.inputType =
          item.inputType as MarkdownComponentAttribute["inputType"];
      }
    }

    result.push(attr);
  }

  return result;
}

function validateComponentBody(
  raw: unknown,
  basePath: string,
  errors: ValidationIssue[],
): MarkdownComponentBody | undefined {
  if (raw === undefined) return undefined;
  if (!isPlainObject(raw)) {
    errors.push({
      path: basePath,
      code: "invalid_type",
      message: "body must be an object",
    });
    return undefined;
  }
  const body: MarkdownComponentBody = {};
  for (const field of ["label", "placeholder", "defaultValue"] as const) {
    if (raw[field] !== undefined) {
      if (typeof raw[field] !== "string") {
        errors.push({
          path: `${basePath}.${field}`,
          code: "invalid_type",
          message: `${field} must be a string`,
        });
      } else {
        body[field] = raw[field];
      }
    }
  }
  return body;
}

export function validateRepoManifest(
  input: unknown,
): ValidationResult<ExtensionRepoManifest> {
  const errors: ValidationIssue[] = [];
  if (!isPlainObject(input)) {
    return {
      ok: false,
      errors: [
        {
          path: "$",
          code: "invalid_type",
          message: "Repository manifest must be an object",
        },
      ],
    };
  }

  if (input.schemaVersion !== EXTENSION_SCHEMA_VERSION) {
    errors.push({
      path: "schemaVersion",
      code: "invalid_schema_version",
      message: `schemaVersion must be ${EXTENSION_SCHEMA_VERSION}`,
    });
  }

  if (
    typeof input.namespace !== "string" ||
    !NAMESPACE_REGEX.test(input.namespace)
  ) {
    errors.push({
      path: "namespace",
      code: "invalid_namespace",
      message: "namespace must match ^[a-z0-9][a-z0-9-]{1,31}$",
    });
  }

  let repository: string | undefined;
  if (input.repository !== undefined) {
    if (
      typeof input.repository !== "string" ||
      input.repository.trim() === ""
    ) {
      errors.push({
        path: "repository",
        code: "invalid_string",
        message: "repository must be a non-empty string",
      });
    } else {
      repository = input.repository;
    }
  }

  const entries: ExtensionRepoEntry[] = [];
  if (!Array.isArray(input.extensions) || input.extensions.length === 0) {
    errors.push({
      path: "extensions",
      code: "invalid_extensions",
      message: "extensions must be a non-empty array",
    });
  } else {
    const seenNames = new Set<string>();
    const seenPaths = new Set<string>();

    for (let i = 0; i < input.extensions.length; i++) {
      const itemPath = `extensions[${i}]`;
      const item = input.extensions[i];
      if (!isPlainObject(item)) {
        errors.push({
          path: itemPath,
          code: "invalid_type",
          message: "Entry must be an object",
        });
        continue;
      }

      if (
        typeof item.name !== "string" ||
        !EXTENSION_NAME_REGEX.test(item.name)
      ) {
        errors.push({
          path: `${itemPath}.name`,
          code: "invalid_name",
          message: "Extension name must match ^[a-z0-9][a-z0-9-]{1,47}$",
        });
      } else if (seenNames.has(item.name)) {
        errors.push({
          path: `${itemPath}.name`,
          code: "duplicate_name",
          message: `Duplicate extension name "${item.name}"`,
        });
      } else {
        seenNames.add(item.name);
      }

      if (!isSafeRelativePosixPath(item.path)) {
        errors.push({
          path: `${itemPath}.path`,
          code: "unsafe_path",
          message: "Extension path must be a safe relative POSIX path",
        });
      } else if (seenPaths.has(item.path)) {
        errors.push({
          path: `${itemPath}.path`,
          code: "duplicate_path",
          message: `Duplicate extension path "${item.path}"`,
        });
      } else {
        seenPaths.add(item.path);
      }

      if (typeof item.name === "string" && typeof item.path === "string") {
        entries.push({ name: item.name, path: item.path });
      }
    }
  }

  if (errors.length > 0) {
    return { ok: false, errors };
  }

  const data: ExtensionRepoManifest = {
    schemaVersion: EXTENSION_SCHEMA_VERSION,
    namespace: input.namespace as string,
    extensions: entries,
  };
  if (repository !== undefined) {
    data.repository = repository;
  }
  return { ok: true, data };
}

export function validateExtensionManifest(
  input: unknown,
  expectedName?: string,
): ValidationResult<ExtensionManifest> {
  const errors: ValidationIssue[] = [];
  if (!isPlainObject(input)) {
    return {
      ok: false,
      errors: [
        {
          path: "$",
          code: "invalid_type",
          message: "Extension manifest must be an object",
        },
      ],
    };
  }

  if (input.schemaVersion !== EXTENSION_SCHEMA_VERSION) {
    errors.push({
      path: "schemaVersion",
      code: "invalid_schema_version",
      message: `schemaVersion must be ${EXTENSION_SCHEMA_VERSION}`,
    });
  }

  if (
    typeof input.name !== "string" ||
    !EXTENSION_NAME_REGEX.test(input.name)
  ) {
    errors.push({
      path: "name",
      code: "invalid_name",
      message: "name must match ^[a-z0-9][a-z0-9-]{1,47}$",
    });
  } else if (expectedName !== undefined && input.name !== expectedName) {
    errors.push({
      path: "name",
      code: "name_mismatch",
      message: `Manifest name "${input.name}" does not match expected "${expectedName}"`,
    });
  }

  if (typeof input.version !== "string" || !SEMVER_REGEX.test(input.version)) {
    errors.push({
      path: "version",
      code: "invalid_version",
      message: "version must be a valid SemVer string",
    });
  }

  let kind: ExtensionKind | undefined;
  if (
    typeof input.kind !== "string" ||
    !(EXTENSION_KINDS as readonly string[]).includes(input.kind)
  ) {
    errors.push({
      path: "kind",
      code: "invalid_kind",
      message: `kind must be one of ${EXTENSION_KINDS.join(", ")}`,
    });
  } else {
    kind = input.kind as ExtensionKind;
  }

  if (
    typeof input.displayName !== "string" ||
    input.displayName.trim() === ""
  ) {
    errors.push({
      path: "displayName",
      code: "invalid_string",
      message: "displayName must be a non-empty string",
    });
  }

  for (const optionalStr of ["description", "author", "license"] as const) {
    if (
      input[optionalStr] !== undefined &&
      typeof input[optionalStr] !== "string"
    ) {
      errors.push({
        path: optionalStr,
        code: "invalid_type",
        message: `${optionalStr} must be a string`,
      });
    }
  }

  let engine: ExtensionEngine | undefined;
  if (!isPlainObject(input.engine)) {
    errors.push({
      path: "engine",
      code: "invalid_type",
      message: "engine must be an object",
    });
  } else {
    if (input.engine.sdk !== EXTENSION_SDK_VERSION) {
      errors.push({
        path: "engine.sdk",
        code: "unsupported_sdk",
        message: `engine.sdk must be ${EXTENSION_SDK_VERSION}`,
      });
    }
    if (
      input.engine.grtblog !== undefined &&
      typeof input.engine.grtblog !== "string"
    ) {
      errors.push({
        path: "engine.grtblog",
        code: "invalid_type",
        message: "engine.grtblog must be a string",
      });
    } else {
      engine = {
        sdk: EXTENSION_SDK_VERSION,
        ...(typeof input.engine.grtblog === "string"
          ? { grtblog: input.engine.grtblog }
          : {}),
      };
    }
  }

  if (
    !isSafeRelativePosixPath(input.entry, { mustStartWith: "dist/" }) ||
    !hasAllowedExtension(input.entry, ALLOWED_ENTRY_EXTENSIONS)
  ) {
    errors.push({
      path: "entry",
      code: "invalid_entry",
      message: "entry must be a safe path under dist/ ending in .js or .mjs",
    });
  }

  if (input.style !== undefined) {
    if (
      !isSafeRelativePosixPath(input.style, { mustStartWith: "dist/" }) ||
      !hasAllowedExtension(input.style, ALLOWED_STYLE_EXTENSIONS)
    ) {
      errors.push({
        path: "style",
        code: "invalid_style",
        message: "style must be a safe path under dist/ ending in .css",
      });
    }
  }

  let isolation: ExtensionIsolation | undefined;
  if (input.isolation !== undefined) {
    if (
      typeof input.isolation !== "string" ||
      !(EXTENSION_ISOLATIONS as readonly string[]).includes(input.isolation)
    ) {
      errors.push({
        path: "isolation",
        code: "invalid_isolation",
        message: `isolation must be one of ${EXTENSION_ISOLATIONS.join(", ")}`,
      });
    } else {
      isolation = input.isolation as ExtensionIsolation;
      if (kind !== undefined && kind !== "block" && isolation === "shadow") {
        errors.push({
          path: "isolation",
          code: "invalid_isolation_for_kind",
          message: `isolation "shadow" is only allowed for kind "block"`,
        });
      }
    }
  }

  let permissions: ExtensionPermission[] | undefined;
  if (input.permissions !== undefined) {
    if (!Array.isArray(input.permissions)) {
      errors.push({
        path: "permissions",
        code: "invalid_type",
        message: "permissions must be an array",
      });
    } else {
      const seenPerms = new Set<string>();
      const validPerms: ExtensionPermission[] = [];
      for (let i = 0; i < input.permissions.length; i++) {
        const perm = input.permissions[i];
        if (
          typeof perm !== "string" ||
          !(EXTENSION_PERMISSIONS as readonly string[]).includes(perm)
        ) {
          errors.push({
            path: `permissions[${i}]`,
            code: "invalid_permission",
            message: `permission must be one of ${EXTENSION_PERMISSIONS.join(", ")}`,
          });
        } else if (seenPerms.has(perm)) {
          errors.push({
            path: `permissions[${i}]`,
            code: "duplicate_permission",
            message: `Duplicate permission "${perm}"`,
          });
        } else {
          seenPerms.add(perm);
          validPerms.push(perm as ExtensionPermission);
        }
      }
      permissions = validPerms;
    }
  }

  let block: ExtensionBlockMeta | undefined;
  if (kind === "block") {
    if (!isPlainObject(input.block)) {
      errors.push({
        path: "block",
        code: "missing_block_meta",
        message: 'block metadata is required when kind is "block"',
      });
    } else {
      if (
        typeof input.block.label !== "string" ||
        input.block.label.trim() === ""
      ) {
        errors.push({
          path: "block.label",
          code: "invalid_string",
          message: "block.label must be a non-empty string",
        });
      }
      const attrs = validateAttributeList(
        input.block.attrs,
        "block.attrs",
        errors,
      );
      const body = validateComponentBody(
        input.block.body,
        "block.body",
        errors,
      );

      if (typeof input.block.insertTemplate !== "string") {
        errors.push({
          path: "block.insertTemplate",
          code: "invalid_type",
          message: "block.insertTemplate must be a string",
        });
      }
      if (
        input.block.reserveHeight !== undefined &&
        typeof input.block.reserveHeight !== "string"
      ) {
        errors.push({
          path: "block.reserveHeight",
          code: "invalid_type",
          message: "block.reserveHeight must be a string",
        });
      }
      if (
        input.block.fallbackText !== undefined &&
        typeof input.block.fallbackText !== "string"
      ) {
        errors.push({
          path: "block.fallbackText",
          code: "invalid_type",
          message: "block.fallbackText must be a string",
        });
      }

      if (
        typeof input.block.label === "string" &&
        typeof input.block.insertTemplate === "string"
      ) {
        block = {
          label: input.block.label,
          attrs,
          insertTemplate: input.block.insertTemplate,
          ...(body !== undefined ? { body } : {}),
          ...(typeof input.block.reserveHeight === "string"
            ? { reserveHeight: input.block.reserveHeight }
            : {}),
          ...(typeof input.block.fallbackText === "string"
            ? { fallbackText: input.block.fallbackText }
            : {}),
        };
      }
    }
  } else if (input.block !== undefined) {
    errors.push({
      path: "block",
      code: "unexpected_block_meta",
      message: 'block metadata is only allowed when kind is "block"',
    });
  }

  let params: ExtensionParamDefinition[] | undefined;
  if (input.params !== undefined) {
    params = validateAttributeList(input.params, "params", errors);
  }

  if (errors.length > 0 || kind === undefined || engine === undefined) {
    return { ok: false, errors };
  }

  const data: ExtensionManifest = {
    schemaVersion: EXTENSION_SCHEMA_VERSION,
    name: input.name as string,
    version: input.version as string,
    kind,
    displayName: input.displayName as string,
    engine,
    entry: input.entry as string,
    ...(typeof input.description === "string"
      ? { description: input.description }
      : {}),
    ...(typeof input.author === "string" ? { author: input.author } : {}),
    ...(typeof input.license === "string" ? { license: input.license } : {}),
    ...(typeof input.style === "string" ? { style: input.style } : {}),
    ...(isolation !== undefined ? { isolation } : {}),
    ...(permissions !== undefined ? { permissions } : {}),
    ...(block !== undefined ? { block } : {}),
    ...(params !== undefined ? { params } : {}),
  };

  return { ok: true, data };
}

export function validateLockfile(
  input: unknown,
): ValidationResult<ExtensionLockfile> {
  const errors: ValidationIssue[] = [];
  if (!isPlainObject(input)) {
    return {
      ok: false,
      errors: [
        {
          path: "$",
          code: "invalid_type",
          message: "Lockfile must be an object",
        },
      ],
    };
  }

  if (input.schemaVersion !== EXTENSION_SCHEMA_VERSION) {
    errors.push({
      path: "schemaVersion",
      code: "invalid_schema_version",
      message: `schemaVersion must be ${EXTENSION_SCHEMA_VERSION}`,
    });
  }

  if (input.algorithm !== "sha256") {
    errors.push({
      path: "algorithm",
      code: "unsupported_algorithm",
      message: 'algorithm must be "sha256"',
    });
  }

  const validatedFiles: Record<string, ExtensionLockfileEntry> = {};
  if (!isPlainObject(input.files)) {
    errors.push({
      path: "files",
      code: "invalid_type",
      message: "files must be a non-empty object map",
    });
  } else {
    const entries = Object.entries(input.files);
    if (entries.length === 0) {
      errors.push({
        path: "files",
        code: "empty_files",
        message: "files must contain at least one artifact",
      });
    }
    if (entries.length > EXTENSION_LIMITS.maxFileCount) {
      errors.push({
        path: "files",
        code: "too_many_files",
        message: `File count ${entries.length} exceeds limit of ${EXTENSION_LIMITS.maxFileCount}`,
      });
    }

    let totalBytes = 0;
    for (const [filePath, entry] of entries) {
      const fieldPath = `files["${filePath}"]`;
      if (!isSafeRelativePosixPath(filePath, { mustStartWith: "dist/" })) {
        errors.push({
          path: fieldPath,
          code: "unsafe_path",
          message:
            "Lockfile path must be a safe relative POSIX path under dist/",
        });
        continue;
      }
      if (!isAllowedAssetFile(filePath)) {
        errors.push({
          path: fieldPath,
          code: "disallowed_extension",
          message: `File extension for "${filePath}" is not in the allowed asset whitelist`,
        });
        continue;
      }
      if (!isPlainObject(entry)) {
        errors.push({
          path: fieldPath,
          code: "invalid_type",
          message: "Lockfile file entry must be an object",
        });
        continue;
      }
      if (
        typeof entry.sha256 !== "string" ||
        !SHA256_REGEX.test(entry.sha256)
      ) {
        errors.push({
          path: `${fieldPath}.sha256`,
          code: "invalid_sha256",
          message: "sha256 must be a 64-character lowercase hex digest",
        });
        continue;
      }
      if (
        typeof entry.size !== "number" ||
        !Number.isSafeInteger(entry.size) ||
        entry.size < 0
      ) {
        errors.push({
          path: `${fieldPath}.size`,
          code: "invalid_size",
          message: "size must be a non-negative integer",
        });
        continue;
      }
      if (entry.size > EXTENSION_LIMITS.maxSingleFileBytes) {
        errors.push({
          path: `${fieldPath}.size`,
          code: "file_too_large",
          message: `File size ${entry.size} exceeds single-file limit of ${EXTENSION_LIMITS.maxSingleFileBytes}`,
        });
        continue;
      }

      totalBytes += entry.size;
      validatedFiles[filePath] = { sha256: entry.sha256, size: entry.size };
    }

    if (totalBytes > EXTENSION_LIMITS.maxExtensionBytes) {
      errors.push({
        path: "files",
        code: "extension_too_large",
        message: `Total bundle size ${totalBytes} exceeds limit of ${EXTENSION_LIMITS.maxExtensionBytes}`,
      });
    }
  }

  if (errors.length > 0) {
    return { ok: false, errors };
  }

  return {
    ok: true,
    data: {
      schemaVersion: EXTENSION_SCHEMA_VERSION,
      algorithm: "sha256",
      files: validatedFiles,
    },
  };
}

export interface ValidatedExtensionPackage {
  repo: ExtensionRepoManifest;
  manifest: ExtensionManifest;
  lockfile: ExtensionLockfile;
}

export function validateExtensionPackage(params: {
  repoManifest: unknown;
  extensionName: string;
  extensionManifest: unknown;
  lockfile: unknown;
  actualFiles?: Record<string, ActualFileStat>;
}): ValidationResult<ValidatedExtensionPackage> {
  const errors: ValidationIssue[] = [];

  const repoRes = validateRepoManifest(params.repoManifest);
  if (!repoRes.ok) {
    errors.push(
      ...repoRes.errors.map((err) => ({
        ...err,
        path: `repo.${err.path}`,
      })),
    );
  }

  const manifestRes = validateExtensionManifest(
    params.extensionManifest,
    params.extensionName,
  );
  if (!manifestRes.ok) {
    errors.push(
      ...manifestRes.errors.map((err) => ({
        ...err,
        path: `manifest.${err.path}`,
      })),
    );
  }

  const lockRes = validateLockfile(params.lockfile);
  if (!lockRes.ok) {
    errors.push(
      ...lockRes.errors.map((err) => ({
        ...err,
        path: `lockfile.${err.path}`,
      })),
    );
  }

  if (repoRes.ok) {
    const found = repoRes.data.extensions.some(
      (item) => item.name === params.extensionName,
    );
    if (!found) {
      errors.push({
        path: "repo.extensions",
        code: "extension_not_listed",
        message: `Extension "${params.extensionName}" is not listed in repository manifest`,
      });
    }
  }

  if (manifestRes.ok && lockRes.ok) {
    if (!(manifestRes.data.entry in lockRes.data.files)) {
      errors.push({
        path: "manifest.entry",
        code: "entry_missing_from_lockfile",
        message: `Entry file "${manifestRes.data.entry}" is not listed in manifest.lock.json`,
      });
    }
    if (
      manifestRes.data.style !== undefined &&
      !(manifestRes.data.style in lockRes.data.files)
    ) {
      errors.push({
        path: "manifest.style",
        code: "style_missing_from_lockfile",
        message: `Style file "${manifestRes.data.style}" is not listed in manifest.lock.json`,
      });
    }
  }

  if (lockRes.ok && params.actualFiles !== undefined) {
    const actualEntries = Object.entries(params.actualFiles);
    for (const [actualPath] of actualEntries) {
      if (!isSafeRelativePosixPath(actualPath, { mustStartWith: "dist/" })) {
        errors.push({
          path: `actualFiles["${actualPath}"]`,
          code: "unsafe_actual_path",
          message: `Actual file path "${actualPath}" is unsafe`,
        });
      } else if (!isAllowedAssetFile(actualPath)) {
        errors.push({
          path: `actualFiles["${actualPath}"]`,
          code: "disallowed_actual_extension",
          message: `Actual file "${actualPath}" has a disallowed extension`,
        });
      } else if (!(actualPath in lockRes.data.files)) {
        errors.push({
          path: `actualFiles["${actualPath}"]`,
          code: "unrecorded_file",
          message: `File "${actualPath}" exists on disk but is missing from manifest.lock.json`,
        });
      }
    }

    for (const [lockedPath, expected] of Object.entries(lockRes.data.files)) {
      const actual = params.actualFiles[lockedPath];
      if (!actual) {
        errors.push({
          path: `lockfile.files["${lockedPath}"]`,
          code: "missing_actual_file",
          message: `Locked file "${lockedPath}" does not exist on disk`,
        });
        continue;
      }
      if (actual.size !== expected.size) {
        errors.push({
          path: `lockfile.files["${lockedPath}"].size`,
          code: "size_mismatch",
          message: `Size mismatch for "${lockedPath}": expected ${expected.size}, got ${actual.size}`,
        });
      }
      if (actual.sha256 !== expected.sha256) {
        errors.push({
          path: `lockfile.files["${lockedPath}"].sha256`,
          code: "sha256_mismatch",
          message: `SHA-256 mismatch for "${lockedPath}"`,
        });
      }
    }
  }

  if (errors.length > 0 || !repoRes.ok || !manifestRes.ok || !lockRes.ok) {
    return { ok: false, errors };
  }

  return {
    ok: true,
    data: {
      repo: repoRes.data,
      manifest: manifestRes.data,
      lockfile: lockRes.data,
    },
  };
}
