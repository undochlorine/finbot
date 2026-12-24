import { afterEach, describe, expect, it, vi } from "vitest";
import { addMoney, setMoney, spendMoney } from "./api";

afterEach(() => {
  vi.unstubAllGlobals();
});

const bank = {
  id: 7,
  name: "Travelling",
  include_in_total: true,
  balances: [{ currency: "USD", amount_cents: 1100 }],
};

describe("addMoney", () => {
  it("posts cents and a new idempotency key", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/banks/7/add");
      expect(init?.method).toBe("POST");
      expect(init?.headers).toMatchObject({
        Authorization: "tma signed",
        "Idempotency-Key": "idem-add",
      });
      expect(init?.body).toBe(JSON.stringify({ currency: "USD", amount_cents: 100 }));
      return new Response(JSON.stringify(bank), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-add" });

    await expect(addMoney("signed", 7, { currency: "USD", amount_cents: 100 })).resolves.toEqual(bank);
  });
});

describe("spendMoney", () => {
  it("posts to spend with integer cents", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/banks/7/spend");
      expect(init?.body).toBe(JSON.stringify({ currency: "USD", amount_cents: 50 }));
      expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-spend" });
      return new Response(
        JSON.stringify({ ...bank, balances: [{ currency: "USD", amount_cents: 1050 }] }),
        { status: 200 },
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-spend" });

    await expect(spendMoney("signed", 7, { currency: "USD", amount_cents: 50 })).resolves.toMatchObject({
      balances: [{ currency: "USD", amount_cents: 1050 }],
    });
  });
});

describe("setMoney", () => {
  it("posts to set, including a negative amount", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/banks/7/set");
      expect(init?.body).toBe(JSON.stringify({ currency: "PLN", amount_cents: -250 }));
      expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-set" });
      return new Response(
        JSON.stringify({
          ...bank,
          balances: [
            { currency: "USD", amount_cents: 1100 },
            { currency: "PLN", amount_cents: -250 },
          ],
        }),
        { status: 200 },
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-set" });

    await expect(setMoney("signed", 7, { currency: "PLN", amount_cents: -250 })).resolves.toMatchObject({
      balances: [
        { currency: "USD", amount_cents: 1100 },
        { currency: "PLN", amount_cents: -250 },
      ],
    });
  });
});
