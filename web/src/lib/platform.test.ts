import { describe, expect, it, vi } from "vitest";
import { resolveInitData, type Platform } from "./platform";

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
    hideMainButton() {},
    showSettingsButton() {},
    hideSettingsButton() {},
    haptic() {},
    close() {},
  };
}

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
