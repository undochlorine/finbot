import { getMe, patchLocale, type Me } from "./api";
import { knownLocale, type Locale } from "./locale";
import { resolveInitData, type Platform } from "./platform";

export type Session =
  | { kind: "auth_error" }
  | { kind: "language"; initData: string }
  | { kind: "ready"; initData: string; me: Me; locale: Locale; startParam: string };

export async function boot(platform: Platform, dev: boolean): Promise<Session> {
  platform.ready();
  platform.expand();
  platform.applyChrome();
  platform.hideMainButton();
  platform.hideBackButton();
  platform.hideSettingsButton();
  platform.onThemeChange(() => {
    platform.applyChrome();
  });

  const startParam = platform.startParam();

  const initData = await resolveInitData(platform, dev);
  if (initData === "") {
    return { kind: "auth_error" };
  }
  try {
    const me = await getMe(initData);
    if (!knownLocale(me.locale)) {
      return { kind: "language", initData };
    }
    return { kind: "ready", initData, me, locale: me.locale, startParam };
  } catch {
    return { kind: "auth_error" };
  }
}

export async function chooseLocale(
  initData: string,
  locale: Locale,
  startParam: string,
  idempotencyKey: string,
): Promise<Session> {
  await patchLocale(initData, locale, idempotencyKey);
  const me = await getMe(initData);
  if (!knownLocale(me.locale)) {
    return { kind: "language", initData };
  }
  return { kind: "ready", initData, me, locale: me.locale, startParam };
}
