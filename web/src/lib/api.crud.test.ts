import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, createBank, deleteBank, patchBank } from "./api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("createBank", () => {
  it("posts name, include flag, and currency with an idempotency key", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/banks");
      expect(init?.method).toBe("POST");
      expect(init?.headers).toMatchObject({
        Authorization: "tma signed",
        "Idempotency-Key": "idem-1",
      });
      expect(init?.body).toBe(
        JSON.stringify({ name: "Holiday", include_in_total: true, currency: "UAH" }),
      );
      return new Response(
        JSON.stringify({
          id: 3,
          name: "Holiday",
          include_in_total: true,
          balances: [{ currency: "UAH", amount_cents: 0 }],
        }),
        { status: 201 },
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-1" });

    await expect(
      createBank("signed", { name: "Holiday", include_in_total: true, currency: "UAH" }),
    ).resolves.toEqual({
      id: 3,
      name: "Holiday",
      include_in_total: true,
      balances: [{ currency: "UAH", amount_cents: 0 }],
    });
  });

  it("does not treat a taken name as success", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(JSON.stringify({ code: "bank_name_taken" }), { status: 409 })),
    );
    vi.stubGlobal("crypto", { randomUUID: () => "idem-2" });

    await expect(
      createBank("signed", { name: "Holiday", include_in_total: false, currency: "USD" }),
    ).rejects.toEqual(expect.any(ApiError));
    await expect(
      createBank("signed", { name: "Holiday", include_in_total: false, currency: "USD" }),
    ).rejects.toMatchObject({ status: 409, code: "bank_name_taken" });
  });
});

describe("patchBank", () => {
  it("renames a bank", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/banks/3");
      expect(init?.method).toBe("PATCH");
      expect(init?.body).toBe(JSON.stringify({ name: "Trips" }));
      return new Response(
        JSON.stringify({
          id: 3,
          name: "Trips",
          include_in_total: true,
          balances: [{ currency: "USD", amount_cents: 0 }],
        }),
        { status: 200 },
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-3" });

    await expect(patchBank("signed", 3, { name: "Trips" })).resolves.toMatchObject({ name: "Trips" });
  });

  it("toggles include_in_total", async () => {
    const fetchMock = vi.fn(async (_path: string, init?: RequestInit) => {
      expect(init?.body).toBe(JSON.stringify({ include_in_total: false }));
      return new Response(
        JSON.stringify({
          id: 3,
          name: "Holiday",
          include_in_total: false,
          balances: [{ currency: "USD", amount_cents: 0 }],
        }),
        { status: 200 },
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-4" });

    await expect(patchBank("signed", 3, { include_in_total: false })).resolves.toMatchObject({
      include_in_total: false,
    });
  });
});

describe("deleteBank", () => {
  it("deletes the bank and accepts an empty body", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/banks/3");
      expect(init?.method).toBe("DELETE");
      expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-5" });
      return new Response(null, { status: 204 });
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-5" });

    await expect(deleteBank("signed", 3)).resolves.toBeUndefined();
  });
});
