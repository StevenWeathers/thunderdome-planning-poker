<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import FoundItemRow from '../workitem/FoundItemRow.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { itemPath, modalItem, openItem, parseItemPath } from '../workitem/itemModal';
  import { appRoutes } from '../../config';
  import { pageActions, showShortcutHelp } from './shortcuts';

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
  // the person's favorite projects, to go to by name
  let favorites = $state<{ id: string; name: string }[]>([]);

  type Entry =
    | { kind: 'command'; id: string; label: string; key?: string; run: () => void }
    | { kind: 'item'; item: ItemSearchResult };

  // what the page offers, with places to go from anywhere
  const commands = $derived(
    [
      ...$pageActions,
      { id: 'my-work', label: $LL.commandGoMyWork(), run: () => router.route(appRoutes.myWork) },
      { id: 'projects', label: $LL.commandGoProjects(), run: () => router.route(appRoutes.projects) },
      ...favorites.map(project => ({
        id: `project-${project.id}`,
        label: $LL.commandGoProject({ name: project.name }),
        run: () => router.route(`${appRoutes.projects}/${project.id}`),
      })),
      ...($pageActions.some(action => action.key === '?')
        ? []
        : [{ id: 'shortcuts', label: $LL.shortcutHelp(), key: '?', run: () => ($showShortcutHelp = true) }]),
    ].filter(command => command.label.toLowerCase().includes(query.trim().toLowerCase())),
  );
  const entries = $derived<Entry[]>([
    ...commands.map(command => ({ kind: 'command' as const, ...command })),
    ...results.map(item => ({ kind: 'item' as const, item })),
  ]);
  const entryId = (entry: Entry) => `${listId}-${entry.kind === 'item' ? entry.item.id : entry.id}`;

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
    active = 0;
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
      if (entries.length) {
        active = (active + (event.key === 'ArrowDown' ? 1 : entries.length - 1)) % entries.length;
        document.getElementById(entryId(entries[active]))?.scrollIntoView({ block: 'nearest' });
      }
    } else if (event.key === 'Enter') {
      event.preventDefault();
      choose(entries[active]);
    }
  }

  function choose(entry: Entry | undefined) {
    if (entry?.kind === 'item') {
      open(entry.item);
    } else if (entry) {
      toggleClose();
      entry.run();
    }
  }

  const noteFor = ({ matchedIn }: ItemSearchResult) => {
    if (matchedIn === 'reference') {
      return $LL.workItemReferenceId();
    }

    return matchedIn === 'comment' ? $LL.itemSearchInComment() : $LL.itemSearchInDescription();
  };

  // not being offered is not worth a message, the search is what the box is for
  function loadFavorites() {
    xfetch(`/api/users/${$user.id}/projects?favorites=true&limit=${LIMIT}`)
      .then(res => res.json())
      .then(result => {
        favorites = result.data ?? [];
      })
      .catch(() => {});
  }

  onMount(() => {
    input?.focus();
    loadFavorites();
  });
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
      aria-expanded={entries.length > 0}
      aria-controls={listId}
      aria-autocomplete="list"
      aria-activedescendant={entries[active] ? entryId(entries[active]) : undefined}
      autocomplete="off"
      maxlength={200}
      placeholder={$LL.itemSearchPlaceholder()}
      oninput={handleInput}
      onkeydown={handleKey}
    />

    <ul id={listId} role="listbox" aria-label={$LL.itemSearchOpen()} class="max-h-96 overflow-y-auto">
      {#each entries as entry, index (entryId(entry))}
        <!-- the keyboard works through the input above, which keeps the focus -->
        <li
          id={entryId(entry)}
          role="option"
          aria-selected={index === active}
          class="rounded-lg px-3 py-2 {index === active ? 'bg-indigo-50 dark:bg-indigo-900/40' : ''}"
          onmousemove={() => (active = index)}
        >
          {#if entry.kind === 'item'}
            <FoundItemRow
              item={entry.item}
              note={noteFor(entry.item)}
              snippet={entry.item.snippet}
              onOpen={toggleClose}
            />
          {:else}
            <button
              type="button"
              tabindex="-1"
              class="flex w-full items-center justify-between gap-4 text-start"
              data-testid="command-{entry.id}"
              onclick={() => choose(entry)}
            >
              <span>{entry.label}</span>
              {#if entry.key}
                <kbd
                  class="rounded border border-gray-300 bg-gray-100 px-2 py-0.5 font-mono text-sm dark:border-gray-600 dark:bg-gray-700"
                  dir="ltr">{entry.key}</kbd
                >
              {/if}
            </button>
          {/if}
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
