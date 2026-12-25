<script lang="ts">
  import BankCard from "./BankCard.svelte";
  import Icon from "./Icon.svelte";
  import { patchBank, type Bank } from "./lib/api";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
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
    flash = "",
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
    flash?: string;
  } = $props();

  let error = $state("");
  let notice = $state("");
  $effect(() => {
    if (flash !== "") {
      notice = flash;
    }
  });
  let saving = $state(false);
  const submitKey = new SubmitKey();
  const toggleLabel = $derived(t(locale, bank.include_in_total ? "bank.exclude" : "bank.toggle"));

  async function toggle() {
    if (saving) {
      return;
    }
    saving = true;
    error = "";
    notice = "";
    try {
      const include = !bank.include_in_total;
      await patchBank(
        initData,
        bank.id,
        { include_in_total: include },
        submitKey.take(submitFingerprint({ include })),
      );
      submitKey.succeed();
      platform.haptic("light");
      await onChanged();
      notice = t(locale, include ? "bank.toggled_included" : "bank.toggled_excluded", { name: bank.name });
    } catch {
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }
</script>

<section class="detail">
  <BankCard {bank} {locale} detail />
  <div class="money-grid">
    <button class="tile" type="button" onclick={onAdd}>
      <Icon name="add" size={20} />
      {t(locale, "bank.add")}
    </button>
    <button class="tile" type="button" onclick={onSpend}>
      <Icon name="spend" size={20} />
      {t(locale, "bank.spend")}
    </button>
    <button class="tile quiet" type="button" onclick={onSet}>
      <Icon name="set" size={20} />
      {t(locale, "bank.set")}
    </button>
    <button class="tile quiet" type="button" onclick={onTransfer}>
      <Icon name="transfer" size={20} />
      {t(locale, "bank.transfer")}
    </button>
  </div>
  <div class="manage">
    <button class="ui-quiet" type="button" onclick={onRename}>
      {t(locale, "bank.rename")}
      <Icon name="chevron" size={16} />
    </button>
    <button class="ui-quiet" type="button" disabled={saving} onclick={() => toggle()}>
      {toggleLabel}
      <Icon name="chevron" size={16} />
    </button>
    <button class="ui-quiet danger" type="button" onclick={onDelete}>
      {t(locale, "bank.delete")}
    </button>
  </div>
  {#if notice !== ""}
    <p class="notice">{notice}</p>
  {/if}
  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}
</section>

<style>
  .detail {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .money-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }

  .tile {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
    min-height: 76px;
    border: 0;
    border-radius: var(--app-radius);
    padding: 14px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
    text-align: left;
  }

  .tile.quiet {
    background: var(--app-section);
    color: var(--app-text);
    border: 1px solid var(--app-line);
    box-shadow: var(--app-shadow);
  }

  .manage {
    display: flex;
    flex-direction: column;
    padding: 4px 12px;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .manage :global(.ui-quiet:last-child) {
    border-bottom: 0;
  }

  .danger {
    color: var(--app-destructive);
  }

  .notice {
    margin: 0;
    color: var(--app-hint);
  }

  .error {
    margin: 0;
    color: var(--app-destructive);
  }
</style>
