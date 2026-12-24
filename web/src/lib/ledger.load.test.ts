import { afterEach, describe, expect, it, vi } from "vitest";
import { loadLedger } from "./ledger";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("loadLedger", () => {
  it("reads banks and totals for the signed-in user", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(init?.headers).toMatchObject({ Authorization: "tma signed" });
      if (path === "/v1/banks") {
        return new Response(
          JSON.stringify({
            banks: [
              {
                id: 1,
                name: "Holiday",
                include_in_total: true,
                balances: [{ currency: "USD", amount_cents: 24000 }],
              },
            ],
          }),
          { status: 200 },
        );
      }
      if (path === "/v1/totals") {
        return new Response(JSON.stringify({ totals: [{ currency: "USD", amount_cents: 24000 }] }), {
          status: 200,
        });
      }
      return new Response(JSON.stringify({ code: "not_found" }), { status: 404 });
    });
    vi.stubGlobal("fetch", fetchMock);

    await expect(loadLedger("signed")).resolves.toEqual({
      banks: [
        {
          id: 1,
          name: "Holiday",
          include_in_total: true,
          balances: [{ currency: "USD", amount_cents: 24000 }],
        },
      ],
      totals: [{ currency: "USD", amount_cents: 24000 }],
    });
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });
});
