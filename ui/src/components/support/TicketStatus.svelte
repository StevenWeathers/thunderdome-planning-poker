<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { Check, Clock } from '@lucide/svelte';

  interface Props {
    resolved: boolean;
  }

  let { resolved }: Props = $props();
</script>

{#if resolved}
  <span
    class="inline-flex items-center gap-1 rounded-full px-3 py-1 text-sm font-medium bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-200"
  >
    <Check class="w-4 h-4" />{$LL.supportTicketResolved()}
  </span>
{:else}
  <span
    class="inline-flex items-center gap-1 rounded-full px-3 py-1 text-sm font-medium bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200"
  >
    <Clock class="w-4 h-4" />{$LL.supportTicketOpen()}
  </span>
{/if}
