<script lang="ts">
  import { untrack } from 'svelte';
  import { ArrowDown, ArrowUp, GripVertical, ListTree, X } from '@lucide/svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from './itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemChecklistEntry } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which reads the checklist again */
    version?: string;
    /** an archived item's checklist stays as it is, and viewers read it */
    readOnly?: boolean;
    /** whether an entry can be made a sub-item, which the item's type decides */
    canConvert?: boolean;
    /** after the checklist changed, or an entry became a sub-item */
    onChange?: () => void;
  }

  let {
    xfetch,
    notifications,
    projectPrefix,
    itemId,
    version = '',
    readOnly = false,
    canConvert = true,
    onChange = () => {},
  }: Props = $props();

  // as the server holds it to
  const maxEntries = 100;
  const maxLength = 255;

  let entries = $state<ItemChecklistEntry[]>([]);
  let loaded = $state(false);
  let text = $state('');
  let saving = $state(false);
  let editingId = $state<string | null>(null);
  let editText = $state('');
  let dragId = $state<string | null>(null);
  // only the answer to the latest request is used
  let latest = 0;

  const base = $derived(`${projectPrefix}/items/${itemId}/checklist`);
  const done = $derived(entries.filter(entry => entry.checked).length);

  function load() {
    const request = ++latest;

    xfetch(base)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          entries = result.data;
          loaded = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemChecklistLoadError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });

  const messages: Record<string, () => string> = {
    CHECKLIST_ENTRY_INVALID: () => $LL.workItemChecklistTooLong({ max: maxLength }),
    CHECKLIST_LIMIT_REACHED: () => $LL.workItemChecklistLimit({ max: maxEntries }),
    CHECKLIST_NO_SUB_ITEM_TYPE: () => $LL.workItemChecklistNoSubItemType(),
    ITEM_ARCHIVED: () => $LL.workItemArchivedNotice(),
  };

  async function failed(error: unknown) {
    const message = messages[await apiErrorCode(error)];
    notifications.danger(message ? message() : $LL.workItemChecklistError());
    load();
  }

  function addText(value: string) {
    if (saving || readOnly || value.trim() === '') {
      return;
    }
    saving = true;

    xfetch(base, { method: 'POST', body: { text: value } })
      .then(() => {
        text = '';
        onChange();
        load();
      })
      .catch(failed)
      .finally(() => (saving = false));
  }

  function add(event: SubmitEvent) {
    event.preventDefault();
    addText(text);
  }

  // a pasted list is an entry for each of its lines
  function paste(event: ClipboardEvent) {
    const pasted = event.clipboardData?.getData('text') ?? '';
    if (pasted.trim().includes('\n')) {
      event.preventDefault();
      addText(pasted);
    }
  }

  function update(entry: ItemChecklistEntry, body: Record<string, unknown>) {
    return xfetch(`${base}/${entry.id}`, { method: 'PUT', body })
      .then(() => {
        onChange();
        load();
      })
      .catch(failed);
  }

  function toggle(entry: ItemChecklistEntry) {
    if (readOnly) {
      return;
    }
    // shown at once, the answer sets it right again if it failed
    const checked = !entry.checked;
    entries = entries.map(e => (e.id === entry.id ? { ...e, checked } : e));
    update(entry, { checked });
  }

  function startEdit(entry: ItemChecklistEntry) {
    if (readOnly || entry.criterionId) {
      return;
    }
    editingId = entry.id;
    editText = entry.text;
  }

  function saveEdit(entry: ItemChecklistEntry) {
    const value = editText.trim();
    editingId = null;
    if (value !== '' && value !== entry.text) {
      update(entry, { text: value });
    }
  }

  function move(entry: ItemChecklistEntry, position: number) {
    if (readOnly || position < 0 || position >= entries.length) {
      return;
    }
    const rest = entries.filter(e => e.id !== entry.id);
    rest.splice(position, 0, entry);
    entries = rest;
    update(entry, { position });
  }

  function drop(event: DragEvent, target: ItemChecklistEntry) {
    event.preventDefault();
    const moved = entries.find(e => e.id === dragId);
    dragId = null;
    if (moved && moved.id !== target.id) {
      move(moved, entries.findIndex(e => e.id === target.id));
    }
  }

  function remove(entry: ItemChecklistEntry) {
    xfetch(`${base}/${entry.id}`, { method: 'DELETE' })
      .then(() => {
        onChange();
        load();
      })
      .catch(failed);
  }

  function convert(entry: ItemChecklistEntry) {
    xfetch(`${base}/${entry.id}/convert`, { method: 'POST' })
      .then(() => {
        notifications.success($LL.workItemChecklistConverted());
        onChange();
        load();
      })
      .catch(failed);
  }

  const buttonClass =
    'rounded p-1 text-gray-500 hover:bg-gray-200 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 disabled:opacity-30 dark:hover:bg-gray-700';
</script>

{#if loaded && (!readOnly || entries.length)}
  <section class="mt-8" aria-labelledby="item-checklist" data-testid="item-checklist">
    <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
      <h2 id="item-checklist" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.workItemChecklist()}
        {#if entries.length}
          <span class="ms-2 text-base font-normal text-gray-600 dark:text-gray-300" dir="ltr" data-testid="checklist-count">
            {done}/{entries.length}
          </span>
        {/if}
      </h2>
    </div>

    {#if entries.length}
      <div
        class="mb-2 h-2 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
        role="progressbar"
        aria-label={$LL.workItemChecklistProgress({ done, total: entries.length })}
        aria-valuemin={0}
        aria-valuemax={entries.length}
        aria-valuenow={done}
      >
        <div class="h-full bg-green-600" style="width: {(done / entries.length) * 100}%"></div>
      </div>

      <ul class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
        {#each entries as entry, index (entry.id)}
          <li
            class="flex items-center gap-2 py-2 {dragId === entry.id ? 'opacity-50' : ''}"
            data-testid="checklist-entry"
            draggable={!readOnly && editingId === null}
            ondragstart={() => (dragId = entry.id)}
            ondragend={() => (dragId = null)}
            ondragover={event => dragId && event.preventDefault()}
            ondrop={event => drop(event, entry)}
          >
            {#if !readOnly}
              <GripVertical class="h-4 w-4 shrink-0 cursor-grab text-gray-400" aria-hidden="true" />
            {/if}
            <input
              type="checkbox"
              class="h-4 w-4 shrink-0 rounded"
              checked={entry.checked}
              disabled={readOnly}
              aria-label={$LL.workItemChecklistToggle({ text: entry.text })}
              onchange={() => toggle(entry)}
            />
            {#if editingId === entry.id}
              <input
                class="min-w-0 flex-1 rounded border border-gray-300 px-2 py-1 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
                bind:value={editText}
                maxlength={maxLength}
                dir="auto"
                aria-label={entry.text}
                onblur={() => saveEdit(entry)}
                onkeydown={event => {
                  if (event.key === 'Enter') {
                    event.preventDefault();
                    saveEdit(entry);
                  } else if (event.key === 'Escape') {
                    editingId = null;
                  }
                }}
              />
            {:else}
              <button
                type="button"
                class="min-w-0 flex-1 break-words text-start dark:text-white {entry.checked
                  ? 'text-gray-500 line-through dark:text-gray-400'
                  : ''}"
                dir="auto"
                disabled={readOnly || !!entry.criterionId}
                title={entry.criterionId ? $LL.definitionFromDefinition() : undefined}
                data-testid={entry.criterionId ? 'checklist-definition-entry' : undefined}
                onclick={() => startEdit(entry)}
              >
                {entry.text}
              </button>
            {/if}
            {#if !readOnly}
              <button
                type="button"
                class={buttonClass}
                aria-label={$LL.workItemChecklistMoveUp({ text: entry.text })}
                title={$LL.workItemChecklistMoveUp({ text: entry.text })}
                disabled={index === 0}
                onclick={() => move(entry, index - 1)}
              >
                <ArrowUp class="h-4 w-4" aria-hidden="true" />
              </button>
              <button
                type="button"
                class={buttonClass}
                aria-label={$LL.workItemChecklistMoveDown({ text: entry.text })}
                title={$LL.workItemChecklistMoveDown({ text: entry.text })}
                disabled={index === entries.length - 1}
                onclick={() => move(entry, index + 1)}
              >
                <ArrowDown class="h-4 w-4" aria-hidden="true" />
              </button>
              {#if canConvert && !entry.criterionId}
                <button
                  type="button"
                  class={buttonClass}
                  aria-label={$LL.workItemChecklistConvert({ text: entry.text })}
                  title={$LL.workItemChecklistConvert({ text: entry.text })}
                  data-testid="checklist-convert"
                  onclick={() => convert(entry)}
                >
                  <ListTree class="h-4 w-4" aria-hidden="true" />
                </button>
              {/if}
              {#if !entry.criterionId}
                <button
                  type="button"
                  class="{buttonClass} hover:text-red-700 dark:hover:text-red-300"
                  aria-label={$LL.workItemChecklistRemove({ text: entry.text })}
                  title={$LL.workItemChecklistRemove({ text: entry.text })}
                  onclick={() => remove(entry)}
                >
                  <X class="h-4 w-4" aria-hidden="true" />
                </button>
              {/if}
            {/if}
          </li>
        {/each}
      </ul>
    {/if}

    {#if !readOnly}
      <form class="mt-2" onsubmit={add}>
        <label for="item-checklist-add" class="sr-only">{$LL.workItemChecklistAdd()}</label>
        <TextInput
          bind:value={text}
          id="item-checklist-add"
          dir="auto"
          maxlength={maxLength}
          placeholder={$LL.workItemChecklistPlaceholder()}
          onpaste={paste}
        />
      </form>
    {/if}
  </section>
{/if}
