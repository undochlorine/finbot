import { describe, expect, it } from "vitest";
import { t } from "./i18n";

describe("t", () => {
  it("uses the locale catalog", () => {
    expect(t("ru", "tab.home")).toBe("Главная");
  });

  it("falls back to English for an unknown locale", () => {
    expect(t("", "auth.failed")).toBe("Could not sign in. Open this app from Telegram.");
  });

  it("fills placeholders", () => {
    expect(t("en", "language.set", { language: "English" })).toBe("Language set to English.");
  });
});
