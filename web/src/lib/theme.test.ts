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
    expect(createPlatform().theme().bg).toBe("#ffffff");
  });

  it("copies Telegram themeParams into the dark theme", () => {
    vi.stubGlobal("Telegram", {
      WebApp: {
        initData: "signed",
        colorScheme: "dark",
        themeParams: {
          bg_color: "#18222d",
          text_color: "#ffffff",
          hint_color: "#7d8b99",
          link_color: "#6ab3f3",
          button_color: "#2ea6ff",
          button_text_color: "#ffffff",
          secondary_bg_color: "#0f1720",
          header_bg_color: "#18222d",
          section_bg_color: "#1e2c3a",
          subtitle_text_color: "#7d8b99",
          destructive_text_color: "#ef5b5b",
        },
      },
    });
    const theme = createPlatform().theme();
    expect(theme.colorScheme).toBe("dark");
    expect(theme.bg).toBe("#18222d");
    expect(theme.text).toBe("#ffffff");
    expect(theme.button).toBe("#2ea6ff");
    expect(theme.destructive).toBe("#ef5b5b");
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
