import type { EXTENSION_SDK_VERSION } from "./constants";

export type ExtensionTheme = "light" | "dark";
export type ExtensionToastVariant = "info" | "success" | "warning" | "error";
export type ExtensionContentType = "article" | "moment" | "page" | "preview";

export interface ExtensionHostContext {
  contentType: ExtensionContentType;
  contentId?: number;
  slug?: string;
  title?: string;
  locale: string;
}

export interface HostSDKv1 {
  readonly apiVersion: typeof EXTENSION_SDK_VERSION;
  readonly extensionId: string;
  readonly theme: ExtensionTheme;
  onThemeChange(cb: (theme: ExtensionTheme) => void): () => void;
  readonly reducedMotion: boolean;
  onReducedMotionChange(cb: (reduced: boolean) => void): () => void;
  readonly signal: AbortSignal;
  readonly context: ExtensionHostContext;
  assetUrl(relativePath: string): string;
  readonly ui: {
    toast(message: string, variant?: ExtensionToastVariant): void;
  };
}

export type CleanupFn = () => void;
export type MountResult = CleanupFn | void | Promise<CleanupFn | void>;

export interface BlockMountProps {
  attrs: Record<string, string>;
  body: string;
  fallbackText?: string;
}

export interface PageEffectMountProps {
  params: Record<string, string>;
  contentRoot: HTMLElement | null;
}

export interface SiteEffectMountProps {
  params: Record<string, string>;
}

export interface BlockExtensionModule {
  readonly apiVersion: typeof EXTENSION_SDK_VERSION;
  readonly kind: "block";
  mount(
    target: HTMLElement,
    props: BlockMountProps,
    sdk: HostSDKv1,
  ): MountResult;
}

export interface PageEffectExtensionModule {
  readonly apiVersion: typeof EXTENSION_SDK_VERSION;
  readonly kind: "page-effect";
  mount(
    target: HTMLElement,
    props: PageEffectMountProps,
    sdk: HostSDKv1,
  ): MountResult;
}

export interface SiteEffectExtensionModule {
  readonly apiVersion: typeof EXTENSION_SDK_VERSION;
  readonly kind: "site-effect";
  mount(
    target: HTMLElement,
    props: SiteEffectMountProps,
    sdk: HostSDKv1,
  ): MountResult;
}

export type ExtensionModule =
  BlockExtensionModule | PageEffectExtensionModule | SiteEffectExtensionModule;

export function defineBlock(
  mod: Omit<BlockExtensionModule, "apiVersion" | "kind"> & {
    apiVersion?: typeof EXTENSION_SDK_VERSION;
    kind?: "block";
  },
): BlockExtensionModule {
  return {
    apiVersion: 1,
    kind: "block",
    mount: mod.mount,
  };
}

export function definePageEffect(
  mod: Omit<PageEffectExtensionModule, "apiVersion" | "kind"> & {
    apiVersion?: typeof EXTENSION_SDK_VERSION;
    kind?: "page-effect";
  },
): PageEffectExtensionModule {
  return {
    apiVersion: 1,
    kind: "page-effect",
    mount: mod.mount,
  };
}

export function defineSiteEffect(
  mod: Omit<SiteEffectExtensionModule, "apiVersion" | "kind"> & {
    apiVersion?: typeof EXTENSION_SDK_VERSION;
    kind?: "site-effect";
  },
): SiteEffectExtensionModule {
  return {
    apiVersion: 1,
    kind: "site-effect",
    mount: mod.mount,
  };
}
