import { afterEach, describe, expect, it, vi } from "vitest";
import { SubmitKey, submitFingerprint } from "./idempotency";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("SubmitKey", () => {
  it("reuses the key until the submit succeeds or the payload changes", () => {
    let n = 0;
    vi.stubGlobal("crypto", {
      randomUUID: () => {
        n += 1;
        return `idem-${n}`;
      },
    });
    const key = new SubmitKey();
    const first = submitFingerprint({ amount: 100 });
    expect(key.take(first)).toBe("idem-1");
    expect(key.take(first)).toBe("idem-1");
    expect(key.take(submitFingerprint({ amount: 200 }))).toBe("idem-2");
    key.succeed();
    expect(key.take(first)).toBe("idem-3");
  });
});
