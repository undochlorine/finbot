<script lang="ts">
  import Icon from "./Icon.svelte";
  import type { Bank } from "./lib/api";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import { formatMoney, sortBalances } from "./lib/money";

  let {
    bank,
    locale,
    onOpen,
    detail = false,
  }: { bank: Bank; locale: Locale; onOpen?: () => void; detail?: boolean } = $props();

  const included = $derived(bank.include_in_total);
  const header = $derived(
    t(locale, included ? "bank.header_included" : "bank.header_excluded", { name: bank.name }),
  );
  const badge = $derived(t(locale, included ? "bank.in_total" : "bank.not_in_total"));
  const balances = $derived(sortBalances(bank.balances));
  const primary = $derived(balances[0]);
  const rest = $derived(balances.slice(1));
</script>

{#if onOpen}
  <button class={["card", !included && "excluded"]} type="button" aria-label={header} onclick={onOpen}>
    <div class="top">
      <div class="who">
        <h2>{bank.name}</h2>
        {#if !included}
          <span class="badge">{badge}</span>
        {/if}
      </div>
      {#if primary}
        <p class="hero money">{formatMoney(primary.amount_cents, primary.currency)}</p>
      {/if}
      <Icon name="chevron" size={18} />
    </div>
    {#if rest.length > 0}
      <ul>
        {#each rest as row (row.currency)}
          <li class="money">{formatMoney(row.amount_cents, row.currency)}</li>
        {/each}
      </ul>
    {/if}
  </button>
{:else}
  <article class={["card", "detail", !included && "excluded"]} aria-label={header}>
    {#if !detail}
      <header>
        <h2>{bank.name}</h2>
        {#if !included}
          <span class="badge">{badge}</span>
        {/if}
      </header>
    {:else if !included}
      <span class="badge">{badge}</span>
    {/if}
    {#if balances.length > 0}
      <ul class="stack">
        {#each balances as row, index (row.currency)}
          <li class={["money", index === 0 && "lead"]}>{formatMoney(row.amount_cents, row.currency)}</li>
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

  .top {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .who {
    flex: 1;
    min-width: 0;
  }

  header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  h2 {
    margin: 0;
    font-size: 16px;
    font-weight: 650;
    letter-spacing: -0.02em;
    line-height: 1.25;
  }

  .hero {
    margin: 0;
    font-size: 20px;
    font-weight: 700;
    line-height: 1.2;
  }

  .badge {
    display: inline-block;
    margin-top: 6px;
    padding: 3px 8px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--app-hint) 16%, transparent);
    color: var(--app-hint);
    font-size: 12px;
    font-weight: 600;
    line-height: 1.3;
  }

  ul {
    margin: 10px 0 0;
    padding: 0;
    list-style: none;
  }

  li {
    padding: 2px 0;
    color: var(--app-hint);
    font-size: 14px;
    font-weight: 560;
    line-height: 1.35;
  }

  .stack {
    margin-top: 4px;
  }

  .stack li {
    color: var(--app-text);
    font-size: 16px;
  }

  .stack .lead {
    font-size: 32px;
    font-weight: 720;
    letter-spacing: -0.04em;
    line-height: 1.15;
    margin-bottom: 4px;
  }
</style>
