<script lang="ts">
  import { onMount } from "svelte";
  import Banks from "./Banks.svelte";
  import Home from "./Home.svelte";
  import type { Bank, Total } from "./lib/api";
  import { t } from "./lib/i18n";
  import { loadLedger } from "./lib/ledger";
  import { locales, type Locale } from "./lib/locale";
  import { createPlatform } from "./lib/platform";
  import { boot, chooseLocale, type Session } from "./lib/session";

  type Tab = "home" | "banks" | "automations" | "settings";

  const platform = createPlatform();
  const tabs: Tab[] = ["home", "banks", "automations", "settings"];

  let session = $state<Session | { kind: "loading" }>({ kind: "loading" });
  let tab = $state<Tab>("home");
  let saving = $state(false);
  let gateError = $state("");
  let banks = $state<Bank[]>([]);
  let totals = $state<Total[]>([]);
  let ledgerError = $state("");
  let ledgerReady = $state(false);

  const locale = $derived(session.kind === "ready" ? session.locale : "en");

  onMount(() => {
    void start();
  });

  async function start() {
    session = await boot(platform, import.meta.env.DEV);
    syncChrome();
    if (session.kind === "ready") {
      await refreshLedger(session.initData);
    }
  }

  async function refreshLedger(initData: string) {
    ledgerError = "";
    try {
      const next = await loadLedger(initData);
      banks = next.banks;
      totals = next.totals;
      ledgerReady = true;
    } catch {
      ledgerError = t(session.kind === "ready" ? session.locale : "en", "common.error");
      ledgerReady = false;
    }
  }

  function syncChrome() {
    platform.hideBackButton();
    if (session.kind === "ready") {
      platform.showSettingsButton(() => {
        tab = "settings";
      });
      return;
    }
    platform.hideSettingsButton();
  }

  async function pickLanguage(next: Locale) {
    if (session.kind !== "language" || saving) {
      return;
    }
    saving = true;
    gateError = "";
    try {
      session = await chooseLocale(session.initData, next, platform.startParam());
      syncChrome();
      if (session.kind === "ready") {
        await refreshLedger(session.initData);
      }
    } catch {
      gateError = t("en", "common.error");
    } finally {
      saving = false;
    }
  }

  function languageLabel(code: Locale): string {
    switch (code) {
      case "en":
        return t("en", "language.en");
      case "ru":
        return t("en", "language.ru");
      case "uk":
        return t("en", "language.uk");
      case "md":
        return t("en", "language.md");
    }
  }

  function openTab(next: Tab) {
    if (tab === next) {
      return;
    }
    tab = next;
    platform.haptic("light");
    platform.hideBackButton();
  }
</script>

{#if session.kind === "loading"}
  <main class="screen"></main>
{:else if session.kind === "auth_error"}
  <main class="screen center">
    <p class="plain">{t("en", "auth.failed")}</p>
  </main>
{:else if session.kind === "language"}
  <main class="screen center">
    <p class="plain">
      Choose a language.<br />
      Выберите язык.<br />
      Оберіть мову.<br />
      Alegeți limba.
    </p>
    <div class="langs">
      {#each locales as code (code)}
        <button class="choice" type="button" disabled={saving} onclick={() => pickLanguage(code)}>
          {languageLabel(code)}
        </button>
      {/each}
    </div>
    {#if gateError !== ""}
      <p class="plain error">{gateError}</p>
    {/if}
  </main>
{:else}
  <div class="shell">
    <main class="screen">
      <h1>{t(locale, `tab.${tab}`)}</h1>
      {#if tab === "home" || tab === "banks"}
        {#if ledgerError !== ""}
          <p class="plain error">{ledgerError}</p>
        {:else if ledgerReady && tab === "home"}
          <Home {locale} {banks} {totals} />
        {:else if ledgerReady && tab === "banks"}
          <Banks {locale} {banks} />
        {/if}
      {/if}
    </main>
    <nav class="tabs" aria-label="Finbot">
      {#each tabs as item (item)}
        <button
          class={["tab", tab === item && "active"]}
          type="button"
          onclick={() => openTab(item)}
        >
          {t(locale, `tab.${item}`)}
        </button>
      {/each}
    </nav>
  </div>
{/if}

<style>
  .shell {
    min-height: var(--app-height);
    display: flex;
    flex-direction: column;
    background: var(--app-secondary);
    padding-top: var(--app-safe-top);
    padding-left: var(--app-safe-left);
    padding-right: var(--app-safe-right);
  }

  .screen {
    flex: 1;
    padding: 18px 16px 20px;
    min-height: var(--app-height);
    background: var(--app-secondary);
  }

  .shell .screen {
    min-height: 0;
    overflow: auto;
    padding-bottom: 16px;
  }

  .center {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 16px;
    background: var(--app-secondary);
    padding-top: var(--app-safe-top);
    padding-bottom: var(--app-safe-bottom);
    padding-left: calc(20px + var(--app-safe-left));
    padding-right: calc(20px + var(--app-safe-right));
  }

  h1 {
    margin: 0 0 16px;
    font-size: 28px;
    font-weight: 720;
    letter-spacing: -0.03em;
  }

  .plain {
    margin: 0;
    color: var(--app-text);
    line-height: 1.45;
  }

  .error {
    color: var(--app-destructive);
  }

  .langs {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .choice {
    border: 0;
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-button);
    color: var(--app-button-text);
    text-align: left;
    font-weight: 600;
  }

  .tabs {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 4px;
    padding: 8px 10px calc(10px + var(--app-safe-bottom));
    background: color-mix(in srgb, var(--app-bg) 88%, transparent);
    border-top: 1px solid var(--app-line);
    backdrop-filter: blur(16px);
  }

  .tab {
    border: 0;
    background: transparent;
    color: var(--app-hint);
    padding: 10px 4px;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 600;
  }

  .tab.active {
    color: var(--app-link);
    background: color-mix(in srgb, var(--app-link) 12%, transparent);
  }
</style>
