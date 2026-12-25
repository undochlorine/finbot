import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, sendFeedback } from "./api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("sendFeedback", () => {
  it("posts the body with an idempotency key", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/feedback");
      expect(init?.method).toBe("POST");
      expect(init?.headers).toMatchObject({
        Authorization: "tma signed",
        "Idempotency-Key": "idem-fb",
      });
      expect(init?.body).toBe(JSON.stringify({ body: "please add history" }));
      return new Response(JSON.stringify({ status: "sent" }), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);

    await expect(sendFeedback("signed", "please add history", "idem-fb")).resolves.toBeUndefined();
  });

  it("surfaces unavailable when the admin id is unset", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(JSON.stringify({ code: "feedback_unavailable" }), { status: 503 })),
    );
    await expect(sendFeedback("signed", "hello", "idem-fb-off")).rejects.toMatchObject({
      status: 503,
      code: "feedback_unavailable",
    });
    await expect(sendFeedback("signed", "hello", "idem-fb-off")).rejects.toEqual(expect.any(ApiError));
  });
});
