<script lang="ts">
  import Checkbox from '../forms/Checkbox.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    checked?: boolean;
  }

  let { checked = $bindable(false) }: Props = $props();
</script>

<div>
  <Checkbox bind:checked id="anonymousItems" name="anonymousItems" label={$LL.retroAnonymousItemsLabel()} />
  <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.retroAnonymousItemsHelp()}</p>
</div>
