import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, quoteTransfer, transferMoney } from "./api";

afterEach(() => {
  vi.unstubAllGlobals();
});

const quoteInput = {
  from_bank_id: 1,
  from_currency: "USD",
  to_bank_id: 1,
  to_currency: "UAH",
  amount_cents: 1000,
};

describe("quoteTransfer", () => {
  it("posts a quote without an idempotency key", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/transfers/quote");
      expect(init?.method).toBe("POST");
      expect(init?.headers).toMatchObject({ Authorization: "tma signed" });
      expect(init?.headers).not.toHaveProperty("Idempotency-Key");
      expect(init?.body).toBe(JSON.stringify(quoteInput));
      return new Response(JSON.stringify({ dest_cents: 40000, rate_label: "40" }), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);

    await expect(quoteTransfer("signed", quoteInput)).resolves.toEqual({
      dest_cents: 40000,
      rate_label: "40",
    });
  });
});

describe("transferMoney", () => {
  it("posts a same-currency transfer with a new idempotency key", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/transfers");
      expect(init?.method).toBe("POST");
      expect(init?.headers).toMatchObject({
        Authorization: "tma signed",
        "Idempotency-Key": "idem-xfer",
      });
      expect(init?.body).toBe(
        JSON.stringify({
          from_bank_id: 1,
          from_currency: "USD",
          to_bank_id: 2,
          to_currency: "USD",
          amount_cents: 300,
        }),
      );
      return new Response(
        JSON.stringify({
          from: { id: 1, name: "From", include_in_total: true, balances: [{ currency: "USD", amount_cents: 500 }] },
          to: { id: 2, name: "To", include_in_total: true, balances: [{ currency: "USD", amount_cents: 300 }] },
        }),
        { status: 200 },
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-xfer" });

    await expect(
      transferMoney("signed", {
        from_bank_id: 1,
        from_currency: "USD",
        to_bank_id: 2,
        to_currency: "USD",
        amount_cents: 300,
      }),
    ).resolves.toMatchObject({
      from: { balances: [{ currency: "USD", amount_cents: 500 }] },
      to: { balances: [{ currency: "USD", amount_cents: 300 }] },
    });
  });

  it("sends confirmed_dest_cents on an FX confirm", async () => {
    const fetchMock = vi.fn(async (_path: string, init?: RequestInit) => {
      expect(init?.body).toBe(
        JSON.stringify({
          from_bank_id: 1,
          from_currency: "USD",
          to_bank_id: 2,
          to_currency: "UAH",
          amount_cents: 1000,
          confirmed_dest_cents: 30000,
        }),
      );
      return new Response(
        JSON.stringify({
          from: { id: 1, name: "A", include_in_total: true, balances: [{ currency: "USD", amount_cents: 0 }] },
          to: { id: 2, name: "B", include_in_total: true, balances: [{ currency: "UAH", amount_cents: 30000 }] },
        }),
        { status: 200 },
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-fx" });

    await expect(
      transferMoney("signed", {
        from_bank_id: 1,
        from_currency: "USD",
        to_bank_id: 2,
        to_currency: "UAH",
        amount_cents: 1000,
        confirmed_dest_cents: 30000,
      }),
    ).resolves.toMatchObject({ to: { balances: [{ amount_cents: 30000 }] } });
  });

  it("exposes dest cents and rate when the quote moved", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(
        async () =>
          new Response(JSON.stringify({ code: "quote_moved", dest_cents: 31000, rate_label: "31" }), {
            status: 409,
          }),
      ),
    );
    vi.stubGlobal("crypto", { randomUUID: () => "idem-moved" });

    await expect(
      transferMoney("signed", {
        from_bank_id: 1,
        from_currency: "USD",
        to_bank_id: 2,
        to_currency: "UAH",
        amount_cents: 1000,
        confirmed_dest_cents: 30000,
      }),
    ).rejects.toMatchObject({
      status: 409,
      code: "quote_moved",
      destCents: 31000,
      rateLabel: "31",
    });
    await expect(
      transferMoney("signed", {
        from_bank_id: 1,
        from_currency: "USD",
        to_bank_id: 2,
        to_currency: "UAH",
        amount_cents: 1000,
        confirmed_dest_cents: 30000,
      }),
    ).rejects.toBeInstanceOf(ApiError);
  });
});
