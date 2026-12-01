<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import FoundItemRow from '../workitem/FoundItemRow.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { itemPath, modalItem, openItem, parseItemPath } from '../workitem/itemModal';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemSearchResult } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    toggleClose: () => void;
  }

  let { xfetch, router, notifications, toggleClose }: Props = $props();

  const LIMIT = 20;
  const listId = $props.id();

  let query = $state('');
  let results = $state<ItemSearchResult[]>([]);
  let count = $state(0);
  // what the results shown are for, empty before the first answer
  let answered = $state('');
  let active = $state(0);
  let input: any;

  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older search must not replace a newer one
  let request = 0;

  function search(term: string) {
    const current = ++request;
    if (!term) {
      results = [];
      answered = '';
      return;
    }

    xfetch(`/api/users/${$user.id}/item-search?${new URLSearchParams({ q: term, limit: String(LIMIT) })}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          results = result.data;
          count = result.meta?.count ?? results.length;
          answered = term;
          active = 0;
        }
      })
      .catch(() => {
        notifications.danger($LL.itemSearchError());
      });
  }

  function handleInput(event: Event) {
    query = (event.target as HTMLInputElement).value;
    clearTimeout(timer);
    timer = setTimeout(() => search(query.trim()), 250);
  }

  function open(item: ItemSearchResult) {
    toggleClose();
    const ref = { projectId: item.projectId, itemId: item.id };
    // from an item's own page the next one gets a page too
    if (parseItemPath(window.location.pathname) && !modalItem(window.location.search)) {
      router.route(itemPath(ref));
    } else {
      openItem(ref);
    }
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      if (results.length) {
        active = (active + (event.key === 'ArrowDown' ? 1 : results.length - 1)) % results.length;
        document.getElementById(`${listId}-${results[active].id}`)?.scrollIntoView({ block: 'nearest' });
      }
    } else if (event.key === 'Enter') {
      event.preventDefault();
      if (results[active]) {
        open(results[active]);
      }
    }
  }

  const noteFor = ({ matchedIn }: ItemSearchResult) => {
    if (matchedIn === 'reference') {
      return $LL.workItemReferenceId();
    }

    return matchedIn === 'comment' ? $LL.itemSearchInComment() : $LL.itemSearchInDescription();
  };

  onMount(() => input?.focus());
  onDestroy(() => clearTimeout(timer));
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.itemSearchOpen()} widthClasses="md:w-2/3">
  <div class="space-y-3 text-gray-800 dark:text-gray-200">
    <!-- also keeps the dialog's close button clear of the input -->
    <h2 class="pe-8 text-xl font-semibold dark:text-white">{$LL.itemSearchOpen()}</h2>
    <TextInput
      bind:this={input}
      value={query}
      type="search"
      role="combobox"
      aria-label={$LL.itemSearchOpen()}
      aria-expanded={results.length > 0}
      aria-controls={listId}
      aria-autocomplete="list"
      aria-activedescendant={results[active] ? `${listId}-${results[active].id}` : undefined}
      autocomplete="off"
      maxlength={200}
      placeholder={$LL.itemSearchPlaceholder()}
      oninput={handleInput}
      onkeydown={handleKey}
    />

    <ul id={listId} role="listbox" aria-label={$LL.itemSearchOpen()} class="max-h-96 overflow-y-auto">
      {#each results as result, index (result.id)}
        <!-- the keyboard works through the input above, which keeps the focus -->
        <li
          id="{listId}-{result.id}"
          role="option"
          aria-selected={index === active}
          class="rounded-lg px-3 py-2 {index === active ? 'bg-indigo-50 dark:bg-indigo-900/40' : ''}"
          onmousemove={() => (active = index)}
        >
          <FoundItemRow item={result} note={noteFor(result)} snippet={result.snippet} onOpen={toggleClose} />
        </li>
      {/each}
    </ul>

    {#if answered && results.length === 0}
      <p role="status">{$LL.itemSearchNone()}</p>
    {:else if count > results.length}
      <p class="text-sm text-gray-500 dark:text-gray-400" role="status">
        {$LL.itemSearchMore({ shown: results.length, count })}
      </p>
    {/if}
  </div>
</Modal>
