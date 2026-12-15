<script lang="ts">
  import { Ban } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { LinkedItem } from '../../types/workitem';

  interface Props {
    /** the unfinished items that block it, named when known */
    by?: LinkedItem[];
  }

  let { by = [] }: Props = $props();

  // the first few are named, a restricted one by its key alone
  const shown = 2;
  const names = $derived(by.slice(0, shown).map(blocker => blocker.itemKey));
  const more = $derived(Math.max(0, by.length - shown));
  const label = $derived(
    names.length === 0 ? '' : `${$LL.workItemBlockedBy({ keys: names.join(', ') })}${more > 0 ? ` +${more}` : ''}`,
  );
  const title = $derived(
    by.map(blocker => (blocker.restricted ? blocker.itemKey : `${blocker.itemKey} ${blocker.title}`)).join('\n'),
  );
</script>

<span
  class="inline-flex items-center gap-1 whitespace-nowrap rounded bg-red-100 px-1.5 text-xs font-semibold uppercase text-red-800 dark:bg-red-900 dark:text-red-200"
  data-testid="item-blocked"
  title={title || undefined}
>
  <Ban class="h-3 w-3" aria-hidden="true" />
  {label || $LL.workItemBlocked()}
</span>
