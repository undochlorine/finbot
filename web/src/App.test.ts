import { mount, unmount } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "./App.svelte";

type MainButtonState = {
  visible: boolean;
  text: string;
  click?: () => void;
};

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.replaceChildren();
});

describe("App Settings chrome", () => {
  it("keeps a Telegram Send path after opening Settings and typing feedback", async () => {
    const main = stubTelegram();
    stubLedgerFetch();
    const view = renderApp();

    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Home");
    });
    namedButton(view.target, "Settings").click();
    await vi.waitFor(() => {
      expect(view.target.querySelector("textarea")).not.toBeNull();
    });
    const input = view.target.querySelector("textarea");
    if (input === null) {
      throw new Error("feedback input missing");
    }
    input.value = "please add history";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    await Promise.resolve();

    const inAppSend = [...view.target.querySelectorAll("button")].some(
      (item) => item.textContent?.trim() === "Send",
    );
    expect(main.visible || inAppSend).toBe(true);
    expect(main.text === "Send" || inAppSend).toBe(true);

    if (main.visible && main.click !== undefined) {
      main.click();
    } else {
      namedButton(view.target, "Send").click();
    }
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Feedback is not available right now.");
    });
    unmount(view.instance);
  });

  it("reloads catalogs from a successful locale write when /v1/me fails", async () => {
    stubTelegram();
    let meCalls = 0;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (path: string, init?: RequestInit) => {
        if (path === "/v1/me") {
          meCalls += 1;
          if (meCalls > 1) {
            return new Response(JSON.stringify({ code: "internal" }), { status: 500 });
          }
          return jsonMe("en");
        }
        if (path === "/v1/me/locale") {
          expect(init?.method).toBe("PATCH");
          return new Response(JSON.stringify({ locale: "ru" }), { status: 200 });
        }
        return ledgerResponse(path);
      }),
    );
    vi.stubGlobal("crypto", { randomUUID: () => "idem-lang" });
    const view = renderApp();

    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Home");
    });
    namedButton(view.target, "Settings").click();
    await vi.waitFor(() => {
      expect(namedButton(view.target, "Русский")).toBeDefined();
    });
    namedButton(view.target, "Русский").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Настройки");
    });
    expect(view.target.textContent).not.toContain("Something went wrong. Try again.");
    unmount(view.instance);
  });
});

function renderApp(): { target: HTMLElement; instance: ReturnType<typeof mount> } {
  const target = document.createElement("div");
  document.body.appendChild(target);
  const instance = mount(App, { target });
  return { target, instance };
}

function namedButton(target: HTMLElement, name: string): HTMLButtonElement {
  const button = [...target.querySelectorAll("button")].find((item) => item.textContent?.trim() === name);
  if (button === undefined) {
    throw new Error(`button ${name} missing`);
  }
  return button;
}

function stubTelegram(): MainButtonState {
  const main: MainButtonState = { visible: false, text: "" };
  const noop = () => undefined;
  vi.stubGlobal("Telegram", {
    WebApp: {
      ready: noop,
      expand: noop,
      close: noop,
      initData: "signed",
      platform: "ios",
      initDataUnsafe: {},
      BackButton: { show: noop, hide: noop, onClick: noop, offClick: noop },
      MainButton: {
        setText(text: string) {
          main.text = text;
        },
        show() {
          main.visible = true;
        },
        hide() {
          main.visible = false;
        },
        enable: noop,
        disable: noop,
        showProgress: noop,
        hideProgress: noop,
        onClick(cb: () => void) {
          main.click = cb;
        },
        offClick() {
          main.click = undefined;
        },
      },
      SettingsButton: { show: noop, hide: noop, onClick: noop, offClick: noop },
      onEvent: noop,
    },
  });
  return main;
}

function stubLedgerFetch() {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string) => {
      if (path === "/v1/me") {
        return jsonMe("en");
      }
      if (path === "/v1/feedback") {
        return new Response(JSON.stringify({ code: "feedback_unavailable" }), { status: 503 });
      }
      return ledgerResponse(path);
    }),
  );
  vi.stubGlobal("crypto", { randomUUID: () => "idem-fb" });
}

function jsonMe(locale: string): Response {
  return new Response(
    JSON.stringify({
      locale,
      last_currency: "USD",
      plan: "trial",
      trial_ends_at: "2026-12-31T00:00:00Z",
      discount_percent: null,
      access: "full",
    }),
    { status: 200 },
  );
}

function ledgerResponse(path: string): Response {
  if (path === "/v1/banks") {
    return new Response(JSON.stringify({ banks: [] }), { status: 200 });
  }
  if (path === "/v1/totals") {
    return new Response(JSON.stringify({ totals: [{ currency: "USD", amount_cents: 0 }] }), { status: 200 });
  }
  if (path === "/v1/automations") {
    return new Response(JSON.stringify({ automations: [] }), { status: 200 });
  }
  return new Response(JSON.stringify({ code: "not_found" }), { status: 404 });
}
