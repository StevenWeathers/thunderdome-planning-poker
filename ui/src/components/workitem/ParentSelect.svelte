<script module lang="ts">
  /** enough of a work item to name it as a parent */
  export type ParentChoice = { id: string; itemKey: string; title: string };
</script>

<script lang="ts">
  import { onDestroy } from 'svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WorkItem } from '../../types/workitem';

  interface Props {
    /** the chosen parent, null for none */
    selected: ParentChoice | null;
    /** the hierarchy level a parent has to be on, any when left out */
    level?: number;
    projectPrefix: string;
    id: string;
    /** what the box says with nothing chosen, "None" when left out */
    placeholder?: string;
    onSelect: (parent: WorkItem | null) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { selected, level, projectPrefix, id, placeholder, onSelect, xfetch, notifications }: Props = $props();

  const LIMIT = 20;

  // a project can have far more possible parents than a dropdown can load, so they are searched on the server
  let open = $state(false);
  let query = $state('');
  let results = $state<WorkItem[]>([]);
  let total = $state(0);
  let active = $state(0);
  let searched = $state(false);

  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older search must not replace a newer one
  let request = 0;

  const name = (parent: ParentChoice) => `${parent.itemKey} ${parent.title}`;
  // no parent is offered until something is typed
  const choices = $derived<(WorkItem | null)[]>(query.trim() ? results : [null, ...results]);

  function search(term: string) {
    const current = ++request;
    const params = new URLSearchParams(
      level === undefined ? { limit: String(LIMIT) } : { level: String(level), limit: String(LIMIT) },
    );
    if (term) {
      params.set('search', term);
    }
    xfetch(`${projectPrefix}/items?${params}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          results = result.data;
          total = result.meta.count;
          active = 0;
          searched = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  function show() {
    if (!open) {
      open = true;
      query = '';
      searched = false;
      results = [];
      total = 0;
      active = 0;
      search('');
    }
  }

  function handleInput(event: Event) {
    const term = (event.target as HTMLInputElement).value;
    open = true;
    query = term;
    clearTimeout(timer);
    timer = setTimeout(() => search(term.trim()), 200);
  }

  function close() {
    clearTimeout(timer);
    request++;
    open = false;
  }

  function choose(parent: WorkItem | null) {
    close();
    if ((parent?.id ?? '') !== (selected?.id ?? '')) {
      onSelect(parent);
    }
  }

  // the keys must not reach the form and modal around this while the list is open
  function handleKey(event: KeyboardEvent) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      if (!open) {
        show();
      } else if (choices.length) {
        active = (active + (event.key === 'ArrowDown' ? 1 : choices.length - 1)) % choices.length;
      }
    } else if (open && event.key === 'Enter') {
      event.preventDefault();
      if (active < choices.length) {
        choose(choices[active]);
      }
    } else if (open && event.key === 'Escape') {
      event.preventDefault();
      event.stopPropagation();
      close();
    }
  }

  onDestroy(() => clearTimeout(timer));
</script>

<div class="relative min-w-0 flex-1">
  <TextInput
    {id}
    value={open ? query : selected ? name(selected) : ''}
    role="combobox"
    aria-expanded={open}
    aria-controls="{id}-list"
    aria-autocomplete="list"
    aria-activedescendant={open && active < choices.length ? `${id}-${choices[active]?.id ?? 'none'}` : undefined}
    autocomplete="off"
    placeholder={open ? $LL.workItemSearch() : (placeholder ?? $LL.workItemNone())}
    onclick={show}
    oninput={handleInput}
    onkeydown={handleKey}
    onblur={close}
  />
  <ul
    id="{id}-list"
    role="listbox"
    aria-label={$LL.workItemParent()}
    class="absolute z-20 mt-1 max-h-60 w-full overflow-y-auto rounded-lg border border-gray-300 bg-white shadow-lg dark:border-gray-600 dark:bg-gray-800"
    class:hidden={!open}
  >
    {#if open}
      {#each choices as parent, index (parent?.id ?? '')}
        <!-- the keyboard works through the input above, which keeps the focus -->
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <li
          id="{id}-{parent?.id ?? 'none'}"
          role="option"
          aria-selected={index === active}
          class="cursor-pointer break-words px-3 py-2 text-gray-800 dark:text-gray-200 {index === active
            ? 'bg-indigo-100 dark:bg-indigo-900'
            : ''}"
          onmousedown={event => event.preventDefault()}
          onmouseenter={() => (active = index)}
          onclick={() => choose(parent)}
        >
          {parent ? name(parent) : $LL.workItemNone()}
        </li>
      {/each}
    {/if}
  </ul>
  {#if open && searched && results.length === 0}
    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400" role="status">{$LL.workItemsNoneMatch()}</p>
  {:else if open && total > results.length && searched}
    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.workItemReporterMore()}</p>
  {/if}
</div>
