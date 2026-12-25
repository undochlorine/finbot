import { describe, expect, it } from "vitest";
import { bankLines, displayTotals } from "./ledger";

describe("displayTotals", () => {
  it("shows $0.00 when no included banks contribute a total", () => {
    expect(displayTotals([])).toEqual([{ currency: "USD", amount_cents: 0 }]);
  });

  it("keeps grouped totals in rank order without converting", () => {
    expect(
      displayTotals([
        { currency: "UAH", amount_cents: 2000 },
        { currency: "USD", amount_cents: 1000 },
        { currency: "EUR", amount_cents: 500 },
      ]),
    ).toEqual([
      { currency: "USD", amount_cents: 1000 },
      { currency: "EUR", amount_cents: 500 },
      { currency: "UAH", amount_cents: 2000 },
    ]);
  });
});

describe("bankLines", () => {
  it("lists every currency on a bank, including zeros, in rank order", () => {
    expect(
      bankLines({
        id: 1,
        name: "Holiday",
        include_in_total: true,
        balances: [
          { currency: "USDT", amount_cents: 0 },
          { currency: "USD", amount_cents: 24000 },
        ],
      }),
    ).toEqual(["$240.00", "0.00 USDT"]);
  });
});
