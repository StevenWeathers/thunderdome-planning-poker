<script lang="ts">
  import type { Snippet } from 'svelte';

  // the search form over a list of cards
  interface Props {
    search: string;
    searchLabel: string;
    onSearch?: () => void;
    favoritesOnly: boolean;
    favoritesLabel: string;
    searchTestid?: string;
    favoritesTestid?: string;
    /** more to filter by, between the search field and the favorites */
    children?: Snippet;
  }

  let {
    search = $bindable(),
    searchLabel,
    onSearch,
    favoritesOnly = $bindable(),
    favoritesLabel,
    searchTestid,
    favoritesTestid,
    children,
  }: Props = $props();
</script>

<div role="search" class="mb-4 flex flex-wrap items-center gap-3 rounded-lg bg-white p-3 shadow dark:bg-gray-800">
  <input
    type="search"
    class="min-w-0 flex-1 rounded border border-gray-300 bg-white px-3 py-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
    maxlength="100"
    aria-label={searchLabel}
    placeholder={searchLabel}
    bind:value={search}
    oninput={onSearch}
    data-testid={searchTestid}
  />
  {@render children?.()}
  <label class="flex items-center gap-1">
    <input type="checkbox" bind:checked={favoritesOnly} data-testid={favoritesTestid} />
    {favoritesLabel}
  </label>
</div>
