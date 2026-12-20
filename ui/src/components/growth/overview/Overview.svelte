<script lang="ts" generics="T">
  import { onMount, type Snippet } from 'svelte';
  import LL from '../../../i18n/i18n-svelte';

  interface Props {
    load: () => Promise<T>;
    children: Snippet<[T]>;
  }

  let { load, children }: Props = $props();

  let found = $state.raw<{ data: T } | null>(null);
  let failed = $state(false);

  onMount(() => {
    load().then(
      data => (found = { data }),
      () => (failed = true),
    );
  });
</script>

<div class="mt-2 space-y-1 text-sm text-gray-700 dark:text-gray-300">
  {#if failed}
    <p class="text-gray-500 dark:text-gray-400">{$LL.myGrowthLoadError()}</p>
  {:else if found}
    {@render children(found.data)}
  {/if}
</div>
