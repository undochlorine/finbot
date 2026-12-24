import { describe, expect, it } from "vitest";
import type { Bank } from "./api";
import {
  acceptTransferAmount,
  destCurrencyButtons,
  skipDestCurrency,
  skipSourceCurrency,
  transferGate,
} from "./transfer";

const holiday: Bank = {
  id: 1,
  name: "Holiday",
  include_in_total: true,
  balances: [{ currency: "USD", amount_cents: 1000 }],
};

const gifts: Bank = {
  id: 2,
  name: "Gifts",
  include_in_total: true,
  balances: [{ currency: "USD", amount_cents: 400 }],
};

const travelling: Bank = {
  id: 3,
  name: "Travelling",
  include_in_total: true,
  balances: [
    { currency: "USD", amount_cents: 24000 },
    { currency: "PLN", amount_cents: 0 },
  ],
};

describe("transferGate", () => {
  it.each([
    { name: "zero banks", banks: [] as Bank[], want: "empty" },
    { name: "one bank with one currency", banks: [holiday], want: "blocked" },
    { name: "one bank with two currencies", banks: [travelling], want: "solo" },
    { name: "two banks", banks: [holiday, gifts], want: "ready" },
  ])("$name is $want", ({ banks, want }) => {
    expect(transferGate(banks)).toBe(want);
  });
});

describe("skipSourceCurrency", () => {
  it("skips when the source bank has one balance", () => {
    expect(skipSourceCurrency(holiday.balances)).toBe("USD");
  });

  it("keeps the source-currency step when the bank has several balances", () => {
    expect(skipSourceCurrency(travelling.balances)).toBeNull();
  });
});

describe("skipDestCurrency", () => {
  it("skips dest currency when the other bank has only the source currency", () => {
    expect(skipDestCurrency(holiday.id, gifts, "USD")).toBe("USD");
  });

  it("keeps dest currency when the other bank has a different only balance", () => {
    expect(
      skipDestCurrency(holiday.id, { ...gifts, balances: [{ currency: "EUR", amount_cents: 0 }] }, "USD"),
    ).toBeNull();
  });

  it("skips dest currency inside one bank when only one other currency exists", () => {
    expect(skipDestCurrency(travelling.id, travelling, "USD")).toBe("PLN");
  });

  it("keeps dest currency inside one bank when several other currencies exist", () => {
    expect(
      skipDestCurrency(
        travelling.id,
        {
          ...travelling,
          balances: [
            { currency: "USD", amount_cents: 0 },
            { currency: "PLN", amount_cents: 0 },
            { currency: "EUR", amount_cents: 0 },
          ],
        },
        "USD",
      ),
    ).toBeNull();
  });
});

describe("destCurrencyButtons", () => {
  it("offers dest balances plus the source code, then the picker", () => {
    expect(
      destCurrencyButtons(
        [{ currency: "EUR", amount_cents: 0 }],
        "USD",
        "USD",
        false,
      ),
    ).toEqual({ existing: ["USD", "EUR"], picker: ["USDT"] });
  });

  it("hides the source currency when converting inside one bank", () => {
    expect(destCurrencyButtons(travelling.balances, "USD", "USD", true)).toEqual({
      existing: ["PLN"],
      picker: ["EUR", "USDT"],
    });
  });

  it("keeps last_currency on the picker when it is outside the shown codes", () => {
    expect(destCurrencyButtons(holiday.balances, "USD", "UAH", false)).toEqual({
      existing: ["USD"],
      picker: ["EUR", "USDT", "UAH"],
    });
  });
});

describe("acceptTransferAmount", () => {
  it.each([
    { raw: "10", want: 1000 },
    { raw: "10.5", want: 1050 },
    { raw: "10.50", want: 1050 },
  ])("accepts $raw as $want cents", ({ raw, want }) => {
    expect(acceptTransferAmount(raw)).toBe(want);
  });

  it.each(["0", "-1", "$100", "100 USD", "1.234", "abc", ""])("rejects %s", (raw) => {
    expect(acceptTransferAmount(raw)).toBeNull();
  });
});
