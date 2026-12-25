import { describe, expect, it, vi } from "vitest";
import { createPlatform, resolveInitData, type Platform } from "./platform";

function stubPlatform(initData: string): Platform {
  return {
    ready() {},
    expand() {},
    initData: () => initData,
    startParam: () => "",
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

describe("createPlatform", () => {
  it("uses browser chrome when Telegram is present without initData", () => {
    vi.stubGlobal("Telegram", { WebApp: { initData: "", platform: "unknown" } });
    expect(createPlatform().nativeMainButton()).toBe(false);
    expect(createPlatform().nativeBackButton()).toBe(false);
    vi.unstubAllGlobals();
  });

  it("reads start_param from signed initData", () => {
    vi.stubGlobal("Telegram", {
      WebApp: {
        initData: "auth_date=1&start_param=promo&hash=abc",
        initDataUnsafe: { start_param: "forged" },
      },
    });
    expect(createPlatform().startParam()).toBe("promo");
    vi.unstubAllGlobals();
  });
});

describe("resolveInitData", () => {
  it("uses Telegram initData when present", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    await expect(resolveInitData(stubPlatform("live"), true)).resolves.toBe("live");
    expect(fetchMock).not.toHaveBeenCalled();
    vi.unstubAllGlobals();
  });

  it("does not mock initData outside development", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    await expect(resolveInitData(stubPlatform(""), false)).resolves.toBe("");
    expect(fetchMock).not.toHaveBeenCalled();
    vi.unstubAllGlobals();
  });

  it("loads mock initData in development", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(JSON.stringify({ initData: "mock" }), { status: 200 })),
    );
    await expect(resolveInitData(stubPlatform(""), true)).resolves.toBe("mock");
    vi.unstubAllGlobals();
  });
});
