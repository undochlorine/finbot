import { mount, unmount } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import Automations from "./Automations.svelte";
import AutomationScreen from "./AutomationScreen.svelte";
import type { Automation, Bank } from "./lib/api";

const banks: Bank[] = [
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
];

const salary: Automation = {
  id: 4,
  name: "Salary",
  steps: [
    { position: 1, kind: "add", bank_id: 1, currency: "USD", amount_cents: 25000 },
    { position: 2, kind: "fill", bank_id: 9, currency: "USD", amount_cents: 50000 },
  ],
};

afterEach(() => {
  document.body.replaceChildren();
});

describe("Automations list", () => {
  it("points at create when the list is empty", async () => {
    const onCreate = vi.fn();
    const view = renderList([], onCreate);
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("You have no automations yet.");
    });
    clickNamed(view.target, "Create automation");
    expect(onCreate).toHaveBeenCalledTimes(1);
    unmount(view.instance);
  });

  it("shows one row per automation", async () => {
    const onOpen = vi.fn();
    const view = renderList([salary], () => undefined, onOpen);
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Salary");
    });
    clickNamedContains(view.target, "Salary");
    expect(onOpen).toHaveBeenCalledWith(4);
    unmount(view.instance);
  });
});

describe("AutomationScreen", () => {
  it("prints recipe lines with current names and marks a deleted bank missing", async () => {
    const view = renderScreen(salary);
    await vi.waitFor(() => {
      expect(view.target.textContent).toContain("Travelling += $250.00");
      expect(view.target.textContent).toContain("missing bank fill to $500.00");
    });
    expect(view.target.textContent).not.toContain("See operations");
    expect(view.target.textContent).toContain("This automation is out of date. Reset it or delete it.");
    expect(view.target.textContent).toContain("Run");
    expect(view.target.textContent).toContain("Replace operations");
    expect(view.target.textContent).toContain("Delete");
    unmount(view.instance);
  });
});

function renderList(
  automations: Automation[],
  onCreate: () => void,
  onOpen: (id: number) => void = () => undefined,
): { target: HTMLElement; instance: ReturnType<typeof mount> } {
  const target = document.createElement("div");
  document.body.appendChild(target);
  const instance = mount(Automations, {
    target,
    props: { locale: "en", automations, banks, onCreate, onOpen },
  });
  return { target, instance };
}

function renderScreen(automation: Automation): { target: HTMLElement; instance: ReturnType<typeof mount> } {
  const target = document.createElement("div");
  document.body.appendChild(target);
  const instance = mount(AutomationScreen, {
    target,
    props: {
      locale: "en",
      automation,
      banks,
      onRun: () => undefined,
      onReset: () => undefined,
      onDelete: () => undefined,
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

function clickNamedContains(target: HTMLElement, label: string) {
  const button = [...target.querySelectorAll("button")].find((item) => item.textContent?.includes(label));
  if (button === undefined) {
    throw new Error(`${label} button missing`);
  }
  button.click();
}
