<script lang="ts">
  import { Ban } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
</script>

<span
  class="inline-flex items-center gap-1 whitespace-nowrap rounded bg-red-100 px-1.5 text-xs font-semibold uppercase text-red-800 dark:bg-red-900 dark:text-red-200"
  data-testid="item-blocked"
>
  <Ban class="h-3 w-3" aria-hidden="true" />
  {$LL.workItemBlocked()}
</span>
