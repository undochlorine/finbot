export type Theme = {
  colorScheme: "dark";
  bg: string;
  text: string;
  hint: string;
  link: string;
  button: string;
  buttonText: string;
  secondary: string;
  header: string;
  section: string;
  subtitle: string;
  destructive: string;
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
  showMainButton(text: string, onClick: () => void): void;
  hideMainButton(): void;
  nativeMainButton(): boolean;
  nativeBackButton(): boolean;
  enableClosingConfirmation(): void;
  disableClosingConfirmation(): void;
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
  platform?: string;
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
  MainButton: {
    setText: (text: string) => void;
    show: () => void;
    hide: () => void;
    enable: () => void;
    disable: () => void;
    showProgress: (leaveActive?: boolean) => void;
    hideProgress: () => void;
    onClick: (cb: () => void) => void;
    offClick: (cb: () => void) => void;
  };
  enableClosingConfirmation?: () => void;
  disableClosingConfirmation?: () => void;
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
let mainHandler: (() => void) | undefined;
let settingsHandler: (() => void) | undefined;

export function createPlatform(): Platform {
  const webApp = window.Telegram?.WebApp;
  if (webApp === undefined || (webApp.initData ?? "").trim() === "" || webApp.platform === "unknown") {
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
      return startParamFromInitData(webApp.initData ?? "");
    },
    theme() {
      return themeFromParams(webApp.themeParams);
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
    showMainButton(text, onClick) {
      if (mainHandler !== undefined) {
        webApp.MainButton.offClick(mainHandler);
      }
      mainHandler = onClick;
      webApp.MainButton.setText(text);
      webApp.MainButton.onClick(onClick);
      webApp.MainButton.enable();
      webApp.MainButton.hideProgress();
      webApp.MainButton.show();
    },
    hideMainButton() {
      if (mainHandler !== undefined) {
        webApp.MainButton.offClick(mainHandler);
        mainHandler = undefined;
      }
      webApp.MainButton.hideProgress();
      webApp.MainButton.hide();
    },
    nativeMainButton() {
      return true;
    },
    nativeBackButton() {
      return true;
    },
    enableClosingConfirmation() {
      webApp.enableClosingConfirmation?.();
    },
    disableClosingConfirmation() {
      webApp.disableClosingConfirmation?.();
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
      return emptyTheme("dark");
    },
    onThemeChange() {},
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
    showMainButton() {},
    hideMainButton() {},
    nativeMainButton() {
      return false;
    },
    nativeBackButton() {
      return false;
    },
    enableClosingConfirmation() {},
    disableClosingConfirmation() {},
    showSettingsButton() {},
    hideSettingsButton() {},
    haptic() {},
    close() {},
  };
}

export function applyTheme(theme: Theme): void {
  const root = document.documentElement;
  root.style.colorScheme = "dark";
  root.dataset.theme = "dark";
  setThemeVar(root, "--tg-theme-bg-color", theme.bg);
  setThemeVar(root, "--tg-theme-text-color", theme.text);
  setThemeVar(root, "--tg-theme-hint-color", theme.hint);
  setThemeVar(root, "--tg-theme-link-color", theme.link);
  setThemeVar(root, "--tg-theme-button-color", theme.button);
  setThemeVar(root, "--tg-theme-button-text-color", theme.buttonText);
  setThemeVar(root, "--tg-theme-secondary-bg-color", theme.secondary);
  setThemeVar(root, "--tg-theme-header-bg-color", theme.header);
  setThemeVar(root, "--tg-theme-section-bg-color", theme.section);
  setThemeVar(root, "--tg-theme-subtitle-text-color", theme.subtitle);
  setThemeVar(root, "--tg-theme-destructive-text-color", theme.destructive);
}

function emptyTheme(colorScheme: "dark"): Theme {
  return {
    colorScheme,
    bg: "",
    text: "",
    hint: "",
    link: "",
    button: "",
    buttonText: "",
    secondary: "",
    header: "",
    section: "",
    subtitle: "",
    destructive: "",
  };
}

function themeFromParams(params: Record<string, string> | undefined): Theme {
  const theme = emptyTheme("dark");
  if (params === undefined) {
    return theme;
  }
  theme.bg = params.bg_color ?? "";
  theme.text = params.text_color ?? "";
  theme.hint = params.hint_color ?? "";
  theme.link = params.link_color ?? "";
  theme.button = params.button_color ?? "";
  theme.buttonText = params.button_text_color ?? "";
  theme.secondary = params.secondary_bg_color ?? "";
  theme.header = params.header_bg_color ?? "";
  theme.section = params.section_bg_color ?? "";
  theme.subtitle = params.subtitle_text_color ?? "";
  theme.destructive = params.destructive_text_color ?? "";
  return theme;
}

function startParamFromInitData(initData: string): string {
  return new URLSearchParams(initData).get("start_param") ?? "";
}

function setThemeVar(root: HTMLElement, name: string, value: string): void {
  if (value === "") {
    root.style.removeProperty(name);
    return;
  }
  root.style.setProperty(name, value);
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
