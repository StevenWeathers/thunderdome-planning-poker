<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { WikiPageSummary } from '../../types/wiki';

  interface Props {
    /** every page of the wiki, in order among their siblings */
    pages: WikiPageSummary[];
    /** the page being moved, which goes with those below it */
    pageId: string;
    /** the page under which to put it, null for the top */
    onMove: (parentId: string | null) => void;
    onClose: () => void;
  }

  let { pages, pageId, onMove, onClose }: Props = $props();

  let search = $state('');
  let searchInput: { focus: () => void } | undefined;

  const current = $derived(pages.find(other => other.id === pageId)?.parentId ?? null);

  // the pages in reading order, but not the one being moved or those below it, which it can't go under
  const places = $derived.by(() => {
    const found: { page: WikiPageSummary; depth: number }[] = [];
    const walk = (parentId: string | null, depth: number) => {
      for (const other of pages.filter(next => next.parentId === parentId && next.id !== pageId)) {
        found.push({ page: other, depth });
        walk(other.id, depth + 1);
      }
    };
    walk(null, 0);

    return found;
  });
  const needle = $derived(search.trim().toLowerCase());
  const shown = $derived(needle ? places.filter(place => place.page.title.toLowerCase().includes(needle)) : places);

  const optionClass =
    'flex w-full items-center gap-1 rounded px-2 py-1 text-start hover:bg-gray-200 disabled:cursor-not-allowed disabled:opacity-60 dark:hover:bg-gray-700';

  onMount(() => searchInput?.focus());
</script>

<Modal closeModal={onClose} ariaLabel={$LL.wikiMoveTo()} widthClasses="md:w-1/2">
  <div class="space-y-4 text-gray-800 dark:text-gray-200">
    <h2 class="text-xl font-semibold">{$LL.wikiMoveTo()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiMoveToHint()}</p>

    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="wikiMoveToSearch">
        {$LL.wikiMoveToSearch()}
      </label>
      <TextInput id="wikiMoveToSearch" bind:this={searchInput} bind:value={search} autocomplete="off" />
    </div>

    <ul class="max-h-80 overflow-y-auto" data-testid="wiki-move-places">
      {#if !needle}
        <li>
          <button
            type="button"
            class={optionClass}
            disabled={current === null}
            data-testid="wiki-move-top"
            onclick={() => onMove(null)}
          >
            <span class="font-semibold">{$LL.wikiMoveToTop()}</span>
            {#if current === null}<span class="text-sm text-gray-500">({$LL.wikiMoveToCurrent()})</span>{/if}
          </button>
        </li>
      {/if}
      {#each shown as place (place.page.id)}
        <li>
          <button
            type="button"
            class={optionClass}
            style="padding-inline-start: {(needle ? 0 : place.depth) * 1.25 + 0.5}rem"
            disabled={place.page.id === current}
            onclick={() => onMove(place.page.id)}
          >
            {#if place.page.icon}<span aria-hidden="true">{place.page.icon}</span>{/if}
            <span class="break-words">{place.page.title}</span>
            {#if place.page.id === current}
              <span class="text-sm text-gray-500">({$LL.wikiMoveToCurrent()})</span>
            {/if}
          </button>
        </li>
      {:else}
        {#if needle}
          <li class="px-2 py-1 text-gray-500 dark:text-gray-400">{$LL.wikiMoveToNone()}</li>
        {/if}
      {/each}
    </ul>

    <div class="text-end">
      <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
    </div>
  </div>
</Modal>
