<script lang="ts">
  import type { Bank } from "./lib/api";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import { formatMoney, sortBalances } from "./lib/money";

  let { bank, locale, onOpen }: { bank: Bank; locale: Locale; onOpen?: () => void } = $props();

  const included = $derived(bank.include_in_total);
  const header = $derived(
    t(locale, included ? "bank.header_included" : "bank.header_excluded", { name: bank.name }),
  );
  const badge = $derived(t(locale, included ? "bank.in_total" : "bank.not_in_total"));
  const balances = $derived(sortBalances(bank.balances));
</script>

{#if onOpen}
  <button class={["card", !included && "excluded"]} type="button" aria-label={header} onclick={onOpen}>
    <header>
      <h2>{bank.name}</h2>
      <span class="badge">{badge}</span>
    </header>
    {#if balances.length > 0}
      <ul>
        {#each balances as row (row.currency)}
          <li class="money">{formatMoney(row.amount_cents, row.currency)}</li>
        {/each}
      </ul>
    {/if}
  </button>
{:else}
  <article class={["card", !included && "excluded"]} aria-label={header}>
    <header>
      <h2>{bank.name}</h2>
      <span class="badge">{badge}</span>
    </header>
    {#if balances.length > 0}
      <ul>
        {#each balances as row (row.currency)}
          <li class="money">{formatMoney(row.amount_cents, row.currency)}</li>
        {/each}
      </ul>
    {/if}
  </article>
{/if}

<style>
  .card {
    display: block;
    width: 100%;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
    padding: 14px 16px 12px;
    color: inherit;
    text-align: left;
    font: inherit;
  }

  .card.excluded {
    background: color-mix(in srgb, var(--app-section) 82%, var(--app-secondary));
  }

  header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  h2 {
    margin: 0;
    font-size: 17px;
    font-weight: 650;
    letter-spacing: -0.02em;
    line-height: 1.25;
  }

  .badge {
    flex: none;
    margin-top: 1px;
    padding: 3px 8px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--app-link) 12%, transparent);
    color: var(--app-link);
    font-size: 12px;
    font-weight: 600;
    line-height: 1.3;
  }

  .excluded .badge {
    background: color-mix(in srgb, var(--app-hint) 16%, transparent);
    color: var(--app-hint);
  }

  ul {
    margin: 12px 0 0;
    padding: 10px 0 0;
    border-top: 1px solid var(--app-line);
    list-style: none;
  }

  li {
    padding: 3px 0;
    font-size: 16px;
    font-weight: 560;
    line-height: 1.35;
  }
</style>
