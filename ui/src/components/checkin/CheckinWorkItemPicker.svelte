<script module lang="ts">
  /** a work item chosen for a check-in */
  export type ChosenItem = { id: string; projectId: string; itemKey: string; title: string };
</script>

<script lang="ts">
  import { onDestroy } from 'svelte';
  import { Lock, Plus, SquareKanban, X } from '@lucide/svelte';

  import TextInput from '../forms/TextInput.svelte';
  import ItemBadge from '../workitem/ItemBadge.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { FoundItem } from '../../types/workitem';
  import type { CheckinWorkItem } from '../../types/team';

  interface Props {
    /** where the label and the choices belong: yesterday, today or blockers */
    field: CheckinWorkItem['field'];
    userId: string;
    xfetch: ApiClient;
    selected: ChosenItem[];
    /** those named already that the person can't open, which stay as they are */
    keptKeys?: string[];
    /** those from the last check-in, offered to be added */
    suggested?: ChosenItem[];
  }

  let { field, userId, xfetch, selected = $bindable([]), keptKeys = [], suggested = [] }: Props = $props();

  // the most work items named under one field, as the server holds it to
  const maxItems = 10;
  // fewer letters would find too much
  const minSearch = 2;

  let query = $state('');
  let results = $state<FoundItem[]>([]);
  let searched = $state(false);
  // the text the results are for
  let resultsFor = $state('');
  let timer: ReturnType<typeof setTimeout> | undefined;
  // only the answer to the latest request is used
  let latest = 0;

  const full = $derived(selected.length + keptKeys.length >= maxItems);
  const inputId = $derived(`checkin-work-item-search-${field}`);
  const listId = $derived(`checkin-work-item-results-${field}`);
  const offered = $derived(results.filter(found => !selected.some(chosen => chosen.id === found.id)));

  const unadded = $derived(suggested.filter(item => !selected.some(chosen => chosen.id === item.id)));

  // as many as the field still has room for
  function add(items: ChosenItem[]) {
    selected = [...selected, ...items.slice(0, maxItems - selected.length - keptKeys.length)];
  }

  function search(pickFirst = false) {
    const text = query.trim();
    const request = ++latest;
    if (text.length < minSearch) {
      results = [];
      searched = false;
      return;
    }

    xfetch(`/api/users/${userId}/item-search?q=${encodeURIComponent(text)}&limit=8`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          results = result.data ?? [];
          resultsFor = text;
          searched = true;
          // Enter was pressed before the results came
          if (pickFirst && offered[0]) {
            choose(offered[0]);
          }
        }
      })
      .catch(() => {
        if (request === latest) {
          results = [];
          searched = true;
        }
      });
  }

  function handleInput() {
    clearTimeout(timer);
    timer = setTimeout(() => search(), 250);
  }

  function choose(found: FoundItem) {
    if (full || selected.some(chosen => chosen.id === found.id)) {
      return;
    }
    selected = [
      ...selected,
      { id: found.id, projectId: found.projectId, itemKey: found.itemKey, title: found.title },
    ];
    query = '';
    results = [];
    searched = false;
  }

  function remove(chosen: ChosenItem) {
    selected = selected.filter(entry => entry.id !== chosen.id);
  }

  // the first match is taken without leaving the box, and not as a submission of the check-in
  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault();
      clearTimeout(timer);
      if (offered[0] && resultsFor === query.trim()) {
        choose(offered[0]);
      } else {
        // what was typed isn't what the results are for, so it is searched for now
        search(true);
      }
    } else if (event.key === 'Escape' && (query !== '' || results.length)) {
      event.stopPropagation();
      query = '';
      results = [];
      searched = false;
    }
  }

  onDestroy(() => clearTimeout(timer));
</script>

<div class="mt-4 space-y-2" data-testid="checkin-work-item-picker-{field}">
  <label for={inputId} class="flex items-center gap-1.5 text-sm font-semibold text-slate-700 dark:text-slate-300">
    <SquareKanban class="h-4 w-4" aria-hidden="true" />
    {$LL.checkinWorkItems()}
  </label>

  {#if selected.length > 0 || keptKeys.length > 0}
    <ul class="flex flex-wrap gap-2" data-testid="checkin-work-item-chosen-{field}">
      {#each selected as chosen (chosen.id)}
        <li
          class="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-slate-300 bg-slate-50 px-2 py-1 text-sm text-slate-800 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-100"
          data-testid="checkin-work-item-chosen"
        >
          <span class="min-w-0 truncate" dir="auto" title={chosen.title}>
            <span class="me-1 font-mono font-semibold" dir="ltr">{chosen.itemKey}</span>{chosen.title}
          </span>
          <button
            type="button"
            class="rounded p-0.5 text-slate-500 hover:bg-slate-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-slate-600 dark:hover:text-red-300"
            aria-label={$LL.checkinWorkItemRemove({ key: chosen.itemKey })}
            title={$LL.checkinWorkItemRemove({ key: chosen.itemKey })}
            onclick={() => remove(chosen)}
          >
            <X class="h-4 w-4" aria-hidden="true" />
          </button>
        </li>
      {/each}
      {#each keptKeys as key (key)}
        <li
          class="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-slate-50 px-2 py-1 text-sm text-slate-800 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-100"
          title={$LL.sessionWorkItemRestricted()}
        >
          <span class="font-mono" dir="ltr">{key}</span>
          <Lock class="h-3.5 w-3.5" aria-hidden="true" />
          <span class="sr-only">{$LL.sessionWorkItemRestricted()}</span>
        </li>
      {/each}
    </ul>
  {/if}

  {#if !full && unadded.length > 0}
    <div class="flex flex-wrap items-center gap-2" data-testid="checkin-work-item-suggested-{field}">
      <span class="text-sm text-slate-600 dark:text-slate-400">{$LL.checkinFromLast()}</span>
      {#each unadded as item (item.id)}
        <button
          type="button"
          class="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-dashed border-slate-300 px-2 py-1 text-sm text-slate-700 hover:bg-slate-100 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:border-slate-600 dark:text-slate-200 dark:hover:bg-slate-700"
          aria-label={$LL.checkinWorkItemAdd({ key: item.itemKey })}
          title={item.title}
          onclick={() => add([item])}
        >
          <Plus class="h-4 w-4 shrink-0" aria-hidden="true" />
          <span class="min-w-0 truncate" dir="auto">
            <span class="me-1 font-mono font-semibold" dir="ltr">{item.itemKey}</span>{item.title}
          </span>
        </button>
      {/each}
      {#if unadded.length > 1}
        <button
          type="button"
          class="rounded px-1 text-sm font-semibold text-blue-700 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:text-sky-400"
          onclick={() => add(unadded)}
        >
          {$LL.checkinAddAll()}
        </button>
      {/if}
    </div>
  {/if}

  {#if full}
    <p class="text-sm text-slate-600 dark:text-slate-400">{$LL.checkinWorkItemLimit({ max: maxItems })}</p>
  {:else}
    <TextInput
      id={inputId}
      bind:value={query}
      type="search"
      autocomplete="off"
      placeholder={$LL.checkinWorkItemSearch()}
      aria-controls={listId}
      oninput={handleInput}
      onkeydown={handleKeydown}
    />
  {/if}

  {#if !full && query.trim().length >= minSearch && searched}
    <ul
      id={listId}
      class="max-h-56 overflow-y-auto rounded-lg border border-slate-200 bg-white text-slate-800 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100"
      data-testid="checkin-work-item-results"
    >
      {#each offered as found (found.id)}
        <li>
          <button
            type="button"
            class="flex w-full flex-wrap items-center gap-x-2 gap-y-0.5 px-3 py-2 text-start text-sm text-slate-800 dark:text-slate-100 hover:bg-slate-100 focus-visible:bg-slate-100 focus-visible:outline-none dark:hover:bg-slate-700 dark:focus-visible:bg-slate-700"
            onclick={() => choose(found)}
            data-testid="checkin-work-item-result"
          >
            <span class="font-mono font-semibold" dir="ltr">{found.itemKey}</span>
            <span class="min-w-0 flex-1 truncate" dir="auto">{found.title}</span>
            <span class="text-xs text-slate-600 dark:text-slate-300">{found.projectName}</span>
            <span class="text-xs"><ItemBadge entry={found.status as any} kind="statuses" /></span>
          </button>
        </li>
      {:else}
        <li class="px-3 py-2 text-sm text-slate-600 dark:text-slate-300">{$LL.checkinWorkItemNoResults()}</li>
      {/each}
    </ul>
  {/if}
</div>
