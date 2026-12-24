<script lang="ts">
  import BankCard from "./BankCard.svelte";
  import EmptyBanks from "./EmptyBanks.svelte";
  import type { Bank } from "./lib/api";
  import type { Locale } from "./lib/locale";

  let { locale, banks }: { locale: Locale; banks: Bank[] } = $props();
</script>

{#if banks.length === 0}
  <EmptyBanks {locale} />
{:else}
  <div class="cards">
    {#each banks as bank (bank.id)}
      <BankCard {bank} {locale} />
    {/each}
  </div>
{/if}

<style>
  .cards {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
</style>
