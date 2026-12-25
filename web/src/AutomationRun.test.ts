import { mount, unmount } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import AutomationRun from "./AutomationRun.svelte";
import DeleteAutomation from "./DeleteAutomation.svelte";
import type { Automation } from "./lib/api";
import type { Platform } from "./lib/platform";

const salary: Automation = {
  id: 4,
  name: "Salary",
  steps: [
    { position: 1, kind: "add", bank_id: 1, currency: "USD", amount_cents: 25000 },
    { position: 2, kind: "fill", bank_id: 2, currency: "USD", amount_cents: 50000 },
  ],
};

const preview = {
  id: 4,
  name: "Salary",
  lines: [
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

const onDone = vi.fn(async () => undefined);

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.replaceChildren();
  onDone.mockClear();
});

describe("AutomationRun", () => {
  it("previews live balances and fill shortfall, then writes only after Yes", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      if (path === "/v1/automations/4/preview") {
        expect(init?.headers).not.toHaveProperty("Idempotency-Key");
        return new Response(JSON.stringify(preview), { status: 200 });
      }
      if (path === "/v1/automations/4/run") {
        expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-run" });
        return new Response(
          JSON.stringify({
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
              {
                kind: "fill",
                bank_name: "Unplanned",
                currency: "USD",
                amount_cents: 3700,
                before_cents: 0,
                after_cents: 3700,
              },
            ],
          }),
          { status: 200 },
        );
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-run" });
    const view = renderRun();

    await vi.waitFor(() => {
      expect(view.target.textContent).toContain('Run "Salary"?');
      expect(view.target.textContent).toContain("Travelling ($240.00) += $250.00");
      expect(view.target.textContent).toContain("Unplanned ($0.00) fill to $500.00 (+= $37.00)");
    });
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual(["/v1/automations/4/preview"]);

    clickNamed(view.target, "Confirm");
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual([
      "/v1/automations/4/preview",
      "/v1/automations/4/run",
    ]);
    unmount(view.instance);
  });

  it("writes nothing when the user says No", async () => {
    const fetchMock = vi.fn(async (path: string) => {
      if (path === "/v1/automations/4/preview") {
        return new Response(JSON.stringify(preview), { status: 200 });
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    const view = renderRun();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain('Run "Salary"?');
    });
    clickNamed(view.target, "Cancel");
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual(["/v1/automations/4/preview"]);
    unmount(view.instance);
  });

  it("writes nothing when a spend currency is missing", async () => {
    const fetchMock = vi.fn(async (path: string) => {
      if (path === "/v1/automations/4/preview") {
        return new Response(
          JSON.stringify({
            id: 4,
            name: "Salary",
            lines: [
              {
                kind: "spend",
                bank_id: 1,
                bank_name: "Travelling",
                missing_bank: false,
                currency: "PLN",
                amount_cents: 2000,
                balance_cents: 0,
              },
            ],
          }),
          { status: 200 },
        );
      }
      if (path === "/v1/automations/4/run") {
        return new Response(JSON.stringify({ code: "currency_not_in_bank" }), { status: 409 });
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-missing" });
    const view = renderRun({
      id: 4,
      name: "Salary",
      steps: [{ position: 1, kind: "spend", bank_id: 1, currency: "PLN", amount_cents: 2000 }],
    });
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain('Run "Salary"?');
    });
    clickNamed(view.target, "Confirm");
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain('"Travelling" has no PLN.');
    });
    expect(view.target.textContent).not.toContain("Ran");
    unmount(view.instance);
  });

  it("writes nothing when the rate is missing", async () => {
    const fetchMock = vi.fn(async (path: string) => {
      if (path === "/v1/automations/4/preview") {
        return new Response(JSON.stringify({ code: "rate_unavailable" }), { status: 503 });
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    const view = renderRun();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("I could not get an exchange rate. Nothing was changed.");
    });
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual(["/v1/automations/4/preview"]);
    unmount(view.instance);
  });

  it("does not POST again when Yes fires during an in-flight write", async () => {
    let release: ((value: Response) => void) | undefined;
    const fetchMock = vi.fn(async (path: string) => {
      if (path === "/v1/automations/4/preview") {
        return new Response(JSON.stringify(preview), { status: 200 });
      }
      if (path === "/v1/automations/4/run") {
        return new Promise<Response>((resolve) => {
          release = resolve;
        });
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-flight" });
    const view = renderRun();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain('Run "Salary"?');
    });
    clickNamed(view.target, "Confirm");
    await vi.waitFor(() => {
      expect(fetchMock.mock.calls.filter((call) => call[0] === "/v1/automations/4/run")).toHaveLength(1);
    });
    clickNamed(view.target, "Confirm");
    expect(view.instance.back()).toBe(true);
    expect(fetchMock.mock.calls.filter((call) => call[0] === "/v1/automations/4/run")).toHaveLength(1);
    release?.(
      new Response(JSON.stringify({ automation: salary, results: [] }), { status: 200 }),
    );
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    unmount(view.instance);
  });
});

describe("DeleteAutomation", () => {
  it("deletes only after confirm and leaves banks", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/automations/4");
      expect(init?.method).toBe("DELETE");
      expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-del" });
      return new Response(null, { status: 204 });
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-del" });
    const onDeleted = vi.fn(async () => undefined);
    const view = renderDelete(onDeleted);
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain('Delete automation "Salary"? Banks will stay.');
    });
    expect(fetchMock).not.toHaveBeenCalled();
    clickNamed(view.target, "Delete");
    await vi.waitFor(() => {
      expect(onDeleted).toHaveBeenCalledTimes(1);
    });
    unmount(view.instance);
  });

  it("does not DELETE again when confirm fires during an in-flight write", async () => {
    let release: ((value: Response) => void) | undefined;
    const fetchMock = vi.fn(
      () =>
        new Promise<Response>((resolve) => {
          release = resolve;
        }),
    );
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-del-flight" });
    const view = renderDelete(async () => undefined);
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Delete automation");
    });
    clickNamed(view.target, "Delete");
    await vi.waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
    clickNamed(view.target, "Delete");
    expect(fetchMock).toHaveBeenCalledTimes(1);
    release?.(new Response(null, { status: 204 }));
    await vi.waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
    unmount(view.instance);
  });
});

function renderRun(automation: Automation = salary): { target: HTMLElement; instance: ReturnType<typeof mount> } {
  const target = document.createElement("div");
  document.body.appendChild(target);
  const instance = mount(AutomationRun, {
    target,
    props: {
      locale: "en",
      initData: "signed",
      automation,
      banks: [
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
      ],
      platform: testPlatform(),
      onDone,
      onDirty: () => undefined,
    },
  });
  return { target, instance };
}

function renderDelete(onDeleted: () => Promise<void>): { target: HTMLElement; instance: ReturnType<typeof mount> } {
  const target = document.createElement("div");
  document.body.appendChild(target);
  const instance = mount(DeleteAutomation, {
    target,
    props: {
      locale: "en",
      initData: "signed",
      automation: salary,
      platform: testPlatform(),
      onDeleted,
    },
  });
  return { target, instance };
}

function clickNamed(target: HTMLElement, label: string) {
  const button = [...target.querySelectorAll("button")].find((item) => item.textContent === label);
  if (button === undefined) {
    throw new Error(`${label} button missing`);
  }
  button.click();
}

function testPlatform(): Platform {
  return {
    ready() {},
    expand() {},
    initData() {
      return "";
    },
    startParam() {
      return "";
    },
    theme() {
      return {
        colorScheme: "dark",
        bg: "",
        text: "",
        hint: "",
        link: "",
        button: "",
        buttonText: "",
        secondary: "",
        header: "",
        section: "",
        subtitle: "",
        destructive: "",
      };
    },
    onThemeChange() {},
    viewportStableHeight() {
      return 800;
    },
    safeArea() {
      return { top: 0, bottom: 0, left: 0, right: 0 };
    },
    applyChrome() {},
    showBackButton() {},
    hideBackButton() {},
    showMainButton() {},
    hideMainButton() {},
    nativeMainButton() {
      return false;
    },
    nativeBackButton() {
      return false;
    },
    enableClosingConfirmation() {},
    disableClosingConfirmation() {},
    showSettingsButton() {},
    hideSettingsButton() {},
    haptic() {},
    close() {},
  };
}
