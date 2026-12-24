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
  }: {
    locale: Locale;
    banks: Bank[];
    onCreate: () => void;
    onOpen: (id: number) => void;
    onTransfer: () => void;
  } = $props();
</script>

{#if banks.length === 0}
  <EmptyBanks {locale} {onCreate} />
{:else}
  <button class="create" type="button" onclick={onCreate}>{t(locale, "banks.create")}</button>
  <button class="create" type="button" onclick={onTransfer}>{t(locale, "bank.transfer")}</button>
  <div class="cards">
    {#each banks as bank (bank.id)}
      <BankCard {bank} {locale} onOpen={() => onOpen(bank.id)} />
    {/each}
  </div>
{/if}

<style>
  .create {
    display: block;
    width: 100%;
    margin: 0 0 12px;
    border: 0;
    border-radius: 14px;
    padding: 12px 16px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
  }

  .cards {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
</style>
