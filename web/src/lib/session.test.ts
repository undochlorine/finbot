import { afterEach, describe, expect, it, vi } from "vitest";
import type { Platform } from "./platform";
import { boot, chooseLocale } from "./session";

function stubPlatform(initData: string): Platform {
  return {
    ready() {},
    expand() {},
    initData: () => initData,
    startParam: () => "promo",
    theme: () => ({
      colorScheme: "dark",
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
    }),
    onThemeChange() {},
    viewportStableHeight: () => 800,
    safeArea: () => ({ top: 0, bottom: 0, left: 0, right: 0 }),
    applyChrome() {},
    showBackButton() {},
    hideBackButton() {},
    showMainButton() {},
    hideMainButton() {},
    nativeMainButton: () => false,
    nativeBackButton: () => false,
    enableClosingConfirmation() {},
    disableClosingConfirmation() {},
    showSettingsButton() {},
    hideSettingsButton() {},
    haptic() {},
    close() {},
  };
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("boot", () => {
  it("returns auth_error when initData is missing", async () => {
    const session = await boot(stubPlatform(""), false);
    expect(session).toEqual({ kind: "auth_error" });
  });

  it("returns auth_error when /v1/me is unauthorized", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(JSON.stringify({ code: "unauthorized" }), { status: 401 })),
    );
    const session = await boot(stubPlatform("signed"), false);
    expect(session).toEqual({ kind: "auth_error" });
  });

  it("opens the language gate when locale is empty", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        new Response(
          JSON.stringify({
            locale: "",
            last_currency: "USD",
            plan: "trial",
            trial_ends_at: "2026-12-31T00:00:00Z",
            discount_percent: null,
            access: "full",
          }),
          { status: 200 },
        ),
      ),
    );
    const session = await boot(stubPlatform("signed"), false);
    expect(session).toEqual({ kind: "language", initData: "signed" });
  });

  it("opens tabs when locale is known and still reads start_param", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/me");
      expect(init?.headers).toMatchObject({ Authorization: "tma signed" });
      return new Response(
        JSON.stringify({
          locale: "uk",
          last_currency: "USD",
          plan: "trial",
          trial_ends_at: "2026-12-31T00:00:00Z",
          discount_percent: null,
          access: "full",
        }),
        { status: 200 },
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    const session = await boot(stubPlatform("signed"), false);
    expect(session.kind).toBe("ready");
    if (session.kind === "ready") {
      expect(session.locale).toBe("uk");
      expect(session.startParam).toBe("promo");
    }
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
});

describe("chooseLocale", () => {
  it("writes locale through the API", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      if (path === "/v1/me/locale") {
        expect(init?.method).toBe("PATCH");
        expect(init?.headers).toMatchObject({
          Authorization: "tma signed",
          "Idempotency-Key": expect.any(String),
        });
        expect(init?.body).toBe(JSON.stringify({ locale: "ru" }));
        return new Response(JSON.stringify({ locale: "ru" }), { status: 200 });
      }
      return new Response(
        JSON.stringify({
          locale: "ru",
          last_currency: "USD",
          plan: "trial",
          trial_ends_at: "2026-12-31T00:00:00Z",
          discount_percent: null,
          access: "full",
        }),
        { status: 200 },
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-1" });
    const session = await chooseLocale("signed", "ru", "", "idem-1");
    expect(session.kind).toBe("ready");
    if (session.kind === "ready") {
      expect(session.locale).toBe("ru");
    }
  });
});
