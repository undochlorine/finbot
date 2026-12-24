import { describe, expect, it } from "vitest";
import type { Me } from "./api";
import { planLine } from "./settings";

const trial: Me = {
  locale: "en",
  last_currency: "USD",
  plan: "trial",
  trial_ends_at: "2026-12-31T00:00:00Z",
  discount_percent: null,
  access: "full",
};

describe("planLine", () => {
  it.each([
    {
      name: "trial keeps full access and later free-tier wording",
      me: trial,
      want: "Trial until 2026-12-31. Full access. Later, unpaid accounts will have a limited free tier.",
    },
    {
      name: "free still shows full access until enforcement",
      me: { ...trial, plan: "free" },
      want: "Free. Full access. Later, unpaid accounts will have a limited free tier.",
    },
    {
      name: "paid shows full access",
      me: { ...trial, plan: "paid" },
      want: "Paid. Full access.",
    },
  ])("$name", ({ me, want }) => {
    expect(planLine(me, "en")).toBe(want);
  });

  it("uses the locale catalog", () => {
    expect(planLine(trial, "ru")).toContain("Полный доступ");
  });
});
