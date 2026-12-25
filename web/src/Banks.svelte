<script lang="ts">
  import BankCard from "./BankCard.svelte";
  import EmptyBanks from "./EmptyBanks.svelte";
  import type { Bank } from "./lib/api";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";

  let {
    locale,
    banks,
    onCreate,
    onOpen,
    onTransfer,
    notice = "",
  }: {
    locale: Locale;
    banks: Bank[];
    onCreate: () => void;
    onOpen: (id: number) => void;
    onTransfer: () => void;
    notice?: string;
  } = $props();
</script>

{#if notice !== ""}
  <p class="notice">{notice}</p>
{/if}
{#if banks.length === 0}
  <EmptyBanks {locale} {onCreate} />
{:else}
  <div class="toolbar">
    <button class="ui-primary" type="button" onclick={onCreate}>{t(locale, "banks.create")}</button>
    <button class="ui-secondary" type="button" onclick={onTransfer}>{t(locale, "bank.transfer")}</button>
  </div>
  <div class="cards">
    {#each banks as bank (bank.id)}
      <BankCard {bank} {locale} onOpen={() => onOpen(bank.id)} />
    {/each}
  </div>
{/if}

<style>
  .toolbar {
    display: grid;
    grid-template-columns: 1.3fr 1fr;
    gap: 8px;
    margin: 0 0 14px;
  }

  .cards {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .notice {
    margin: 0 0 12px;
    color: var(--app-hint);
    line-height: 1.45;
  }
</style>
