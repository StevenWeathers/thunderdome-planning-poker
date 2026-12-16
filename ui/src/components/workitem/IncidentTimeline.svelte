<script lang="ts">
  import { untrack } from 'svelte';
  import { Pencil, X } from '@lucide/svelte';
  import { apiErrorCode } from './itemLookups';
  import { fromLocalInput, toLocalInput } from './incident';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { IncidentEvent } from '../../types/incident';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the incident's address, which its notes are under */
    base: string;
    /** changes when the item does, which reads the notes again */
    version?: string;
    readOnly?: boolean;
    /** after the notes changed */
    onChange?: () => void;
    /** with the notes whenever they are read */
    onLoaded?: (events: IncidentEvent[]) => void;
  }

  let { xfetch, notifications, base, version = '', readOnly = false, onChange = () => {}, onLoaded = () => {} }: Props =
    $props();

  // as the server holds it to
  const maxLength = 1000;

  let events = $state<IncidentEvent[]>([]);
  let note = $state('');
  let time = $state(toLocalInput(new Date().toISOString()));
  let saving = $state(false);
  let editingId = $state<string | null>(null);
  let edit = $state({ note: '', time: '' });
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;

    xfetch(`${base}/events`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          events = result.data;
          onLoaded(result.data);
        }
      })
      .catch(() => {
        notifications.danger($LL.incidentTimelineLoadError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });

  const messages: Record<string, () => string> = {
    INCIDENT_EVENT_INVALID: () => $LL.incidentTimelineInvalid({ max: maxLength }),
    INCIDENT_LIMIT_REACHED: () => $LL.incidentLimit(),
    ITEM_ARCHIVED: () => $LL.workItemArchivedNotice(),
  };

  async function failed(error: unknown) {
    const message = messages[await apiErrorCode(error)];
    notifications.danger(message ? message() : $LL.incidentTimelineError());
    load();
  }

  const timeText = (iso: string) =>
    new Intl.DateTimeFormat($locale, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(iso));

  function add(event: SubmitEvent) {
    event.preventDefault();
    const occurredAt = fromLocalInput(time);
    if (saving || readOnly || note.trim() === '' || !occurredAt) {
      return;
    }
    saving = true;

    xfetch(`${base}/events`, { method: 'POST', body: { occurredAt, note } })
      .then(() => {
        note = '';
        time = toLocalInput(new Date().toISOString());
        onChange();
        load();
      })
      .catch(failed)
      .finally(() => (saving = false));
  }

  function startEdit(entry: IncidentEvent) {
    editingId = entry.id;
    edit = { note: entry.note, time: toLocalInput(entry.occurredAt) };
  }

  function saveEdit(event: SubmitEvent, entry: IncidentEvent) {
    event.preventDefault();
    const occurredAt = fromLocalInput(edit.time);
    if (edit.note.trim() === '' || !occurredAt) {
      return;
    }
    editingId = null;

    xfetch(`${base}/events/${entry.id}`, { method: 'PUT', body: { occurredAt, note: edit.note } })
      .then(() => {
        onChange();
        load();
      })
      .catch(failed);
  }

  function remove(entry: IncidentEvent) {
    xfetch(`${base}/events/${entry.id}`, { method: 'DELETE' })
      .then(() => {
        onChange();
        load();
      })
      .catch(failed);
  }

  const buttonClass =
    'rounded p-1 text-gray-500 hover:bg-gray-200 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-gray-700';
  const inputClass =
    'w-full rounded border border-gray-300 bg-white px-2 py-1 text-gray-800 dark:border-gray-600 dark:bg-gray-900 dark:text-gray-200';
</script>

<div class="mt-6" data-testid="incident-timeline">
  <h3 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.incidentTimeline()}</h3>

  {#if events.length}
    <ol class="space-y-2 border-s-2 border-gray-300 ps-4 dark:border-gray-600">
      {#each events as entry (entry.id)}
        <li data-testid="incident-event">
          {#if editingId === entry.id}
            <form class="space-y-2" onsubmit={event => saveEdit(event, entry)}>
              <input
                type="datetime-local"
                class={inputClass}
                bind:value={edit.time}
                aria-label={$LL.incidentTimelineTime()}
                data-testid="incident-event-edit-time"
              />
              <input
                class={inputClass}
                bind:value={edit.note}
                maxlength={maxLength}
                dir="auto"
                aria-label={$LL.incidentTimelineNote()}
                data-testid="incident-event-edit-note"
              />
              <div class="flex gap-2">
                <button
                  type="submit"
                  class="rounded bg-blue-500 px-3 py-1 font-semibold text-white hover:bg-blue-600 dark:bg-sky-700 dark:hover:bg-sky-600"
                  >{$LL.save()}</button
                >
                <button
                  type="button"
                  class="rounded border border-gray-300 px-3 py-1 dark:border-gray-600 dark:text-white"
                  onclick={() => (editingId = null)}>{$LL.cancel()}</button
                >
              </div>
            </form>
          {:else}
            <div class="flex items-start gap-2">
              <div class="min-w-0 flex-1">
                <time class="block text-sm font-semibold text-gray-600 dark:text-gray-400" datetime={entry.occurredAt}>
                  {timeText(entry.occurredAt)}
                </time>
                <p class="break-words dark:text-white" dir="auto">{entry.note}</p>
                {#if entry.createdByName}
                  <p class="text-xs text-gray-500 dark:text-gray-400">{entry.createdByName}</p>
                {/if}
              </div>
              {#if !readOnly}
                <button
                  type="button"
                  class={buttonClass}
                  aria-label={$LL.incidentTimelineEdit({ time: timeText(entry.occurredAt) })}
                  title={$LL.incidentTimelineEdit({ time: timeText(entry.occurredAt) })}
                  data-testid="incident-event-edit"
                  onclick={() => startEdit(entry)}
                >
                  <Pencil class="h-4 w-4" aria-hidden="true" />
                </button>
                <button
                  type="button"
                  class="{buttonClass} hover:text-red-700 dark:hover:text-red-300"
                  aria-label={$LL.incidentTimelineRemove({ time: timeText(entry.occurredAt) })}
                  title={$LL.incidentTimelineRemove({ time: timeText(entry.occurredAt) })}
                  data-testid="incident-event-remove"
                  onclick={() => remove(entry)}
                >
                  <X class="h-4 w-4" aria-hidden="true" />
                </button>
              {/if}
            </div>
          {/if}
        </li>
      {/each}
    </ol>
  {:else}
    <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="incident-timeline-empty">
      {$LL.incidentTimelineEmpty()}
    </p>
  {/if}

  {#if !readOnly}
    <form class="mt-3 flex flex-wrap gap-2" onsubmit={add}>
      <input
        type="datetime-local"
        class="{inputClass} sm:w-56"
        bind:value={time}
        aria-label={$LL.incidentTimelineTime()}
        data-testid="incident-event-time"
      />
      <input
        class="{inputClass} min-w-40 flex-1"
        bind:value={note}
        maxlength={maxLength}
        dir="auto"
        placeholder={$LL.incidentTimelinePlaceholder()}
        aria-label={$LL.incidentTimelineNote()}
        data-testid="incident-event-note"
      />
      <button
        type="submit"
        class="rounded bg-blue-500 px-3 py-1 font-semibold text-white hover:bg-blue-600 disabled:opacity-50 dark:bg-sky-700 dark:hover:bg-sky-600"
        disabled={saving || note.trim() === ''}
        data-testid="incident-event-add"
      >
        {$LL.incidentTimelineAdd()}
      </button>
    </form>
  {/if}
</div>
