<script lang="ts">
  import { Flag } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ItemFlag } from '../../types/workitem';

  interface Props {
    flag: ItemFlag | null;
    /** an archived item, or one a viewer looks at, keeps its flag as it is, so the icon only tells of it */
    readOnly?: boolean;
    /** opens the dialog where the flag is cleared */
    onOpen?: () => void;
  }

  let { flag, readOnly = false, onOpen = () => {} }: Props = $props();

  const label = $derived(flag?.reason ? `${$LL.workItemFlagged()}: ${flag.reason}` : $LL.workItemFlagged());
  const iconClass = 'h-5 w-5 text-amber-600 dark:text-amber-400';
</script>

{#if flag}
  {#if readOnly}
    <span class="mt-1 shrink-0" role="img" aria-label={label} title={label} data-testid="item-flag">
      <Flag class={iconClass} fill="currentColor" aria-hidden="true" />
    </span>
  {:else}
    <button
      type="button"
      class="mt-1 shrink-0 rounded p-0.5 hover:bg-amber-100 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-amber-950"
      aria-label={label}
      aria-haspopup="dialog"
      title={label}
      data-testid="item-flag"
      onclick={onOpen}
    >
      <Flag class={iconClass} fill="currentColor" aria-hidden="true" />
    </button>
  {/if}
{/if}
