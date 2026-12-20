<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { Check } from '@lucide/svelte';

  interface Props {
    resolution: string;
  }

  let { resolution }: Props = $props();
</script>

<section
  class="rounded-lg border border-emerald-300 bg-emerald-50 dark:border-emerald-700 dark:bg-emerald-900/30 p-6 text-gray-900 dark:text-gray-100"
>
  <h2 class="flex items-center gap-2 text-lg font-semibold mb-2">
    <Check class="w-5 h-5" />{$LL.supportTicketResolution()}
  </h2>
  <p class="whitespace-pre-line break-words">{resolution}</p>
</section>
