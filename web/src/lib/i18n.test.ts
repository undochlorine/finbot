import { describe, expect, it } from "vitest";
import { en } from "../locales/en";
import { md } from "../locales/md";
import { ru } from "../locales/ru";
import { uk } from "../locales/uk";
import { catalog, t } from "./i18n";

const lockedKeys = [
  "tab.home",
  "tab.banks",
  "tab.automations",
  "tab.settings",
  "auth.failed",
  "language.ask",
  "language.en",
  "language.ru",
  "language.uk",
  "language.md",
  "language.set",
  "common.yes",
  "common.no",
  "common.cancel",
  "common.confirm",
  "common.back",
  "common.error",
  "currency.ask",
  "currency.invalid",
  "amount.invalid",
  "home.total",
  "banks.empty",
  "banks.create",
  "bank.header_included",
  "bank.header_excluded",
  "bank.add",
  "bank.spend",
  "bank.set",
  "bank.transfer",
  "bank.rename",
  "bank.toggle",
  "bank.delete",
  "bank.create_name",
  "bank.create_include",
  "bank.name_empty",
  "bank.name_taken",
  "bank.created_included",
  "bank.created_excluded",
  "bank.rename_ask",
  "bank.renamed",
  "bank.toggled_included",
  "bank.toggled_excluded",
  "bank.delete_confirm",
  "bank.deleted",
  "bank.delete_cancelled",
  "bank.not_found",
  "add.currency",
  "spend.currency",
  "set.currency",
  "add.amount",
  "spend.amount",
  "set.amount",
  "add.done",
  "spend.done",
  "set.done",
  "currency.missing",
  "transfer.empty",
  "transfer.need_currency_or_bank",
  "transfer.from",
  "transfer.to",
  "transfer.source_currency",
  "transfer.dest_currency",
  "transfer.amount",
  "transfer.same_bank_currency",
  "transfer.choose_currency",
  "transfer.confirm",
  "transfer.confirm_convert",
  "transfer.done",
  "transfer.done_fx",
  "transfer.converted",
  "transfer.cancelled",
  "transfer.rate_unavailable",
  "transfer.amount_too_small",
  "transfer.quote_moved",
  "transfer.banks_changed",
  "automations.empty",
  "automations.create",
  "automation.name_ask",
  "automation.name_empty",
  "automation.name_taken",
  "automation.not_applied",
  "automation.need_step",
  "automation.add",
  "automation.spend",
  "automation.fill",
  "automation.finish",
  "automation.fill_currency",
  "automation.fill_amount",
  "automation.line_add",
  "automation.line_spend",
  "automation.line_fill",
  "automation.missing_bank",
  "automation.created",
  "automation.reset",
  "automation.reset_done",
  "automation.delete_confirm",
  "automation.deleted",
  "automation.delete_cancelled",
  "automation.run",
  "automation.run_confirm",
  "automation.confirm_add",
  "automation.confirm_spend",
  "automation.confirm_fill",
  "automation.ran",
  "automation.result_line",
  "automation.run_cancelled",
  "automation.out_of_date",
  "automation.not_found",
  "settings.language",
  "settings.feedback",
  "settings.help",
  "settings.plan",
  "settings.plan_trial",
  "settings.plan_full",
  "settings.plan_free",
  "paywall.extra",
  "feedback.ask",
  "feedback.send",
  "feedback.thanks",
  "feedback.unavailable",
  "help.body",
] as const;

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

describe("catalogs", () => {
  it("keeps locked 4.23.1 keys in every locale", () => {
    const english = Object.keys(en).sort();
    expect(Object.keys(ru).sort()).toEqual(english);
    expect(Object.keys(uk).sort()).toEqual(english);
    expect(Object.keys(md).sort()).toEqual(english);
    for (const key of lockedKeys) {
      expect(en[key]).toBeTruthy();
      expect(catalog("ru")[key]).toBeTruthy();
      expect(catalog("uk")[key]).toBeTruthy();
      expect(catalog("md")[key]).toBeTruthy();
    }
  });

  it("uses the locked quote-moved and toggle English", () => {
    expect(t("en", "transfer.quote_moved")).toBe("The exchange rate changed. Check the new amounts.");
    expect(t("en", "bank.toggle")).toBe("Count in total");
    expect(t("en", "paywall.extra")).toBe("Extra banks need a paid plan.");
    expect(t("en", "settings.plan_full")).toBe("Full access.");
  });
});
