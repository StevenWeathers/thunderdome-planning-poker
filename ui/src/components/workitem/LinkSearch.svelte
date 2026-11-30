<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { LinkedItem } from '../../types/workitem';

  interface Props {
    projectPrefix: string;
    itemId: string;
    projectId: string;
    id: string;
    onSelect: (item: LinkedItem) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { projectPrefix, itemId, projectId, id, onSelect, xfetch, notifications }: Props = $props();

  // there are far too many items to list, so they are searched on the server
  let query = $state('');
  let results = $state<LinkedItem[]>([]);
  let active = $state(0);
  let searched = $state(false);

  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older search must not replace a newer one
  let request = 0;

  function search(term: string) {
    const current = ++request;
    xfetch(`${projectPrefix}/items/${itemId}/link-candidates?${new URLSearchParams({ search: term })}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          results = result.data;
          active = 0;
          searched = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemLinkError());
      });
  }

  function handleInput(event: Event) {
    query = (event.target as HTMLInputElement).value;
    clearTimeout(timer);
    timer = setTimeout(() => search(query.trim()), 200);
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      if (results.length) {
        active = (active + (event.key === 'ArrowDown' ? 1 : results.length - 1)) % results.length;
      }
    } else if (event.key === 'Enter') {
      event.preventDefault();
      if (results[active]) {
        onSelect(results[active]);
      }
    }
  }

  onMount(() => search(''));
  onDestroy(() => clearTimeout(timer));
</script>

<div>
  <TextInput
    {id}
    value={query}
    role="combobox"
    aria-label={$LL.workItemLinkItem()}
    aria-expanded={results.length > 0}
    aria-controls="{id}-list"
    aria-autocomplete="list"
    aria-activedescendant={results[active] ? `${id}-${results[active].id}` : undefined}
    autocomplete="off"
    placeholder={$LL.workItemLinkSearch()}
    oninput={handleInput}
    onkeydown={handleKey}
  />
  <ul
    id="{id}-list"
    role="listbox"
    aria-label={$LL.workItemLinkItem()}
    class="mt-1 max-h-60 overflow-y-auto rounded-lg border border-gray-300 bg-white dark:border-gray-600 dark:bg-gray-800"
    class:hidden={results.length === 0}
  >
    {#each results as item, index (item.id)}
      <!-- the keyboard works through the input above, which keeps the focus -->
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <li
        id="{id}-{item.id}"
        role="option"
        aria-selected={index === active}
        class="cursor-pointer break-words px-3 py-2 {index === active ? 'bg-indigo-100 dark:bg-indigo-900' : ''}"
        onmousedown={event => event.preventDefault()}
        onmouseenter={() => (active = index)}
        onclick={() => onSelect(item)}
      >
        <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
        {item.title}
        {#if item.projectId !== projectId}
          <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">{item.projectName}</span>
        {/if}
      </li>
    {/each}
  </ul>
  {#if searched && results.length === 0}
    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400" role="status">{$LL.workItemLinkNone()}</p>
  {:else if results.length === 20}
    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.workItemLinkMore()}</p>
  {/if}
</div>
