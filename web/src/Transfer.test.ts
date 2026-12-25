import { mount, unmount } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import Transfer from "./Transfer.svelte";
import type { Bank } from "./lib/api";
import type { Platform } from "./lib/platform";

const fromBank: Bank = {
  id: 1,
  name: "A",
  include_in_total: true,
  balances: [{ currency: "USD", amount_cents: 10000 }],
};

const toBank: Bank = {
  id: 2,
  name: "B",
  include_in_total: true,
  balances: [{ currency: "USD", amount_cents: 0 }],
};

const fxTo: Bank = {
  id: 2,
  name: "B",
  include_in_total: true,
  balances: [{ currency: "UAH", amount_cents: 0 }],
};

const solo: Bank = {
  id: 3,
  name: "Travelling",
  include_in_total: true,
  balances: [
    { currency: "USD", amount_cents: 10000 },
    { currency: "PLN", amount_cents: 0 },
  ],
};

const onDone = vi.fn(async () => undefined);

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.replaceChildren();
  onDone.mockClear();
});

describe("Transfer same currency", () => {
  it("writes immediately and does not quote", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      if (path === "/v1/transfers") {
        expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-same" });
        expect(init?.body).toBe(
          JSON.stringify({
            from_bank_id: 1,
            from_currency: "USD",
            to_bank_id: 2,
            to_currency: "USD",
            amount_cents: 1000,
          }),
        );
        return new Response(
          JSON.stringify({
            from: { ...fromBank, balances: [{ currency: "USD", amount_cents: 9000 }] },
            to: { ...toBank, balances: [{ currency: "USD", amount_cents: 1000 }] },
          }),
          { status: 200 },
        );
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-same" });
    const view = renderTransfer([fromBank, toBank], fromBank.id);

    await clickNamed(view.target, "B");
    await fillAmount(view.target, "10");
    confirmButton(view.target, "Transfer").click();

    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual(["/v1/transfers"]);
    unmount(view.instance);
  });

  it("shows the currency error when the API rejects the code", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(JSON.stringify({ code: "invalid_currency" }), { status: 400 })),
    );
    vi.stubGlobal("crypto", { randomUUID: () => "idem-bad-ccy" });
    const view = renderTransfer([fromBank, toBank], fromBank.id);

    await clickNamed(view.target, "B");
    await fillAmount(view.target, "10");
    confirmButton(view.target, "Transfer").click();

    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("That is not a currency I can use.");
    });
    expect(view.target.textContent).not.toContain("Something went wrong. Try again.");
    unmount(view.instance);
  });

  it("does not POST again when amount Enter fires during an in-flight write", async () => {
    let release: ((value: Response) => void) | undefined;
    const fetchMock = vi.fn(
      () =>
        new Promise<Response>((resolve) => {
          release = resolve;
        }),
    );
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-same-flight" });
    const view = renderTransfer([fromBank, toBank], fromBank.id);

    await clickNamed(view.target, "B");
    await fillAmount(view.target, "10");
    const input = amountInput(view.target);
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    await vi.waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    confirmButton(view.target, "Transfer").click();
    await Promise.resolve();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(amountInput(view.target).disabled).toBe(true);
    expect(view.instance.back()).toBe(true);
    expect(amountInput(view.target)).not.toBeNull();
    release?.(
      new Response(
        JSON.stringify({
          from: { ...fromBank, balances: [{ currency: "USD", amount_cents: 9000 }] },
          to: { ...toBank, balances: [{ currency: "USD", amount_cents: 1000 }] },
        }),
        { status: 200 },
      ),
    );
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    unmount(view.instance);
  });

  it("keeps a zero amount on the form and writes nothing", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const view = renderTransfer([fromBank, toBank], fromBank.id);

    await clickNamed(view.target, "B");
    await fillAmount(view.target, "0");
    confirmButton(view.target, "Transfer").click();
    await Promise.resolve();

    expect(view.target.textContent).toContain("That amount isn't valid.");
    expect(fetchMock).not.toHaveBeenCalled();
    unmount(view.instance);
  });
});

describe("Transfer FX", () => {
  it("quotes both amounts and writes only after Confirm", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      if (path === "/v1/transfers/quote") {
        expect(init?.headers).not.toHaveProperty("Idempotency-Key");
        return new Response(JSON.stringify({ dest_cents: 30000, rate_label: "30" }), { status: 200 });
      }
      if (path === "/v1/transfers") {
        expect(JSON.parse(String(init?.body))).toMatchObject({ confirmed_dest_cents: 30000 });
        return new Response(
          JSON.stringify({
            from: { ...fromBank, balances: [{ currency: "USD", amount_cents: 9000 }] },
            to: { ...fxTo, balances: [{ currency: "UAH", amount_cents: 30000 }] },
          }),
          { status: 200 },
        );
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-fx" });
    const view = renderTransfer([fromBank, fxTo], fromBank.id);

    await clickNamed(view.target, "B");
    await clickNamed(view.target, "UAH");
    await fillAmount(view.target, "10");
    confirmButton(view.target, "Transfer").click();

    await vi.waitFor(() => {
      expect(view.target.textContent).toContain(
        'A transfer of $10.00 from "A" to "B" will be 300.00 UAH, based on an exchange rate of 1:30. Confirm?',
      );
    });
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual(["/v1/transfers/quote"]);

    confirmButton(view.target, "Confirm").click();
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    unmount(view.instance);
  });

  it("writes nothing when the user says No", async () => {
    const fetchMock = vi.fn(async (path: string) => {
      if (path === "/v1/transfers/quote") {
        return new Response(JSON.stringify({ dest_cents: 30000, rate_label: "30" }), { status: 200 });
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    const view = renderTransfer([fromBank, fxTo], fromBank.id);

    await clickNamed(view.target, "B");
    await clickNamed(view.target, "UAH");
    await fillAmount(view.target, "10");
    confirmButton(view.target, "Transfer").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Confirm?");
    });
    confirmButton(view.target, "Cancel").click();
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual(["/v1/transfers/quote"]);
    unmount(view.instance);
  });

  it("shows the new quote and does not write the stale dest amount", async () => {
    let confirms = 0;
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      if (path === "/v1/transfers/quote") {
        return new Response(JSON.stringify({ dest_cents: 30000, rate_label: "30" }), { status: 200 });
      }
      if (path === "/v1/transfers") {
        confirms += 1;
        const body = JSON.parse(String(init?.body)) as { confirmed_dest_cents: number };
        if (confirms === 1) {
          expect(body.confirmed_dest_cents).toBe(30000);
          return new Response(JSON.stringify({ code: "quote_moved", dest_cents: 31000, rate_label: "31" }), {
            status: 409,
          });
        }
        expect(body.confirmed_dest_cents).toBe(31000);
        return new Response(
          JSON.stringify({
            from: { ...fromBank, balances: [{ currency: "USD", amount_cents: 9000 }] },
            to: { ...fxTo, balances: [{ currency: "UAH", amount_cents: 31000 }] },
          }),
          { status: 200 },
        );
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => `idem-${confirms}` });
    const view = renderTransfer([fromBank, fxTo], fromBank.id);

    await clickNamed(view.target, "B");
    await clickNamed(view.target, "UAH");
    await fillAmount(view.target, "10");
    confirmButton(view.target, "Transfer").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("1:30");
    });
    confirmButton(view.target, "Confirm").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("The exchange rate changed. Check the new amounts.");
      expect(view.target.textContent).toContain("310.00 UAH");
      expect(view.target.textContent).toContain("1:31");
    });
    expect(view.target.textContent).not.toContain("Transferred");
    confirmButton(view.target, "Confirm").click();
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    unmount(view.instance);
  });

  it("writes nothing when the rate is missing", async () => {
    const fetchMock = vi.fn(async (path: string) => {
      if (path === "/v1/transfers/quote") {
        return new Response(JSON.stringify({ code: "rate_unavailable" }), { status: 503 });
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    const view = renderTransfer([fromBank, fxTo], fromBank.id);

    await clickNamed(view.target, "B");
    await clickNamed(view.target, "UAH");
    await fillAmount(view.target, "10");
    confirmButton(view.target, "Transfer").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("I could not get an exchange rate. Nothing was moved.");
    });
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual(["/v1/transfers/quote"]);
    unmount(view.instance);
  });

  it("does not POST again when Confirm fires during an in-flight write", async () => {
    let release: ((value: Response) => void) | undefined;
    const fetchMock = vi.fn(async (path: string) => {
      if (path === "/v1/transfers/quote") {
        return new Response(JSON.stringify({ dest_cents: 30000, rate_label: "30" }), { status: 200 });
      }
      if (path === "/v1/transfers") {
        return new Promise<Response>((resolve) => {
          release = resolve;
        });
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-flight" });
    const view = renderTransfer([fromBank, fxTo], fromBank.id);

    await clickNamed(view.target, "B");
    await clickNamed(view.target, "UAH");
    await fillAmount(view.target, "10");
    confirmButton(view.target, "Transfer").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Confirm?");
    });
    confirmButton(view.target, "Confirm").click();
    await vi.waitFor(() => {
      expect(fetchMock.mock.calls.filter((call) => call[0] === "/v1/transfers")).toHaveLength(1);
    });
    confirmButton(view.target, "Confirm").click();
    expect(view.instance.back()).toBe(true);
    expect(fetchMock.mock.calls.filter((call) => call[0] === "/v1/transfers")).toHaveLength(1);
    release?.(
      new Response(
        JSON.stringify({
          from: { ...fromBank, balances: [{ currency: "USD", amount_cents: 9000 }] },
          to: { ...fxTo, balances: [{ currency: "UAH", amount_cents: 30000 }] },
        }),
        { status: 200 },
      ),
    );
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    unmount(view.instance);
  });

  it("stays on the amount step when the converted amount rounds to zero", async () => {
    const fetchMock = vi.fn(async (path: string) => {
      if (path === "/v1/transfers/quote") {
        return new Response(JSON.stringify({ code: "converted_amount_zero" }), { status: 400 });
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    const view = renderTransfer([fromBank, fxTo], fromBank.id);

    await clickNamed(view.target, "B");
    await clickNamed(view.target, "UAH");
    await fillAmount(view.target, "0.01");
    confirmButton(view.target, "Transfer").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("That amount is too small to convert.");
    });
    expect(amountInput(view.target)).not.toBeNull();
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual(["/v1/transfers/quote"]);
    unmount(view.instance);
  });
});

describe("Transfer gates", () => {
  it("points at add or create bank when one bank has one currency", async () => {
    const view = renderTransfer([fromBank]);
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Add a currency, or create a bank.");
    });
    unmount(view.instance);
  });

  it("allows conversion inside one bank with two currencies", async () => {
    const fetchMock = vi.fn(async (path: string) => {
      if (path === "/v1/transfers/quote") {
        return new Response(JSON.stringify({ dest_cents: 4000, rate_label: "4" }), { status: 200 });
      }
      throw new Error(`unexpected ${path}`);
    });
    vi.stubGlobal("fetch", fetchMock);
    const view = renderTransfer([solo]);

    await clickNamed(view.target, "$");
    await fillAmount(view.target, "10");
    confirmButton(view.target, "Transfer").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain(
        'Converting $10.00 in "Travelling" will add 40.00 PLN, based on an exchange rate of 1:4. Confirm?',
      );
    });
    unmount(view.instance);
  });
});

function renderTransfer(
  banks: Bank[],
  fromID?: number,
): { target: HTMLElement; instance: ReturnType<typeof mount> } {
  const target = document.createElement("div");
  document.body.appendChild(target);
  const instance = mount(Transfer, {
    target,
    props: {
      locale: "en",
      initData: "signed",
      banks,
      lastCurrency: "USD",
      fromID,
      platform: testPlatform(),
      onDone,
      onAdd: () => undefined,
      onCreate: () => undefined,
      onDirty: () => undefined,
    },
  });
  return { target, instance };
}

async function clickNamed(target: HTMLElement, label: string) {
  await vi.waitFor(() => {
    expect(
      [...target.querySelectorAll("button")].some(
        (item) => item.textContent === label || item.getAttribute("aria-label") === label,
      ),
    ).toBe(true);
  });
  const button = [...target.querySelectorAll("button")].find(
    (item) => item.textContent === label || item.getAttribute("aria-label") === label,
  );
  button?.click();
}

async function fillAmount(target: HTMLElement, value: string) {
  await vi.waitFor(() => {
    expect(amountInput(target)).not.toBeNull();
  });
  const input = amountInput(target);
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

function amountInput(target: HTMLElement): HTMLInputElement {
  const input = target.querySelector("input[inputmode='decimal']");
  if (input === null) {
    throw new Error("amount input missing");
  }
  return input;
}

function confirmButton(target: HTMLElement, label: string): HTMLButtonElement {
  const button = [...target.querySelectorAll("button")].find((item) => item.textContent === label);
  if (button === undefined) {
    throw new Error(`${label} button missing`);
  }
  return button;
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
