import { describe, expect, it } from "vitest";
import type { Automation, Bank, PreviewLine } from "./api";
import {
  acceptAutomationAmount,
  automationBroken,
  automationNameTaken,
  confirmLines,
  recipeLines,
  skipAutomationSpendCurrency,
} from "./automations";

const banks: Bank[] = [
  {
    id: 1,
    name: "Travelling",
    include_in_total: true,
    balances: [{ currency: "USD", amount_cents: 24000 }],
  },
  {
    id: 2,
    name: "Unplanned",
    include_in_total: true,
    balances: [{ currency: "USD", amount_cents: 0 }],
  },
];

const salary: Automation = {
  id: 4,
  name: "Salary",
  steps: [
    { position: 1, kind: "add", bank_id: 1, currency: "USD", amount_cents: 25000 },
    { position: 2, kind: "spend", bank_id: 1, currency: "USD", amount_cents: 2000 },
    { position: 3, kind: "fill", bank_id: 2, currency: "USD", amount_cents: 50000 },
  ],
};

describe("automationBroken", () => {
  it("is true when a step bank is gone", () => {
    expect(automationBroken(salary, [banks[1]])).toBe(true);
  });

  it("is false when every step bank is still present", () => {
    expect(automationBroken(salary, banks)).toBe(false);
  });
});

describe("recipeLines", () => {
  it("prints current bank names in definition order", () => {
    expect(recipeLines(salary, banks, "en")).toEqual([
      "Travelling += $250.00",
      "Travelling -= $20.00",
      "Unplanned fill to $500.00",
    ]);
  });

  it("keeps a deleted bank on the line and marks it missing", () => {
    expect(recipeLines(salary, [banks[1]], "en")).toEqual([
      "missing bank += $250.00",
      "missing bank -= $20.00",
      "Unplanned fill to $500.00",
    ]);
  });
});

describe("confirmLines", () => {
  it("shows live balances and the fill shortfall", () => {
    const lines: PreviewLine[] = [
      {
        kind: "add",
        bank_id: 1,
        bank_name: "Travelling",
        missing_bank: false,
        currency: "USD",
        amount_cents: 25000,
        balance_cents: 24000,
      },
      {
        kind: "spend",
        bank_id: 1,
        bank_name: "Live",
        missing_bank: false,
        currency: "USD",
        amount_cents: 2000,
        balance_cents: 4000,
      },
      {
        kind: "fill",
        bank_id: 2,
        bank_name: "Unplanned",
        missing_bank: false,
        currency: "USD",
        amount_cents: 50000,
        balance_cents: 0,
        shortfall_cents: 3700,
      },
    ];
    expect(confirmLines(lines, "en")).toEqual([
      "Travelling ($240.00) += $250.00",
      "Live ($40.00) -= $20.00",
      "Unplanned ($0.00) fill to $500.00 (+= $37.00)",
    ]);
  });

  it("marks a missing bank on the confirm line", () => {
    expect(
      confirmLines(
        [
          {
            kind: "add",
            bank_id: 9,
            bank_name: "",
            missing_bank: true,
            currency: "USD",
            amount_cents: 25000,
            balance_cents: 0,
          },
        ],
        "en",
      ),
    ).toEqual(["missing bank ($0.00) += $250.00"]);
  });

  it("prints the recipe fill line when the fill bank is missing", () => {
    expect(
      confirmLines(
        [
          {
            kind: "fill",
            bank_id: 9,
            bank_name: "",
            missing_bank: true,
            currency: "USD",
            amount_cents: 50000,
            balance_cents: 0,
          },
        ],
        "en",
      ),
    ).toEqual(["missing bank fill to $500.00"]);
  });
});

describe("automationNameTaken", () => {
  it("treats names as unique per user, case-insensitive", () => {
    expect(automationNameTaken([{ id: 4, name: "Salary" }], "salary")).toBe(true);
    expect(automationNameTaken([{ id: 4, name: "Salary" }], "Travel")).toBe(false);
  });
});

describe("acceptAutomationAmount", () => {
  it.each([
    { kind: "add" as const, raw: "10", want: 1000 },
    { kind: "spend" as const, raw: "0", want: 0 },
    { kind: "fill" as const, raw: "0", want: 0 },
    { kind: "fill" as const, raw: "500", want: 50000 },
  ])("accepts $kind amount $raw as $want cents", ({ kind, raw, want }) => {
    expect(acceptAutomationAmount(kind, raw)).toBe(want);
  });

  it.each([
    { kind: "add" as const, raw: "$100" },
    { kind: "spend" as const, raw: "100 USD" },
    { kind: "add" as const, raw: "-1" },
    { kind: "fill" as const, raw: "-1" },
    { kind: "fill" as const, raw: "1.234" },
  ])("rejects $kind amount $raw", ({ kind, raw }) => {
    expect(acceptAutomationAmount(kind, raw)).toBeNull();
  });
});

describe("skipAutomationSpendCurrency", () => {
  it("skips the currency step when spend has one balance", () => {
    expect(skipAutomationSpendCurrency("spend", [{ currency: "USD" }])).toBe("USD");
  });

  it("keeps the currency step for add and fill", () => {
    expect(skipAutomationSpendCurrency("add", [{ currency: "USD" }])).toBeNull();
    expect(skipAutomationSpendCurrency("fill", [{ currency: "USD" }])).toBeNull();
  });
});
