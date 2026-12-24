export type Theme = {
  colorScheme: "light" | "dark";
  bg: string;
  text: string;
};

export type SafeArea = {
  top: number;
  bottom: number;
  left: number;
  right: number;
};

export type Platform = {
  ready(): void;
  expand(): void;
  initData(): string;
  startParam(): string;
  theme(): Theme;
  onThemeChange(handler: () => void): void;
  viewportStableHeight(): number;
  safeArea(): SafeArea;
  applyChrome(): void;
  showBackButton(onClick: () => void): void;
  hideBackButton(): void;
  hideMainButton(): void;
  showSettingsButton(onClick: () => void): void;
  hideSettingsButton(): void;
  haptic(kind: "light" | "medium"): void;
  close(): void;
};

type TelegramWebApp = {
  ready: () => void;
  expand: () => void;
  close: () => void;
  initData: string;
  initDataUnsafe?: { start_param?: string };
  colorScheme?: "light" | "dark";
  themeParams?: Record<string, string>;
  viewportStableHeight?: number;
  safeAreaInset?: { top?: number; bottom?: number; left?: number; right?: number };
  contentSafeAreaInset?: { top?: number; bottom?: number; left?: number; right?: number };
  BackButton: {
    show: () => void;
    hide: () => void;
    onClick: (cb: () => void) => void;
    offClick: (cb: () => void) => void;
  };
  MainButton: { hide: () => void };
  SettingsButton: {
    show: () => void;
    hide: () => void;
    onClick: (cb: () => void) => void;
    offClick: (cb: () => void) => void;
  };
  HapticFeedback?: { impactOccurred: (style: string) => void };
  onEvent: (event: string, cb: () => void) => void;
};

declare global {
  interface Window {
    Telegram?: { WebApp?: TelegramWebApp };
  }
}

let backHandler: (() => void) | undefined;
let settingsHandler: (() => void) | undefined;

export function createPlatform(): Platform {
  const webApp = window.Telegram?.WebApp;
  if (webApp === undefined) {
    return browserPlatform();
  }
  return telegramPlatform(webApp);
}

function telegramPlatform(webApp: TelegramWebApp): Platform {
  return {
    ready() {
      webApp.ready();
    },
    expand() {
      webApp.expand();
    },
    initData() {
      return webApp.initData ?? "";
    },
    startParam() {
      return webApp.initDataUnsafe?.start_param ?? "";
    },
    theme() {
      return {
        colorScheme: webApp.colorScheme === "dark" ? "dark" : "light",
        bg: webApp.themeParams?.bg_color ?? "",
        text: webApp.themeParams?.text_color ?? "",
      };
    },
    onThemeChange(handler) {
      webApp.onEvent("themeChanged", handler);
    },
    viewportStableHeight() {
      return webApp.viewportStableHeight ?? window.innerHeight;
    },
    safeArea() {
      const inset = webApp.safeAreaInset ?? webApp.contentSafeAreaInset ?? {};
      return {
        top: inset.top ?? 0,
        bottom: inset.bottom ?? 0,
        left: inset.left ?? 0,
        right: inset.right ?? 0,
      };
    },
    applyChrome() {
      applyTheme(this.theme());
      applyViewport(this.viewportStableHeight(), this.safeArea());
      webApp.onEvent("viewportChanged", () => {
        applyViewport(this.viewportStableHeight(), this.safeArea());
      });
      webApp.onEvent("safeAreaChanged", () => {
        applyViewport(this.viewportStableHeight(), this.safeArea());
      });
    },
    showBackButton(onClick) {
      if (backHandler !== undefined) {
        webApp.BackButton.offClick(backHandler);
      }
      backHandler = onClick;
      webApp.BackButton.onClick(onClick);
      webApp.BackButton.show();
    },
    hideBackButton() {
      if (backHandler !== undefined) {
        webApp.BackButton.offClick(backHandler);
        backHandler = undefined;
      }
      webApp.BackButton.hide();
    },
    hideMainButton() {
      webApp.MainButton.hide();
    },
    showSettingsButton(onClick) {
      if (settingsHandler !== undefined) {
        webApp.SettingsButton.offClick(settingsHandler);
      }
      settingsHandler = onClick;
      webApp.SettingsButton.onClick(onClick);
      webApp.SettingsButton.show();
    },
    hideSettingsButton() {
      if (settingsHandler !== undefined) {
        webApp.SettingsButton.offClick(settingsHandler);
        settingsHandler = undefined;
      }
      webApp.SettingsButton.hide();
    },
    haptic(kind) {
      webApp.HapticFeedback?.impactOccurred(kind);
    },
    close() {
      webApp.close();
    },
  };
}

function browserPlatform(): Platform {
  return {
    ready() {},
    expand() {},
    initData() {
      return "";
    },
    startParam() {
      return "";
    },
    theme() {
      const dark = window.matchMedia?.("(prefers-color-scheme: dark)").matches ?? false;
      return { colorScheme: dark ? "dark" : "light", bg: "", text: "" };
    },
    onThemeChange(handler) {
      window.matchMedia?.("(prefers-color-scheme: dark)").addEventListener("change", handler);
    },
    viewportStableHeight() {
      return window.innerHeight;
    },
    safeArea() {
      return { top: 0, bottom: 0, left: 0, right: 0 };
    },
    applyChrome() {
      applyTheme(this.theme());
      applyViewport(this.viewportStableHeight(), this.safeArea());
    },
    showBackButton() {},
    hideBackButton() {},
    hideMainButton() {},
    showSettingsButton() {},
    hideSettingsButton() {},
    haptic() {},
    close() {},
  };
}

export function applyTheme(theme: Theme): void {
  const root = document.documentElement;
  root.style.colorScheme = theme.colorScheme;
  root.dataset.theme = theme.colorScheme;
  if (theme.bg !== "") {
    root.style.setProperty("--tg-theme-bg-color", theme.bg);
  }
  if (theme.text !== "") {
    root.style.setProperty("--tg-theme-text-color", theme.text);
  }
}

export function applyViewport(height: number, area: SafeArea): void {
  const root = document.documentElement;
  root.style.setProperty("--tg-viewport-stable-height", `${height}px`);
  root.style.setProperty("--tg-safe-area-inset-top", `${area.top}px`);
  root.style.setProperty("--tg-safe-area-inset-bottom", `${area.bottom}px`);
  root.style.setProperty("--tg-safe-area-inset-left", `${area.left}px`);
  root.style.setProperty("--tg-safe-area-inset-right", `${area.right}px`);
}

export async function resolveInitData(platform: Platform, dev: boolean): Promise<string> {
  const live = platform.initData().trim();
  if (live !== "") {
    return live;
  }
  if (!dev) {
    return "";
  }
  const resp = await fetch("/__dev/init-data");
  if (!resp.ok) {
    return "";
  }
  const body = (await resp.json()) as { initData?: string };
  return body.initData?.trim() ?? "";
}
