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
    notice = "",
  }: {
    locale: Locale;
    banks: Bank[];
    totals: Total[];
    onCreate: () => void;
    onOpen: (id: number) => void;
    onTransfer: () => void;
    notice?: string;
  } = $props();

  const grouped = $derived(displayTotals(totals));
  const hero = $derived(grouped[0]);
  const rest = $derived(grouped.slice(1));
</script>

{#if notice !== ""}
  <p class="notice">{notice}</p>
{/if}
{#if banks.length === 0}
  <EmptyBanks {locale} {onCreate} />
{:else}
  <section class="totals">
    <h2>{t(locale, "home.total")}</h2>
    {#if hero}
      <p class="hero money">{formatMoney(hero.amount_cents, hero.currency)}</p>
    {/if}
    {#if rest.length > 0}
      <ul>
        {#each rest as row (row.currency)}
          <li class="money">{formatMoney(row.amount_cents, row.currency)}</li>
        {/each}
      </ul>
    {/if}
  </section>
  <div class="toolbar">
    <button class="ui-primary" type="button" onclick={onCreate}>{t(locale, "banks.create")}</button>
    <button class="ui-secondary" type="button" onclick={onTransfer}>{t(locale, "bank.transfer")}</button>
  </div>
  <h2 class="section">{t(locale, "home.banks")}</h2>
  <div class="cards">
    {#each banks as bank (bank.id)}
      <BankCard {bank} {locale} onOpen={() => onOpen(bank.id)} />
    {/each}
  </div>
{/if}

<style>
  .totals {
    margin: 0 0 16px;
    padding: 18px 16px 16px;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .totals h2,
  .section {
    margin: 0 0 8px;
    color: var(--app-hint);
    font-size: 13px;
    font-weight: 600;
    letter-spacing: 0.01em;
  }

  .section {
    margin: 18px 0 10px;
  }

  .hero {
    margin: 0;
    font-size: 36px;
    font-weight: 720;
    letter-spacing: -0.04em;
    line-height: 1.1;
  }

  .totals ul {
    margin: 10px 0 0;
    padding: 0;
    list-style: none;
  }

  .totals li {
    color: var(--app-hint);
    font-size: 15px;
    font-weight: 560;
    line-height: 1.4;
  }

  .toolbar {
    display: grid;
    grid-template-columns: 1.3fr 1fr;
    gap: 8px;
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
