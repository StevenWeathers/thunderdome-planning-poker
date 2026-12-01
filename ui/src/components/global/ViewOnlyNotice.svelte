<script lang="ts">
  import { Eye } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
</script>

<p
  class="mb-3 flex items-center gap-2 rounded-lg border border-blue-300 bg-blue-50 px-4 py-3 text-blue-900 dark:border-blue-700 dark:bg-blue-950 dark:text-blue-200 print:hidden"
  data-testid="view-only"
>
  <Eye class="h-5 w-5 shrink-0" aria-hidden="true" />
  {$LL.viewOnlyNotice()}
</p>
