import { describe, expect, it } from "vitest";
import { currencyChoices, nameTaken, normalizeCurrencyInput, trimBankName } from "./banks";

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

  it("rejects symbols, names, and other crypto", () => {
    expect(normalizeCurrencyInput("$")).toBe("");
    expect(normalizeCurrencyInput("dollar")).toBe("");
    expect(normalizeCurrencyInput("BTC")).toBe("");
    expect(normalizeCurrencyInput("")).toBe("");
  });
});
