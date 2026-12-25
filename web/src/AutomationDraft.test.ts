import { mount, unmount } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import AutomationDraft from "./AutomationDraft.svelte";
import type { Automation, Bank } from "./lib/api";
import type { Platform } from "./lib/platform";

const travelling: Bank = {
  id: 1,
  name: "Travelling",
  include_in_total: true,
  balances: [{ currency: "USD", amount_cents: 24000 }],
};

const gifts: Bank = {
  id: 2,
  name: "Gifts",
  include_in_total: true,
  balances: [
    { currency: "USD", amount_cents: 1000 },
    { currency: "EUR", amount_cents: 0 },
  ],
};

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.replaceChildren();
});

describe("AutomationDraft create", () => {
  it("points at create bank when there are no banks", async () => {
    const onCreateBank = vi.fn();
    const view = renderDraft({ banks: [], onCreateBank });
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("You have no banks yet.");
    });
    clickNamed(view.target, "Create bank");
    expect(onCreateBank).toHaveBeenCalledTimes(1);
    unmount(view.instance);
  });

  it("keeps a duplicate name on the name step", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const view = renderDraft({
      automations: [{ id: 4, name: "Salary", steps: [] }],
    });
    await fillName(view.target, "salary");
    clickNamed(view.target, "Continue");
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain('You already have an automation named "salary".');
    });
    expect(fetchMock).not.toHaveBeenCalled();
    unmount(view.instance);
  });

  it("stays on the loop when Finish has zero steps", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const view = renderDraft({});
    await fillName(view.target, "Salary");
    clickNamed(view.target, "Continue");
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("The operations you list next are not applied to banks yet.");
    });
    clickNamed(view.target, "Finish");
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Add at least one operation, then tap Finish.");
    });
    expect(fetchMock).not.toHaveBeenCalled();
    unmount(view.instance);
  });

  it("saves add and fill steps only after Finish and does not move money", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      if (path === "/v1/automations") {
        expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-save" });
        expect(JSON.parse(String(init?.body))).toEqual({
          name: "Salary",
          steps: [
            { kind: "add", bank_id: 1, currency: "USD", amount_cents: 25000 },
            { kind: "fill", bank_id: 1, currency: "USD", amount_cents: 50000 },
          ],
        });
        return new Response(
          JSON.stringify({
            id: 4,
            name: "Salary",
            steps: [
              { position: 1, kind: "add", bank_id: 1, currency: "USD", amount_cents: 25000 },
              { position: 2, kind: "fill", bank_id: 1, currency: "USD", amount_cents: 50000 },
            ],
          }),
          { status: 201 },
        );
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-save" });
    const onDone = vi.fn(async () => undefined);
    const view = renderDraft({ onDone });

    await fillName(view.target, "Salary");
    clickNamed(view.target, "Continue");
    await clickNamedWait(view.target, "Add");
    await clickNamedWait(view.target, "Travelling");
    await clickNamedWait(view.target, "$");
    await fillAmount(view.target, "250");
    clickNamed(view.target, "Add");
    await clickNamedWait(view.target, "Fill to cap");
    await clickNamedWait(view.target, "Travelling");
    await clickNamedWait(view.target, "$");
    await fillAmount(view.target, "500");
    clickNamed(view.target, "Fill to cap");
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Travelling += $250.00");
      expect(view.target.textContent).toContain("Travelling fill to $500.00");
    });
    expect(fetchMock).not.toHaveBeenCalled();
    clickNamed(view.target, "Finish");
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual(["/v1/automations"]);
    unmount(view.instance);
  });

  it("shows the currency error when Finish gets invalid_currency", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(JSON.stringify({ code: "invalid_currency" }), { status: 400 })),
    );
    vi.stubGlobal("crypto", { randomUUID: () => "idem-bad-ccy" });
    const view = renderDraft({});

    await fillName(view.target, "Salary");
    clickNamed(view.target, "Continue");
    await clickNamedWait(view.target, "Add");
    await clickNamedWait(view.target, "Travelling");
    await clickNamedWait(view.target, "$");
    await fillAmount(view.target, "250");
    clickNamed(view.target, "Add");
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Travelling += $250.00");
    });
    clickNamed(view.target, "Finish");
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("That is not a currency I can use.");
    });
    expect(view.target.textContent).not.toContain("Something went wrong. Try again.");
    unmount(view.instance);
  });

  it("does not POST again when Finish fires during an in-flight write", async () => {
    let release: ((value: Response) => void) | undefined;
    const fetchMock = vi.fn(
      () =>
        new Promise<Response>((resolve) => {
          release = resolve;
        }),
    );
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-flight" });
    const onDone = vi.fn(async () => undefined);
    const view = renderDraft({ onDone });

    await fillName(view.target, "Salary");
    clickNamed(view.target, "Continue");
    await clickNamedWait(view.target, "Add");
    await clickNamedWait(view.target, "Travelling");
    await clickNamedWait(view.target, "$");
    await fillAmount(view.target, "10");
    clickNamed(view.target, "Add");
    await clickNamedWait(view.target, "Finish");
    await vi.waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
    clickNamed(view.target, "Finish");
    expect(view.instance.back()).toBe(true);
    expect(fetchMock).toHaveBeenCalledTimes(1);
    release?.(
      new Response(JSON.stringify({ id: 4, name: "Salary", steps: [] }), { status: 201 }),
    );
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    unmount(view.instance);
  });
});

describe("AutomationDraft reset", () => {
  it("replaces steps and keeps the name", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      if (path === "/v1/automations/4/reset") {
        expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-reset" });
        expect(JSON.parse(String(init?.body))).toEqual({
          steps: [{ kind: "spend", bank_id: 2, currency: "USD", amount_cents: 2000 }],
        });
        return new Response(
          JSON.stringify({
            id: 4,
            name: "Salary",
            steps: [{ position: 1, kind: "spend", bank_id: 2, currency: "USD", amount_cents: 2000 }],
          }),
          { status: 200 },
        );
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-reset" });
    const onDone = vi.fn(async () => undefined);
    const view = renderDraft({
      mode: "reset",
      automation: { id: 4, name: "Salary", steps: [] },
      banks: [travelling, gifts],
      onDone,
    });

    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("The operations you list next are not applied to banks yet.");
    });
    await clickNamedWait(view.target, "Spend");
    await clickNamedWait(view.target, "Gifts");
    await clickNamedWait(view.target, "$");
    await fillAmount(view.target, "20");
    clickNamed(view.target, "Spend");
    await clickNamedWait(view.target, "Finish");
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    unmount(view.instance);
  });

  it("writes nothing when reset is cancelled after a draft step", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const view = renderDraft({
      mode: "reset",
      automation: { id: 4, name: "Salary", steps: [] },
      banks: [travelling, gifts],
    });

    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("The operations you list next are not applied to banks yet.");
    });
    await clickNamedWait(view.target, "Spend");
    await clickNamedWait(view.target, "Gifts");
    await clickNamedWait(view.target, "$");
    await fillAmount(view.target, "20");
    clickNamed(view.target, "Spend");
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Gifts -= $20.00");
    });

    expect(view.instance.back()).toBe(false);
    expect(fetchMock).not.toHaveBeenCalled();
    unmount(view.instance);
  });
});

function renderDraft(opts: {
  banks?: Bank[];
  automations?: Automation[];
  mode?: "create" | "reset";
  automation?: Automation;
  onDone?: () => Promise<void>;
  onCreateBank?: () => void;
}): { target: HTMLElement; instance: ReturnType<typeof mount> } {
  const target = document.createElement("div");
  document.body.appendChild(target);
  const instance = mount(AutomationDraft, {
    target,
    props: {
      locale: "en",
      initData: "signed",
      banks: opts.banks ?? [travelling],
      automations: opts.automations ?? [],
      lastCurrency: "USD",
      mode: opts.mode ?? "create",
      automation: opts.automation,
      platform: testPlatform(),
      onDone: opts.onDone ?? (async () => undefined),
      onCreateBank: opts.onCreateBank ?? (() => undefined),
      onDirty: () => undefined,
    },
  });
  return { target, instance };
}

async function fillName(target: HTMLElement, value: string) {
  await vi.waitFor(() => {
    expect(target.querySelector("input")).not.toBeNull();
  });
  const input = target.querySelector("input");
  if (input === null) {
    throw new Error("name input missing");
  }
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

async function fillAmount(target: HTMLElement, value: string) {
  await vi.waitFor(() => {
    expect(target.querySelector("input[inputmode='decimal']")).not.toBeNull();
  });
  const input = target.querySelector("input[inputmode='decimal']");
  if (input === null) {
    throw new Error("amount input missing");
  }
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

function clickNamed(target: HTMLElement, label: string) {
  const button = [...target.querySelectorAll("button")].find((item) => item.textContent === label);
  if (button === undefined) {
    throw new Error(`${label} button missing`);
  }
  button.click();
}

async function clickNamedWait(target: HTMLElement, label: string) {
  await vi.waitFor(() => {
    expect([...target.querySelectorAll("button")].some((item) => item.textContent === label)).toBe(true);
  });
  clickNamed(target, label);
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
