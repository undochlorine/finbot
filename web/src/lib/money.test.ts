import { describe, expect, it } from "vitest";
import { formatMoney } from "./money";

describe("formatMoney", () => {
  it.each([
    { cents: 1000, code: "USD", want: "$10.00" },
    { cents: -1000, code: "USD", want: "-$10.00" },
    { cents: 0, code: "USD", want: "$0.00" },
    { cents: 1, code: "USD", want: "$0.01" },
    { cents: 1000, code: "usd", want: "$10.00" },
    { cents: 1000, code: "EUR", want: "€10.00" },
    { cents: -1000, code: "EUR", want: "-€10.00" },
    { cents: 0, code: "EUR", want: "€0.00" },
    { cents: 1000, code: "eur", want: "€10.00" },
    { cents: 1000, code: "UAH", want: "10.00 UAH" },
    { cents: -1000, code: "UAH", want: "-10.00 UAH" },
    { cents: 1000, code: "USDT", want: "10.00 USDT" },
    { cents: 1000, code: "JPY", want: "10.00 JPY" },
  ])("formats $cents $code as $want", ({ cents, code, want }) => {
    expect(formatMoney(cents, code)).toBe(want);
  });
});
