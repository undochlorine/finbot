<script lang="ts">
  import BankCard from "./BankCard.svelte";
  import { patchBank, type Bank } from "./lib/api";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import type { Platform } from "./lib/platform";

  let {
    locale,
    initData,
    bank,
    platform,
    onChanged,
    onAdd,
    onSpend,
    onSet,
    onTransfer,
    onRename,
    onDelete,
  }: {
    locale: Locale;
    initData: string;
    bank: Bank;
    platform: Platform;
    onChanged: () => Promise<void>;
    onAdd: () => void;
    onSpend: () => void;
    onSet: () => void;
    onTransfer: () => void;
    onRename: () => void;
    onDelete: () => void;
  } = $props();

  let error = $state("");
  let saving = $state(false);

  async function toggle() {
    if (saving) {
      return;
    }
    saving = true;
    error = "";
    try {
      await patchBank(initData, bank.id, { include_in_total: !bank.include_in_total });
      platform.haptic("light");
      await onChanged();
    } catch {
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }
</script>

<section class="detail">
  <BankCard {bank} {locale} />
  <div class="actions">
    <button class="choice" type="button" onclick={onAdd}>{t(locale, "bank.add")}</button>
    <button class="choice" type="button" onclick={onSpend}>{t(locale, "bank.spend")}</button>
    <button class="choice" type="button" onclick={onSet}>{t(locale, "bank.set")}</button>
    <button class="choice" type="button" onclick={onTransfer}>{t(locale, "bank.transfer")}</button>
    <button class="choice" type="button" onclick={onRename}>{t(locale, "bank.rename")}</button>
    <button class="choice" type="button" disabled={saving} onclick={() => toggle()}>
      {t(locale, "bank.toggle")}
    </button>
    <button class="choice danger" type="button" onclick={onDelete}>{t(locale, "bank.delete")}</button>
  </div>
  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}
</section>

<style>
  .detail {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .actions {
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
    font-weight: 650;
    text-align: left;
  }

  .danger {
    background: color-mix(in srgb, var(--app-destructive) 18%, var(--app-section));
    color: var(--app-destructive);
  }

  .error {
    margin: 0;
    color: var(--app-destructive);
  }
</style>
