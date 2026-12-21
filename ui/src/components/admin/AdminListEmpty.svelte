<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';

  interface Props {
    message: string;
    /** whether a search or filter is what could be hiding everything */
    filtered: boolean;
    onClear: () => void;
  }

  let { message, filtered, onClear }: Props = $props();
</script>

<div class="p-8 flex flex-col items-center gap-4 text-center text-gray-500 dark:text-gray-400">
  <p>{message}</p>
  {#if filtered}
    <HollowButton onClick={onClear} color="blue">{$LL.adminClearSearch()}</HollowButton>
  {/if}
</div>
