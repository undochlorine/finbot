<script lang="ts">
  import { onMount } from "svelte";
  import Icon from "./Icon.svelte";
  import AutomationDraft from "./AutomationDraft.svelte";
  import AutomationRun from "./AutomationRun.svelte";
  import AutomationScreen from "./AutomationScreen.svelte";
  import Automations from "./Automations.svelte";
  import BankScreen from "./BankScreen.svelte";
  import Banks from "./Banks.svelte";
  import CreateBank from "./CreateBank.svelte";
  import DeleteAutomation from "./DeleteAutomation.svelte";
  import DeleteBank from "./DeleteBank.svelte";
  import Home from "./Home.svelte";
  import MoneyOp from "./MoneyOp.svelte";
  import RenameBank from "./RenameBank.svelte";
  import Settings from "./Settings.svelte";
  import Transfer from "./Transfer.svelte";
  import type { MoneyFlow } from "./lib/ops";
  import { getAutomations, getMe, type Automation, type Bank, type Total } from "./lib/api";
  import { t } from "./lib/i18n";
  import { loadLedger } from "./lib/ledger";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
  import { knownLocale, locales, type Locale } from "./lib/locale";
  import { createPlatform } from "./lib/platform";
  import { boot, chooseLocale, type Session } from "./lib/session";

  type Tab = "home" | "banks" | "automations" | "settings";
  type Screen =
    | { kind: "tabs" }
    | { kind: "create" }
    | { kind: "bank"; id: number }
    | { kind: "rename"; id: number }
    | { kind: "delete"; id: number }
    | { kind: "money"; id: number; flow: MoneyFlow }
    | { kind: "transfer"; fromID?: number }
    | { kind: "automation"; id: number }
    | { kind: "automation-create" }
    | { kind: "automation-reset"; id: number }
    | { kind: "automation-delete"; id: number }
    | { kind: "automation-run"; id: number };

  const platform = createPlatform();
  const tabs: Tab[] = ["home", "banks", "automations", "settings"];

  let session = $state<Session | { kind: "loading" }>({ kind: "loading" });
  let tab = $state<Tab>("home");
  let screen = $state<Screen>({ kind: "tabs" });
  let saving = $state(false);
  let gateError = $state("");
  const localeKey = new SubmitKey();
  let banks = $state<Bank[]>([]);
  let totals = $state<Total[]>([]);
  let automations = $state<Automation[]>([]);
  let ledgerError = $state("");
  let ledgerReady = $state(false);
  let lastCurrency = $state("USD");
  let draftDirty = $state(false);
  let createForm = $state<CreateBank | undefined>();
  let moneyForm = $state<MoneyOp | undefined>();
  let transferForm = $state<Transfer | undefined>();
  let draftForm = $state<AutomationDraft | undefined>();
  let runForm = $state<AutomationRun | undefined>();
  let deleteAutomationForm = $state<DeleteAutomation | undefined>();
  let transferReturn = $state<Screen>({ kind: "tabs" });
  let notice = $state("");
  let askingDiscard = $state(false);
  let pendingLeave = $state<Screen | undefined>();
  let renameForm = $state<RenameBank | undefined>();

  const locale = $derived(session.kind === "ready" ? session.locale : "en");
  const nested = $derived(screen.kind !== "tabs");
  const openBank = $derived(
    screen.kind === "bank" ||
    screen.kind === "rename" ||
    screen.kind === "delete" ||
    screen.kind === "money"
      ? banks.find((bank) => bank.id === screen.id)
      : undefined,
  );
  const openAutomation = $derived(
    screen.kind === "automation" ||
    screen.kind === "automation-reset" ||
    screen.kind === "automation-delete" ||
    screen.kind === "automation-run"
      ? automations.find((item) => item.id === screen.id)
      : undefined,
  );

  onMount(() => {
    void start();
  });

  async function start() {
    session = await boot(platform, import.meta.env.DEV);
    syncChrome();
    if (session.kind === "ready") {
      lastCurrency = session.me.last_currency || "USD";
      await refreshLedger(session.initData);
    }
  }

  async function refreshLedger(initData: string) {
    ledgerError = "";
    try {
      const next = await loadLedger(initData);
      banks = next.banks;
      totals = next.totals;
      automations = await getAutomations(initData);
      ledgerReady = true;
    } catch {
      ledgerError = t(session.kind === "ready" ? session.locale : "en", "common.error");
      ledgerReady = false;
    }
  }

  async function refreshAfterWrite() {
    if (session.kind !== "ready") {
      return;
    }
    await refreshLedger(session.initData);
    try {
      const me = await getMe(session.initData);
      lastCurrency = me.last_currency || lastCurrency;
      session = { ...session, me };
    } catch {
      return;
    }
  }

  function syncChrome() {
    if (session.kind !== "ready") {
      platform.hideBackButton();
      platform.hideMainButton();
      platform.disableClosingConfirmation();
      platform.hideSettingsButton();
      return;
    }
    platform.showSettingsButton(() => {
      closeScreen();
      tab = "settings";
    });
    if (nested) {
      platform.showBackButton(() => goBack());
    } else {
      platform.hideBackButton();
      if (tab !== "settings") {
        platform.hideMainButton();
      }
    }
    if (draftDirty) {
      platform.enableClosingConfirmation();
    } else {
      platform.disableClosingConfirmation();
    }
  }

  function setDirty(dirty: boolean) {
    draftDirty = dirty;
    syncChrome();
  }

  function closeScreen() {
    screen = { kind: "tabs" };
    draftDirty = false;
    askingDiscard = false;
    pendingLeave = undefined;
    notice = "";
    syncChrome();
  }

  function goBack() {
    if (askingDiscard) {
      askingDiscard = false;
      syncChrome();
      return;
    }
    if (screen.kind === "create") {
      if (createForm?.back()) {
        return;
      }
      leaveOrAsk();
      return;
    }
    if (screen.kind === "rename") {
      leaveOrAsk({ kind: "bank", id: screen.id });
      return;
    }
    if (screen.kind === "delete") {
      screen = { kind: "bank", id: screen.id };
      draftDirty = false;
      notice = "";
      syncChrome();
      return;
    }
    if (screen.kind === "money") {
      if (moneyForm?.back()) {
        return;
      }
      leaveOrAsk({ kind: "bank", id: screen.id });
      return;
    }
    if (screen.kind === "transfer") {
      if (transferForm?.back()) {
        return;
      }
      leaveOrAsk(transferReturn);
      return;
    }
    if (screen.kind === "automation-create" || screen.kind === "automation-reset") {
      if (draftForm?.back()) {
        return;
      }
      if (screen.kind === "automation-reset") {
        leaveOrAsk({ kind: "automation", id: screen.id });
        return;
      }
      leaveOrAsk();
      return;
    }
    if (screen.kind === "automation-run") {
      if (runForm?.back()) {
        return;
      }
      void afterWrite({ kind: "automation", id: screen.id });
      return;
    }
    if (screen.kind === "automation-delete") {
      if (deleteAutomationForm?.back()) {
        return;
      }
      screen = { kind: "automation", id: screen.id };
      draftDirty = false;
      syncChrome();
      return;
    }
    if (screen.kind === "automation") {
      closeScreen();
      return;
    }
    closeScreen();
  }

  function leaveOrAsk(next?: Screen) {
    if (draftDirty) {
      askingDiscard = true;
      pendingLeave = next;
      syncChrome();
      return;
    }
    finishLeave(next);
  }

  function finishLeave(next?: Screen) {
    askingDiscard = false;
    draftDirty = false;
    pendingLeave = undefined;
    if (next === undefined) {
      closeScreen();
      return;
    }
    screen = next;
    syncChrome();
  }

  function discardDraft() {
    finishLeave(pendingLeave);
  }

  function keepEditing() {
    askingDiscard = false;
    pendingLeave = undefined;
    syncChrome();
  }

  function openCreate() {
    notice = "";
    screen = { kind: "create" };
    platform.haptic("light");
    syncChrome();
  }

  function openBankScreen(id: number) {
    notice = "";
    screen = { kind: "bank", id };
    platform.haptic("light");
    syncChrome();
  }

  function openMoney(id: number, flow: MoneyFlow) {
    notice = "";
    screen = { kind: "money", id, flow };
    platform.haptic("light");
    syncChrome();
  }

  function openTransfer(fromID?: number) {
    notice = "";
    transferReturn = fromID === undefined ? { kind: "tabs" } : { kind: "bank", id: fromID };
    screen = { kind: "transfer", fromID };
    platform.haptic("light");
    syncChrome();
  }

  function openAutomationScreen(id: number) {
    notice = "";
    screen = { kind: "automation", id };
    platform.haptic("light");
    syncChrome();
  }

  function openAutomationCreate() {
    notice = "";
    screen = { kind: "automation-create" };
    platform.haptic("light");
    syncChrome();
  }

  async function afterWrite(next: Screen = { kind: "tabs" }, message = "") {
    await refreshAfterWrite();
    screen = next;
    draftDirty = false;
    askingDiscard = false;
    notice = message;
    syncChrome();
  }

  async function applyLocale(next: Locale) {
    if (session.kind !== "ready") {
      return;
    }
    const me = await reloadProfile(session.initData);
    if (me === undefined) {
      session = { ...session, locale: next, me: { ...session.me, locale: next } };
      syncChrome();
      return;
    }
    if (!knownLocale(me.locale)) {
      session = { kind: "language", initData: session.initData };
      syncChrome();
      return;
    }
    session = { ...session, me, locale: me.locale };
    lastCurrency = me.last_currency || lastCurrency;
    syncChrome();
  }

  async function reloadProfile(initData: string) {
    try {
      return await getMe(initData);
    } catch {
      try {
        return await getMe(initData);
      } catch {
        return undefined;
      }
    }
  }

  async function pickLanguage(next: Locale) {
    if (session.kind !== "language" || saving) {
      return;
    }
    saving = true;
    gateError = "";
    try {
      session = await chooseLocale(
        session.initData,
        next,
        platform.startParam(),
        localeKey.take(submitFingerprint({ locale: next })),
      );
      localeKey.succeed();
      syncChrome();
      if (session.kind === "ready") {
        lastCurrency = session.me.last_currency || "USD";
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
    if (tab === next && screen.kind === "tabs") {
      return;
    }
    tab = next;
    notice = "";
    closeScreen();
    platform.haptic("light");
  }

  function title(): string {
    if (screen.kind === "create") {
      return t(locale, "banks.create");
    }
    if (screen.kind === "rename") {
      return t(locale, "bank.rename");
    }
    if (screen.kind === "delete") {
      return t(locale, "bank.delete");
    }
    if (screen.kind === "money") {
      switch (screen.flow) {
        case "add":
          return t(locale, "bank.add");
        case "spend":
          return t(locale, "bank.spend");
        case "set":
          return t(locale, "bank.set");
      }
    }
    if (screen.kind === "transfer") {
      return t(locale, "bank.transfer");
    }
    if (screen.kind === "automation-create") {
      return t(locale, "automations.create");
    }
    if (screen.kind === "automation-reset") {
      return t(locale, "automation.reset");
    }
    if (screen.kind === "automation-delete") {
      return t(locale, "automation.delete");
    }
    if (screen.kind === "automation-run") {
      return t(locale, "automation.run");
    }
    if (screen.kind === "bank" && openBank) {
      return openBank.name;
    }
    if (screen.kind === "automation" && openAutomation) {
      return openAutomation.name;
    }
    return t(locale, `tab.${tab}`);
  }
</script>

{#if session.kind === "loading"}
  <main class="screen boot" aria-busy="true">
    <span class="skeleton title-skel"></span>
    <span class="skeleton hero-skel"></span>
    <span class="skeleton card-skel"></span>
    <span class="skeleton card-skel"></span>
  </main>
{:else if session.kind === "auth_error"}
  <main class="screen center">
    <h1>{t("en", "auth.title")}</h1>
    <p class="plain">{t("en", "auth.failed")}</p>
  </main>
{:else if session.kind === "language"}
  <main class="screen center">
    <p class="plain">
      {t("en", "language.ask")}<br />
      {t("ru", "language.ask")}<br />
      {t("uk", "language.ask")}<br />
      {t("md", "language.ask")}
    </p>
    <div class="langs">
      {#each locales as code (code)}
        <button class="lang" type="button" disabled={saving} onclick={() => pickLanguage(code)}>
          {languageLabel(code)}
        </button>
      {/each}
    </div>
    {#if saving}
      <p class="plain">{t("en", "common.saving")}</p>
    {/if}
    {#if gateError !== ""}
      <p class="plain error">{gateError}</p>
    {/if}
  </main>
{:else}
  <div class="shell">
    <main class="screen screen-enter">
      {#if nested && !platform.nativeBackButton()}
        <button class="back" type="button" onclick={() => goBack()}>
          <Icon name="back" size={20} />
          {t(locale, "common.back")}
        </button>
      {/if}
      <h1>{askingDiscard ? t(locale, "common.discard_ask") : title()}</h1>
      {#if askingDiscard}
        <div class="discard">
          <button class="ui-primary" type="button" onclick={() => discardDraft()}>
            {t(locale, "common.discard")}
          </button>
          <button class="ui-secondary" type="button" onclick={() => keepEditing()}>
            {t(locale, "common.keep_editing")}
          </button>
        </div>
      {/if}
      <div hidden={askingDiscard}>
      {#if ledgerError !== "" && tab !== "settings"}
        <p class="plain error">{ledgerError}</p>
        <button
          class="ui-secondary retry"
          type="button"
          onclick={() => session.kind === "ready" && refreshLedger(session.initData)}
        >
          {t(locale, "common.retry")}
        </button>
      {:else if !ledgerReady && tab !== "settings" && !nested}
        <div class="ledger-boot" aria-busy="true">
          <span class="skeleton hero-skel"></span>
          <span class="skeleton card-skel"></span>
          <span class="skeleton card-skel"></span>
        </div>
      {:else if screen.kind === "create"}
        <CreateBank
          bind:this={createForm}
          {locale}
          initData={session.initData}
          {banks}
          {lastCurrency}
          {platform}
          onCreated={(message) => afterWrite({ kind: "tabs" }, message)}
          onDirty={setDirty}
        />
      {:else if screen.kind === "bank" && openBank}
        <BankScreen
          {locale}
          initData={session.initData}
          bank={openBank}
          {platform}
          flash={notice}
          onChanged={() => refreshAfterWrite()}
          onAdd={() => openMoney(openBank.id, "add")}
          onSpend={() => openMoney(openBank.id, "spend")}
          onSet={() => openMoney(openBank.id, "set")}
          onTransfer={() => openTransfer(openBank.id)}
          onRename={() => {
            screen = { kind: "rename", id: openBank.id };
            syncChrome();
          }}
          onDelete={() => {
            screen = { kind: "delete", id: openBank.id };
            syncChrome();
          }}
        />
      {:else if screen.kind === "money" && openBank}
        <MoneyOp
          bind:this={moneyForm}
          {locale}
          initData={session.initData}
          bank={openBank}
          {lastCurrency}
          flow={screen.flow}
          {platform}
          onDone={(message) => afterWrite({ kind: "bank", id: openBank.id }, message ?? "")}
          onDirty={setDirty}
        />
      {:else if screen.kind === "transfer"}
        <Transfer
          bind:this={transferForm}
          {locale}
          initData={session.initData}
          {banks}
          {lastCurrency}
          fromID={screen.fromID}
          {platform}
          onDone={(message) => afterWrite(transferReturn, message ?? "")}
          onAdd={() => {
            const id = screen.kind === "transfer" ? (screen.fromID ?? banks[0]?.id) : undefined;
            if (id !== undefined) {
              openMoney(id, "add");
            }
          }}
          onCreate={openCreate}
          onDirty={setDirty}
        />
      {:else if screen.kind === "rename" && openBank}
        <RenameBank
          bind:this={renameForm}
          {locale}
          initData={session.initData}
          bank={openBank}
          {banks}
          {platform}
          onRenamed={(message) => afterWrite({ kind: "bank", id: openBank.id }, message)}
          onDirty={setDirty}
        />
      {:else if screen.kind === "delete" && openBank}
        <DeleteBank
          {locale}
          initData={session.initData}
          bank={openBank}
          {platform}
          onDeleted={(message) => afterWrite({ kind: "tabs" }, message)}
        />
      {:else if screen.kind === "automation" && openAutomation}
        <AutomationScreen
          {locale}
          automation={openAutomation}
          {banks}
          flash={notice}
          onRun={() => {
            screen = { kind: "automation-run", id: openAutomation.id };
            syncChrome();
          }}
          onReset={() => {
            screen = { kind: "automation-reset", id: openAutomation.id };
            syncChrome();
          }}
          onDelete={() => {
            screen = { kind: "automation-delete", id: openAutomation.id };
            syncChrome();
          }}
        />
      {:else if screen.kind === "automation-create" || (screen.kind === "automation-reset" && openAutomation)}
        <AutomationDraft
          bind:this={draftForm}
          {locale}
          initData={session.initData}
          {banks}
          {automations}
          {lastCurrency}
          mode={screen.kind === "automation-reset" ? "reset" : "create"}
          automation={screen.kind === "automation-reset" ? openAutomation : undefined}
          {platform}
          onDone={(message) => afterWrite({ kind: "tabs" }, message ?? "")}
          onCreateBank={openCreate}
          onDirty={setDirty}
        />
      {:else if screen.kind === "automation-run" && openAutomation}
        <AutomationRun
          bind:this={runForm}
          {locale}
          initData={session.initData}
          automation={openAutomation}
          {banks}
          {platform}
          onDone={(message) => afterWrite({ kind: "automation", id: openAutomation.id }, message ?? "")}
          onDirty={setDirty}
        />
      {:else if screen.kind === "automation-delete" && openAutomation}
        <DeleteAutomation
          bind:this={deleteAutomationForm}
          {locale}
          initData={session.initData}
          automation={openAutomation}
          {platform}
          onDeleted={(message) => afterWrite({ kind: "tabs" }, message)}
        />
      {:else if ledgerReady && tab === "home"}
        <Home
          {locale}
          {banks}
          {totals}
          onCreate={openCreate}
          onOpen={openBankScreen}
          onTransfer={() => openTransfer()}
          {notice}
        />
      {:else if ledgerReady && tab === "banks"}
        <Banks
          {locale}
          {banks}
          onCreate={openCreate}
          onOpen={openBankScreen}
          onTransfer={() => openTransfer()}
          {notice}
        />
      {:else if ledgerReady && tab === "automations"}
        <Automations
          {locale}
          {automations}
          {banks}
          {notice}
          onCreate={openAutomationCreate}
          onOpen={openAutomationScreen}
        />
      {:else if tab === "settings"}
        <Settings
          {locale}
          initData={session.initData}
          me={session.me}
          {platform}
          onLocale={applyLocale}
          onDirty={setDirty}
        />
      {/if}
      </div>
    </main>
    {#if !nested}
      <nav class="tabs" aria-label="Finbot">
        {#each tabs as item (item)}
          <button
            class={["tab", tab === item && "active"]}
            type="button"
            onclick={() => openTab(item)}
          >
            <Icon name={item} size={22} />
            {t(locale, `tab.${item}`)}
          </button>
        {/each}
      </nav>
    {/if}
  </div>
{/if}

<style>
  .shell,
  .boot,
  .center {
    width: 100%;
    max-width: var(--app-max);
    margin-inline: auto;
  }

  .shell {
    height: var(--app-height);
    min-height: var(--app-height);
    overflow: hidden;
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

  .boot,
  .ledger-boot {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .boot {
    height: var(--app-height);
    padding-top: calc(22px + var(--app-safe-top));
  }

  .title-skel {
    height: 28px;
    width: 38%;
  }

  .hero-skel {
    height: 112px;
    width: 100%;
    border-radius: var(--app-radius);
  }

  .card-skel {
    height: 76px;
    width: 100%;
    border-radius: var(--app-radius);
  }

  .center {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 16px;
    height: var(--app-height);
    overflow: auto;
    background: var(--app-secondary);
    padding-top: var(--app-safe-top);
    padding-bottom: var(--app-safe-bottom);
    padding-left: calc(20px + var(--app-safe-left));
    padding-right: calc(20px + var(--app-safe-right));
  }

  .back {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    min-height: 44px;
    margin: -8px 0 6px -8px;
    border: 0;
    padding: 8px;
    background: transparent;
    color: var(--app-link);
    font-weight: 650;
  }

  h1 {
    margin: 0 0 16px;
    font-size: 28px;
    font-weight: 700;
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

  .discard {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .retry {
    margin-top: 12px;
  }

  .langs {
    display: flex;
    flex-direction: column;
    overflow: hidden;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .lang {
    min-height: 48px;
    border: 0;
    border-bottom: 1px solid var(--app-line);
    padding: 12px 16px;
    background: transparent;
    color: var(--app-text);
    text-align: left;
    font-weight: 600;
  }

  .lang:last-child {
    border-bottom: 0;
  }

  .tabs {
    flex: none;
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 4px;
    padding: 6px 8px calc(8px + var(--app-safe-bottom));
    background: color-mix(in srgb, var(--app-bg) 88%, transparent);
    border-top: 1px solid var(--app-line);
    backdrop-filter: blur(16px);
  }

  .tab {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 3px;
    min-height: 52px;
    border: 0;
    background: transparent;
    color: var(--app-hint);
    padding: 6px 4px;
    border-radius: var(--app-radius-chip);
    font-size: 11px;
    font-weight: 600;
  }

  .tab.active {
    color: var(--app-link);
    background: color-mix(in srgb, var(--app-link) 12%, transparent);
  }
</style>
