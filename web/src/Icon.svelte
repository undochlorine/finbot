<script lang="ts">
  let { name, size = 22 }: { name: string; size?: number } = $props();
</script>

<svg
  class="icon"
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="1.8"
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
>
  {#if name === "home"}
    <path d="M4 10.5 12 4l8 6.5V20a1 1 0 0 1-1 1h-5v-6H10v6H5a1 1 0 0 1-1-1z" />
  {:else if name === "banks"}
    <rect x="3.5" y="7" width="17" height="12" rx="2" />
    <path d="M3.5 11h17M8 7V5.8A1.8 1.8 0 0 1 9.8 4h4.4A1.8 1.8 0 0 1 16 5.8V7" />
  {:else if name === "automations"}
    <path d="M4 7h10M4 12h16M4 17h10" />
    <circle cx="18" cy="7" r="2" />
    <circle cx="8" cy="17" r="2" />
  {:else if name === "settings"}
    <circle cx="12" cy="12" r="3" />
    <path
      d="M12 3.5v2.2M12 18.3v2.2M4.9 6.5l1.6 1.6M17.5 16l1.6 1.6M3.5 12h2.2M18.3 12h2.2M4.9 17.5l1.6-1.6M17.5 8l1.6-1.6"
    />
  {:else if name === "chevron"}
    <path d="m9 6 6 6-6 6" />
  {:else if name === "back"}
    <path d="m15 6-6 6 6 6" />
  {:else if name === "add"}
    <path d="M12 5v14M5 12h14" />
  {:else if name === "spend"}
    <path d="M5 12h14" />
  {:else if name === "set"}
    <path d="M5 9h14M5 15h14" />
  {:else if name === "transfer"}
    <path d="M7 7h11l-3-3M17 17H6l3 3" />
  {:else if name === "check"}
    <path d="m5 12 5 5 9-10" />
  {:else if name === "plus"}
    <path d="M12 5v14M5 12h14" />
  {/if}
</svg>

<style>
  .icon {
    display: block;
    flex: none;
  }
</style>
