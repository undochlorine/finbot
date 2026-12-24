<script lang="ts">
  import BankCard from "./BankCard.svelte";
  import EmptyBanks from "./EmptyBanks.svelte";
  import type { Bank, Total } from "./lib/api";
  import { t } from "./lib/i18n";
  import { displayTotals } from "./lib/ledger";
  import type { Locale } from "./lib/locale";
  import { formatMoney } from "./lib/money";

  let {
    locale,
    banks,
    totals,
    onCreate,
    onOpen,
    onTransfer,
  }: {
    locale: Locale;
    banks: Bank[];
    totals: Total[];
    onCreate: () => void;
    onOpen: (id: number) => void;
    onTransfer: () => void;
  } = $props();

  const grouped = $derived(displayTotals(totals));
</script>

{#if banks.length === 0}
  <EmptyBanks {locale} {onCreate} />
{:else}
  <section class="totals">
    <h2>{t(locale, "home.total")}</h2>
    <ul>
      {#each grouped as row (row.currency)}
        <li class="money">{formatMoney(row.amount_cents, row.currency)}</li>
      {/each}
    </ul>
  </section>
  <button class="create" type="button" onclick={onCreate}>{t(locale, "banks.create")}</button>
  <button class="create" type="button" onclick={onTransfer}>{t(locale, "bank.transfer")}</button>
  <div class="cards">
    {#each banks as bank (bank.id)}
      <BankCard {bank} {locale} onOpen={() => onOpen(bank.id)} />
    {/each}
  </div>
{/if}

<style>
  .totals {
    margin: 0 0 14px;
    padding: 16px 16px 14px;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .totals h2 {
    margin: 0 0 8px;
    color: var(--app-hint);
    font-size: 13px;
    font-weight: 600;
    letter-spacing: 0.01em;
  }

  .totals ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .totals li {
    font-size: 28px;
    font-weight: 700;
    line-height: 1.2;
  }

  .totals li + li {
    margin-top: 4px;
    font-size: 22px;
    font-weight: 650;
  }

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
