import { describe, expect, it } from "vitest";
import { currencyUnit, formatMoney, formatRate, parseMoney } from "./money";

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

describe("parseMoney", () => {
  it.each([
    { in: "10", want: 1000 },
    { in: "10.5", want: 1050 },
    { in: "10.50", want: 1050 },
    { in: "100", want: 10000 },
    { in: "100.5", want: 10050 },
    { in: "100.50", want: 10050 },
    { in: "0", want: 0 },
    { in: "0.00", want: 0 },
    { in: "  8.09  ", want: 809 },
    { in: "-12.50", want: -1250 },
    { in: "+3.2", want: 320 },
  ])("parses $in as $want cents", ({ in: raw, want }) => {
    expect(parseMoney(raw)).toBe(want);
  });

  it.each(["", "  ", "abc", "1.234", "100.", ".50", "1,00", "$100", "100 USD", "-", "1 00"])(
    "rejects %j as an invalid amount",
    (raw) => {
      expect(parseMoney(raw)).toBeNull();
    },
  );

  it("keeps the largest JSON-safe cent amounts chat would also accept", () => {
    expect(parseMoney("90071992547409.91")).toBe(Number.MAX_SAFE_INTEGER);
    expect(parseMoney("-90071992547409.91")).toBe(Number.MIN_SAFE_INTEGER);
  });

  it("rejects amounts whose cents cannot travel as a JSON number without rounding", () => {
    expect(parseMoney("90071992547409.92")).toBeNull();
    expect(parseMoney("92233720368547758.07")).toBeNull();
    expect(parseMoney("-92233720368547758.08")).toBeNull();
  });
});

describe("formatRate", () => {
  it.each([
    { in: "30", want: "30" },
    { in: "0.9343218", want: "0.9343" },
    { in: "1.2", want: "1.2" },
    { in: "n/a", want: "n/a" },
  ])("shows $in as $want", ({ in: label, want }) => {
    expect(formatRate(label)).toBe(want);
  });
});

describe("currencyUnit", () => {
  it.each([
    { code: "USD", want: "$" },
    { code: "EUR", want: "€" },
    { code: "PLN", want: "PLN" },
    { code: "USDT", want: "USDT" },
  ])("names $code as $want", ({ code, want }) => {
    expect(currencyUnit(code)).toBe(want);
  });
});
