import { mount, unmount } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import Settings from "./Settings.svelte";
import type { Me } from "./lib/api";
import type { Locale } from "./lib/locale";
import type { Platform } from "./lib/platform";

const me: Me = {
  locale: "en",
  last_currency: "USD",
  plan: "trial",
  trial_ends_at: "2026-12-31T00:00:00Z",
  discount_percent: null,
  access: "full",
};

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.replaceChildren();
});

describe("Settings", () => {
  it("shows plan, language, feedback, and help without payment UI", async () => {
    const view = renderSettings();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Trial until 2026-12-31. Full access.");
    });
    expect(view.target.textContent).toContain("limited free tier");
    expect(view.target.textContent).toContain("English");
    expect(view.target.textContent).toContain("Русский");
    expect(view.target.textContent).toContain("Українська");
    expect(view.target.textContent).toContain("Moldovenească");
    expect(view.target.textContent).toContain("What's your feedback?");
    expect(view.target.textContent).toContain("Banks hold named balances");
    expect(view.target.textContent).toContain("Chat commands still work");
    expect(view.target.textContent?.toLowerCase()).not.toContain("pay");
    expect(view.target.textContent?.toLowerCase()).not.toContain("price");
    expect(view.target.textContent?.toLowerCase()).not.toContain("checkout");
    expect(view.target.querySelector("button.pay")).toBeNull();
    unmount(view.instance);
  });

  it("writes locale and asks the parent to reload catalogs", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/me/locale");
      expect(init?.method).toBe("PATCH");
      expect(init?.body).toBe(JSON.stringify({ locale: "ru" }));
      expect(init?.headers).toMatchObject({ "Idempotency-Key": "idem-lang" });
      return new Response(JSON.stringify({ locale: "ru" }), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-lang" });
    const onLocale = vi.fn(async () => undefined);
    const view = renderSettings({ onLocale });

    await vi.waitFor(() => {
      expect(namedButton(view.target, "Русский")).toBeDefined();
    });
    namedButton(view.target, "Русский").click();
    await vi.waitFor(() => {
      expect(onLocale).toHaveBeenCalledWith("ru");
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);
    unmount(view.instance);
  });

  it("does not PATCH locale twice while a write is in flight", async () => {
    let release: ((value: Response) => void) | undefined;
    const fetchMock = vi.fn(
      () =>
        new Promise<Response>((resolve) => {
          release = resolve;
        }),
    );
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-lang-2" });
    const view = renderSettings();

    await vi.waitFor(() => {
      expect(namedButton(view.target, "Українська")).toBeDefined();
    });
    namedButton(view.target, "Українська").click();
    await vi.waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
    namedButton(view.target, "Українська").click();
    namedButton(view.target, "English").click();
    await Promise.resolve();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(view.instance.back()).toBe(true);
    release?.(new Response(JSON.stringify({ locale: "uk" }), { status: 200 }));
    await vi.waitFor(() => {
      expect(view.instance.back()).toBe(false);
    });
    unmount(view.instance);
  });

  it("sends feedback and thanks the user", async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      expect(path).toBe("/v1/feedback");
      expect(init?.method).toBe("POST");
      expect(init?.body).toBe(JSON.stringify({ body: "please add history" }));
      return new Response(JSON.stringify({ status: "sent" }), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-fb" });
    const view = renderSettings();

    await vi.waitFor(() => {
      expect(feedbackInput(view.target)).not.toBeNull();
    });
    const input = feedbackInput(view.target);
    input.value = "please add history";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    namedButton(view.target, "Send").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Thanks, I sent that to the admin.");
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);
    unmount(view.instance);
  });

  it("does not POST feedback twice while a write is in flight", async () => {
    let release: ((value: Response) => void) | undefined;
    const fetchMock = vi.fn(
      () =>
        new Promise<Response>((resolve) => {
          release = resolve;
        }),
    );
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-fb-2" });
    const view = renderSettings();

    await vi.waitFor(() => {
      expect(feedbackInput(view.target)).not.toBeNull();
    });
    const input = feedbackInput(view.target);
    input.value = "hello";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    namedButton(view.target, "Send").click();
    await vi.waitFor(() => {
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
    namedButton(view.target, "Send").click();
    await Promise.resolve();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(view.instance.back()).toBe(true);
    expect(feedbackInput(view.target)).not.toBeNull();
    release?.(new Response(JSON.stringify({ status: "sent" }), { status: 200 }));
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Thanks, I sent that to the admin.");
    });
    unmount(view.instance);
  });

  it("keeps an empty body on the form and does not write", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const view = renderSettings();

    await vi.waitFor(() => {
      expect(namedButton(view.target, "Send")).toBeDefined();
    });
    namedButton(view.target, "Send").click();
    await Promise.resolve();

    expect(fetchMock).not.toHaveBeenCalled();
    expect(view.target.textContent).toContain("Write a note before sending.");
    unmount(view.instance);
  });

  it("keeps a native MainButton Send path after typing feedback", async () => {
    const shown: string[] = [];
    const fetchMock = vi.fn(async () => new Response(JSON.stringify({ code: "feedback_unavailable" }), { status: 503 }));
    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("crypto", { randomUUID: () => "idem-native" });
    let mainClick: (() => void) | undefined;
    const view = renderSettings({
      platform: {
        ...testPlatform(),
        nativeMainButton: () => true,
        showMainButton(text, onClick) {
          shown.push(text);
          mainClick = onClick;
        },
      },
    });

    await vi.waitFor(() => {
      expect(feedbackInput(view.target)).not.toBeNull();
    });
    const input = feedbackInput(view.target);
    input.value = "please add history";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    await Promise.resolve();

    expect(shown.at(-1)).toBe("Send");
    expect([...view.target.querySelectorAll("button")].some((item) => item.textContent?.trim() === "Send")).toBe(
      false,
    );
    mainClick?.();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Feedback is not available right now.");
    });
    unmount(view.instance);
  });

  it("does not show a generic error when locale PATCH succeeds and catalog reload fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(JSON.stringify({ locale: "ru" }), { status: 200 })),
    );
    vi.stubGlobal("crypto", { randomUUID: () => "idem-lang-reload" });
    const onLocale = vi.fn(async () => {
      throw new Error("getMe failed");
    });
    const view = renderSettings({ onLocale });

    await vi.waitFor(() => {
      expect(namedButton(view.target, "Русский")).toBeDefined();
    });
    namedButton(view.target, "Русский").click();
    await vi.waitFor(() => {
      expect(onLocale).toHaveBeenCalledWith("ru");
    });
    await vi.waitFor(() => {
      expect(namedButton(view.target, "Русский").disabled).toBe(false);
    });
    expect(view.target.textContent).not.toContain("Something went wrong. Try again.");
    unmount(view.instance);
  });

  it("says unavailable when the admin id is unset", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(JSON.stringify({ code: "feedback_unavailable" }), { status: 503 })),
    );
    vi.stubGlobal("crypto", { randomUUID: () => "idem-fb-off" });
    const view = renderSettings();

    await vi.waitFor(() => {
      expect(feedbackInput(view.target)).not.toBeNull();
    });
    const input = feedbackInput(view.target);
    input.value = "hello";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    namedButton(view.target, "Send").click();
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Feedback is not available right now.");
    });
    unmount(view.instance);
  });
});

function renderSettings(
  extra: {
    locale?: Locale;
    onLocale?: (locale: Locale) => Promise<void>;
    platform?: Platform;
  } = {},
): { target: HTMLElement; instance: ReturnType<typeof mount> } {
  const target = document.createElement("div");
  document.body.appendChild(target);
  const instance = mount(Settings, {
    target,
    props: {
      locale: extra.locale ?? "en",
      initData: "signed",
      me,
      platform: extra.platform ?? testPlatform(),
      onLocale: extra.onLocale ?? (async () => undefined),
      onDirty: () => undefined,
    },
  });
  return { target, instance };
}

function namedButton(target: HTMLElement, name: string): HTMLButtonElement {
  const button = [...target.querySelectorAll("button")].find((item) => item.textContent?.trim() === name);
  if (button === undefined) {
    throw new Error(`button ${name} missing`);
  }
  return button;
}

function feedbackInput(target: HTMLElement): HTMLTextAreaElement {
  const input = target.querySelector("textarea");
  if (input === null) {
    throw new Error("feedback input missing");
  }
  return input;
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
