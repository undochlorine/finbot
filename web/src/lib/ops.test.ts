import { describe, expect, it } from "vitest";
import { acceptAmount, skipSpendCurrency, successBalance } from "./ops";

describe("acceptAmount", () => {
  it.each([
    { flow: "add" as const, raw: "10", want: 1000 },
    { flow: "add" as const, raw: "10.5", want: 1050 },
    { flow: "add" as const, raw: "10.50", want: 1050 },
    { flow: "spend" as const, raw: "0", want: 0 },
    { flow: "set" as const, raw: "0", want: 0 },
    { flow: "set" as const, raw: "-12.50", want: -1250 },
  ])("accepts $flow amount $raw as $want cents", ({ flow, raw, want }) => {
    expect(acceptAmount(flow, raw)).toBe(want);
  });

  it.each([
    { flow: "add" as const, raw: "$100" },
    { flow: "add" as const, raw: "100 USD" },
    { flow: "spend" as const, raw: "$100" },
    { flow: "add" as const, raw: "-1" },
    { flow: "spend" as const, raw: "-1" },
    { flow: "add" as const, raw: "1.234" },
    { flow: "set" as const, raw: "abc" },
  ])("rejects $flow amount $raw", ({ flow, raw }) => {
    expect(acceptAmount(flow, raw)).toBeNull();
  });
});

describe("successBalance", () => {
  it("returns only the currency that changed", () => {
    expect(
      successBalance(
        {
          id: 1,
          name: "Travelling",
          include_in_total: true,
          balances: [
            { currency: "USD", amount_cents: 24000 },
            { currency: "USDT", amount_cents: 60000 },
          ],
        },
        "USD",
      ),
    ).toBe("$240.00");
  });
});

describe("skipSpendCurrency", () => {
  it("skips the currency step when the bank has one balance", () => {
    expect(skipSpendCurrency([{ currency: "USD", amount_cents: 0 }])).toBe("USD");
  });

  it("keeps the currency step when the bank has several balances", () => {
    expect(
      skipSpendCurrency([
        { currency: "USD", amount_cents: 0 },
        { currency: "EUR", amount_cents: 0 },
      ]),
    ).toBeNull();
  });
});
