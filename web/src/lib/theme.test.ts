import { afterEach, describe, expect, it, vi } from "vitest";
import { applyTheme, createPlatform } from "./platform";

afterEach(() => {
  vi.unstubAllGlobals();
  document.documentElement.removeAttribute("data-theme");
  document.documentElement.removeAttribute("style");
});

describe("theme", () => {
  it("defaults to dark when Telegram does not report a color scheme", () => {
    vi.stubGlobal("Telegram", { WebApp: { initData: "signed", themeParams: {} } });
    expect(createPlatform().theme().colorScheme).toBe("dark");
  });

  it("stays dark even when Telegram reports light", () => {
    vi.stubGlobal("Telegram", {
      WebApp: { initData: "signed", colorScheme: "light", themeParams: { bg_color: "#ffffff" } },
    });
    expect(createPlatform().theme().colorScheme).toBe("dark");
    expect(createPlatform().theme().bg).toBe("");
  });

  it("defaults the browser preview to dark", () => {
    vi.stubGlobal("Telegram", undefined);
    expect(createPlatform().theme().colorScheme).toBe("dark");
  });

  it("always applies the dark color scheme", () => {
    applyTheme({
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
    });
    const root = document.documentElement;
    expect(root.dataset.theme).toBe("dark");
    expect(root.style.colorScheme).toBe("dark");
  });
});
