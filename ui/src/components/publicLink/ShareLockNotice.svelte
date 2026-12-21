<script lang="ts">
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    reason: string;
    /** what the lock stops, when that isn't a public link */
    title?: string;
  }

  let { reason, title }: Props = $props();
</script>

<div
  class="space-y-1 rounded border border-red-400 bg-red-50 p-3 text-sm text-red-900 dark:border-red-500 dark:bg-red-950 dark:text-red-100"
  role="alert"
  data-testid="share-locked"
>
  <p class="font-bold">{title ?? $LL.shareLocked()}</p>
  <p class="break-words">{$LL.shareLockedReason({ reason })}</p>
  <a class="underline" href={appRoutes.support}>{$LL.shareLockedContest()}</a>
</div>
