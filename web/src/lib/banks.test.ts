import { describe, expect, it } from "vitest";
import {
  addCurrencyButtons,
  currencyChoices,
  nameTaken,
  normalizeCurrencyInput,
  spendCurrencyButtons,
  trimBankName,
} from "./banks";

const banks = [
  { id: 1, name: "Travelling" },
  { id: 2, name: "Gifts" },
];

describe("trimBankName", () => {
  it("trims spaces and rejects an empty name", () => {
    expect(trimBankName("  Holiday Fund  ")).toBe("Holiday Fund");
    expect(trimBankName("   ")).toBe("");
  });
});

describe("nameTaken", () => {
  it("treats names as unique per user, case-insensitive", () => {
    expect(nameTaken(banks, "travelling")).toBe(true);
    expect(nameTaken(banks, "Holiday")).toBe(false);
  });

  it("allows recasing the same bank", () => {
    expect(nameTaken(banks, "TRAVELLING", 1)).toBe(false);
    expect(nameTaken(banks, "gifts", 1)).toBe(true);
  });
});

describe("currencyChoices", () => {
  it("offers euro, dollar, and USDT", () => {
    expect(currencyChoices("USD")).toEqual(["EUR", "USD", "USDT"]);
    expect(currencyChoices("EUR")).toEqual(["EUR", "USD", "USDT"]);
  });

  it("adds last_currency when it is outside those three", () => {
    expect(currencyChoices("uah")).toEqual(["EUR", "USD", "USDT", "UAH"]);
  });
});

describe("normalizeCurrencyInput", () => {
  it("accepts a typed ISO code or USDT", () => {
    expect(normalizeCurrencyInput(" uah ")).toBe("UAH");
    expect(normalizeCurrencyInput("usdt")).toBe("USDT");
  });

  it("accepts a ParseISO-only code so the API stays the authority", () => {
    expect(normalizeCurrencyInput("xxx")).toBe("XXX");
    expect(normalizeCurrencyInput("CNH")).toBe("CNH");
  });

  it("rejects symbols and names", () => {
    expect(normalizeCurrencyInput("$")).toBe("");
    expect(normalizeCurrencyInput("dollar")).toBe("");
    expect(normalizeCurrencyInput("")).toBe("");
  });
});

describe("addCurrencyButtons", () => {
  it("shows bank balances first, then the picker minus codes already shown", () => {
    expect(
      addCurrencyButtons(
        [
          { currency: "UAH", amount_cents: 100 },
          { currency: "USD", amount_cents: 0 },
        ],
        "UAH",
      ),
    ).toEqual({ existing: ["USD", "UAH"], picker: ["EUR", "USDT"] });
  });

  it("keeps last_currency on the picker when the bank does not already have it", () => {
    expect(addCurrencyButtons([{ currency: "USD", amount_cents: 0 }], "PLN")).toEqual({
      existing: ["USD"],
      picker: ["EUR", "USDT", "PLN"],
    });
  });

  it("still offers the currency step when the bank has one balance", () => {
    expect(addCurrencyButtons([{ currency: "USD", amount_cents: 0 }], "USD")).toEqual({
      existing: ["USD"],
      picker: ["EUR", "USDT"],
    });
  });
});

describe("spendCurrencyButtons", () => {
  it("offers only currencies already on the bank", () => {
    expect(
      spendCurrencyButtons([
        { currency: "USDT", amount_cents: 0 },
        { currency: "EUR", amount_cents: 200 },
      ]),
    ).toEqual(["EUR", "USDT"]);
  });
});
