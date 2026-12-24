import { afterEach, describe, expect, it, vi } from "vitest";
import {
  createAutomation,
  deleteAutomation,
  getAutomation,
  getAutomations,
  previewAutomation,
  resetAutomation,
  runAutomation,
} from "./api";

afterEach(() => {
  vi.unstubAllGlobals();
});

const salary = {
  id: 4,
  name: "Salary",
  steps: [
    { position: 1, kind: "add", bank_id: 1, currency: "USD", amount_cents: 25000 },
    { position: 2, kind: "fill", bank_id: 2, currency: "USD", amount_cents: 50000 },
  ],
};

describe("getAutomations", () => {
  it("lists automations for the signed user", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/automations");
      expect(init?.method).toBe("GET");
      expect(init?.headers).toMatchObject({ Authorization: "tma signed" });
      expect(init?.headers).not.toHaveProperty("Idempotency-Key");
      return new Response(JSON.stringify({ automations: [salary] }), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);

    await expect(getAutomations("signed")).resolves.toEqual([salary]);
  });
});

describe("getAutomation", () => {
  it("loads one automation by id", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/automations/4");
      expect(init?.method).toBe("GET");
      return new Response(JSON.stringify(salary), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);

    await expect(getAutomation("signed", 4)).resolves.toEqual(salary);
  });
});

describe("createAutomation", () => {
  it("posts the name and steps with an idempotency key", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/automations");
      expect(init?.method).toBe("POST");
      expect(init?.headers).toMatchObject({
        Authorization: "tma signed",
        "Idempotency-Key": "idem-create",
      });
      expect(init?.body).toBe(
        JSON.stringify({
          name: "Salary",
          steps: [{ kind: "add", bank_id: 1, currency: "USD", amount_cents: 25000 }],
        }),
      );
      return new Response(JSON.stringify(salary), { status: 201 });
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-create" });

    await expect(
      createAutomation("signed", {
        name: "Salary",
        steps: [{ kind: "add", bank_id: 1, currency: "USD", amount_cents: 25000 }],
      }),
    ).resolves.toEqual(salary);
  });
});

describe("resetAutomation", () => {
  it("posts replacement steps with an idempotency key", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/automations/4/reset");
      expect(init?.method).toBe("POST");
      expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-reset" });
      expect(init?.body).toBe(
        JSON.stringify({
          steps: [{ kind: "spend", bank_id: 1, currency: "USD", amount_cents: 2000 }],
        }),
      );
      return new Response(JSON.stringify(salary), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-reset" });

    await expect(
      resetAutomation("signed", 4, [{ kind: "spend", bank_id: 1, currency: "USD", amount_cents: 2000 }]),
    ).resolves.toEqual(salary);
  });
});

describe("deleteAutomation", () => {
  it("deletes the automation with an idempotency key", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/automations/4");
      expect(init?.method).toBe("DELETE");
      expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-del" });
      return new Response(null, { status: 204 });
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-del" });

    await expect(deleteAutomation("signed", 4)).resolves.toBeUndefined();
  });
});

describe("previewAutomation", () => {
  it("posts a preview without an idempotency key", async () => {
    const preview = {
      id: 4,
      name: "Salary",
      lines: [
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
      ],
    };
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/automations/4/preview");
      expect(init?.method).toBe("POST");
      expect(init?.headers).not.toHaveProperty("Idempotency-Key");
      return new Response(JSON.stringify(preview), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);

    await expect(previewAutomation("signed", 4)).resolves.toEqual(preview);
  });
});

describe("runAutomation", () => {
  it("posts a run with an idempotency key", async () => {
    const result = {
      automation: salary,
      results: [
        {
          kind: "add",
          bank_name: "Travelling",
          currency: "USD",
          amount_cents: 25000,
          before_cents: 24000,
          after_cents: 49000,
        },
      ],
    };
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/automations/4/run");
      expect(init?.method).toBe("POST");
      expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-run" });
      return new Response(JSON.stringify(result), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-run" });

    await expect(runAutomation("signed", 4)).resolves.toEqual(result);
  });
});
