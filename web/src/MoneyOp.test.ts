import { mount, unmount } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import MoneyOp from "./MoneyOp.svelte";
import type { Bank } from "./lib/api";
import type { Platform } from "./lib/platform";

const bank: Bank = {
  id: 7,
  name: "Holiday",
  include_in_total: true,
  balances: [{ currency: "USD", amount_cents: 1000 }],
};

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.replaceChildren();
});

describe("MoneyOp amount form", () => {
  it("keeps an invalid amount on the form and does not write", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const view = renderSpend();

    await vi.waitFor(() => {
      expect(amountInput(view.target)).not.toBeNull();
    });
    const input = amountInput(view.target);
    input.value = "$100";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    confirmButton(view.target).click();
    await Promise.resolve();

    expect(amountInput(view.target)).not.toBeNull();
    expect(view.target.textContent).toContain("That amount isn't valid.");
    expect(fetchMock).not.toHaveBeenCalled();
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
    vi.stubGlobal("crypto", { randomUUID: () => "idem-1" });
    const view = renderSpend();

    await vi.waitFor(() => {
      expect(amountInput(view.target)).not.toBeNull();
    });
    const input = amountInput(view.target);
    input.value = "1.00";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    await vi.waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    confirmButton(view.target).click();
    await Promise.resolve();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(amountInput(view.target).disabled).toBe(true);
    expect(view.instance.back()).toBe(true);
    expect(amountInput(view.target)).not.toBeNull();
    release?.(
      new Response(JSON.stringify({ ...bank, balances: [{ currency: "USD", amount_cents: 900 }] }), {
        status: 200,
      }),
    );
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    unmount(view.instance);
  });

  it("reuses the same Idempotency-Key when the same submit is retried", async () => {
    const keys: string[] = [];
    const fetchMock = vi.fn(async (_path: string, init?: RequestInit) => {
      const headers = init?.headers as Record<string, string>;
      keys.push(headers["Idempotency-Key"]);
      if (keys.length === 1) {
        return new Response(JSON.stringify({ code: "internal" }), { status: 500 });
      }
      return new Response(JSON.stringify({ ...bank, balances: [{ currency: "USD", amount_cents: 900 }] }), {
        status: 200,
      });
    });
    vi.stubGlobal("fetch", fetchMock);
    let n = 0;
    vi.stubGlobal("crypto", {
      randomUUID: () => {
        n += 1;
        return `idem-retry-${n}`;
      },
    });
    const view = renderSpend();

    await vi.waitFor(() => {
      expect(amountInput(view.target)).not.toBeNull();
    });
    const input = amountInput(view.target);
    input.value = "1.00";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    confirmButton(view.target).click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Something went wrong");
    });
    confirmButton(view.target).click();
    await vi.waitFor(() => {
      expect(onDone).toHaveBeenCalled();
    });
    expect(keys).toEqual(["idem-retry-1", "idem-retry-1"]);
    unmount(view.instance);
  });
});

const onDone = vi.fn(async () => undefined);

function renderSpend(): { target: HTMLElement; instance: ReturnType<typeof mount> } {
  const target = document.createElement("div");
  document.body.appendChild(target);
  onDone.mockClear();
  const instance = mount(MoneyOp, {
    target,
    props: {
      locale: "en",
      initData: "signed",
      bank,
      lastCurrency: "USD",
      flow: "spend",
      platform: testPlatform(),
      onDone,
      onDirty: () => undefined,
    },
  });
  return { target, instance };
}

function amountInput(target: HTMLElement): HTMLInputElement {
  const input = target.querySelector("input");
  if (input === null) {
    throw new Error("amount input missing");
  }
  return input;
}

function confirmButton(target: HTMLElement): HTMLButtonElement {
  const button = [...target.querySelectorAll("button")].find((item) => item.textContent === "Spend");
  if (button === undefined) {
    throw new Error("confirm button missing");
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
