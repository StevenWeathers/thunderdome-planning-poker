<script lang="ts">
  import { Check, Copy } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    url: string;
  }

  let { url }: Props = $props();

  const id = $props.id();
  let result = $state<'copied' | 'failed' | ''>('');

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      result = 'copied';
    } catch {
      result = 'failed';
    }
    setTimeout(() => (result = ''), 2000);
  }
</script>

<label for={id} class="mb-1 block text-sm font-semibold text-gray-700 dark:text-gray-200">{$LL.inviteLinkShare()}</label>
<div class="flex">
  <input
    {id}
    type="text"
    readonly
    value={url}
    class="w-full min-w-0 flex-1 rounded-s-md border border-gray-300 bg-gray-50 px-2 py-1 text-sm text-gray-700 dark:border-gray-500 dark:bg-gray-800 dark:text-gray-200"
  />
  <button
    type="button"
    onclick={copy}
    aria-label={$LL.inviteLinkCopy()}
    title={$LL.inviteLinkCopy()}
    class="rounded-e-md border border-s-0 border-gray-300 px-3 text-gray-600 hover:bg-gray-100 dark:border-gray-500 dark:text-gray-300 dark:hover:bg-gray-600"
  >
    {#if result === 'copied'}
      <Check class="h-4 w-4 text-green-700 dark:text-lime-400" />
    {:else}
      <Copy class="h-4 w-4" />
    {/if}
  </button>
</div>
<p class="text-sm text-gray-600 dark:text-gray-300" role="status">
  {#if result === 'copied'}{$LL.inviteLinkCopySuccess()}{:else if result === 'failed'}{$LL.inviteLinkCopyFailure()}{/if}
</p>
