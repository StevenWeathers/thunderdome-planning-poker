<script lang="ts">
  import { tick, untrack } from 'svelte';
  import { Pencil, X } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import RichText from './RichText.svelte';
  import { apiErrorCode } from './itemLookups';
  import { formatDuration, formatHours, fromLocalInput, parseDuration, toLocalInput } from './worklogTime';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemWorklog, ItemWorklogEntry } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which reads the work log again */
    version?: string;
    /** project admins may remove anyone's work */
    isAdmin?: boolean;
    /** an archived item's work stays as it is */
    readOnly?: boolean;
    /** hours the item was first expected to take, 0 when nobody estimated it */
    originalEstimateHours?: number;
    /** after work is logged, changed or removed */
    onChange?: () => void;
    /** opens with the form to log work, once the work log is read */
    startLogging?: boolean;
  }

  let {
    xfetch,
    notifications,
    projectPrefix,
    itemId,
    version = '',
    isAdmin = false,
    readOnly = false,
    originalEstimateHours = 0,
    onChange = () => {},
    startLogging = false,
  }: Props = $props();

  // the most entries an item has, as the server holds it to
  const maxEntries = 1000;

  let worklog = $state<ItemWorklog>({ entries: [], totalMinutes: 0, remainingMinutes: null });
  let loaded = $state(false);
  // the entry being changed, an empty ID is work being logged
  let editing = $state<string | null>(null);
  let timeSpent = $state('');
  let remaining = $state('');
  // the local date and time of the inputs they are typed in
  let startedAt = $state('');
  // sanitized HTML from the rich text editor, and what it was started with
  let description = $state('');
  let descriptionStart = $state('');
  let editorModule = $state<Promise<typeof import('../forms/RichTextEditor.svelte')> | null>(null);
  let formKey = $state(0);
  let saving = $state(false);
  let timeInput = $state<{ focus: () => void }>();
  // only the answer to the latest request is used
  let latest = 0;

  const base = $derived(`${projectPrefix}/items/${itemId}/worklog`);

  function load() {
    const request = ++latest;

    xfetch(base)
      .then(res => res.json())
      .then(result => {
        if (request === latest && result.data) {
          worklog = result.data;
          // the form is ready for the work that is being logged, which is why the dialog was opened
          if (!loaded && startLogging && !readOnly) {
            open(null);
          }
          loaded = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemWorklogLoadError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });

  const messages: Record<string, () => string> = {
    WORKLOG_INVALID: () => $LL.workItemWorklogInvalid(),
    WORKLOG_LIMIT_REACHED: () => $LL.workItemWorklogLimit({ max: maxEntries }),
    WORKLOG_FORBIDDEN: () => $LL.workItemWorklogForbidden(),
    WORKLOG_NOT_FOUND: () => $LL.workItemWorklogGone(),
    ITEM_ARCHIVED: () => $LL.workItemArchivedNotice(),
  };

  function cancel() {
    editing = null;
  }

  function open(entry: ItemWorklogEntry | null) {
    // loaded when first needed, so that reading the work log doesn't download the editor
    editorModule ??= import('../forms/RichTextEditor.svelte');
    // the editor only reads what it starts with, so each time the form opens it is made again
    formKey++;
    editing = entry?.id ?? '';
    timeSpent = entry ? formatDuration(entry.timeSpentMinutes) : '';
    remaining = entry && entry.remainingMinutes !== null ? formatDuration(entry.remainingMinutes) : '';
    startedAt = toLocalInput(entry ? new Date(entry.startedAt) : new Date());
    description = entry?.description ?? '';
    descriptionStart = description;
    // after the form is shown
    tick().then(() => timeInput?.focus());
  }

  const spentMinutes = $derived(parseDuration(timeSpent));
  // an empty field gives no estimate, one that can't be read is not that
  const remainingMinutes = $derived(remaining.trim() === '' ? null : parseDuration(remaining, { allowZero: true }));
  const remainingValid = $derived(remaining.trim() === '' || remainingMinutes !== null);
  const timeShowsError = $derived(timeSpent.trim() !== '' && spentMinutes === null);
  const remainingShowsError = $derived(!remainingValid);
  const started = $derived(fromLocalInput(startedAt));
  const canSave = $derived(!saving && spentMinutes !== null && remainingValid && started !== null);

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (!canSave || readOnly || editing === null) {
      return;
    }
    saving = true;
    const updating = editing !== '';

    xfetch(updating ? `${base}/${editing}` : base, {
      method: updating ? 'PUT' : 'POST',
      body: {
        timeSpentMinutes: spentMinutes,
        remainingMinutes,
        startedAt: started?.toISOString(),
        description,
      },
    })
      .then(() => {
        editing = null;
        notifications.success(updating ? $LL.workItemWorklogUpdated() : $LL.workItemWorklogAdded());
        onChange();
        load();
      })
      .catch(async error => {
        const message = messages[await apiErrorCode(error)];
        notifications.danger(message ? message() : updating ? $LL.workItemWorklogUpdateError() : $LL.workItemWorklogAddError());
      })
      .finally(() => (saving = false));
  }

  function remove(entry: ItemWorklogEntry) {
    xfetch(`${base}/${entry.id}`, { method: 'DELETE' })
      .then(() => {
        if (editing === entry.id) {
          editing = null;
        }
        notifications.success($LL.workItemWorklogRemoved());
        onChange();
        load();
      })
      .catch(async error => {
        const message = messages[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.workItemWorklogRemoveError());
        load();
      });
  }

  // moments are read in the time zone of whoever looks
  const moment = (value: string) => new Date(value).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
</script>

<section aria-labelledby="item-worklog" data-testid="item-worklog">
  <div class="mb-2 flex flex-wrap items-center justify-between gap-3 pe-10">
    <h2 id="item-worklog" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.workItemWorklog()}
    </h2>
    {#if loaded && !readOnly && editing === null}
      <HollowButton onClick={() => open(null)} testid="item-log-work">
        {$LL.workItemWorklogLog()}
      </HollowButton>
    {/if}
    </div>

    {#if loaded}
    <dl class="mb-3 flex flex-wrap gap-x-8 gap-y-1 text-gray-700 dark:text-gray-300" data-testid="item-worklog-summary">
      {#if originalEstimateHours > 0}
        <div class="flex gap-2">
          <dt class="font-semibold">{$LL.workItemOriginalEstimate()}</dt>
          <dd data-testid="item-worklog-estimate">{formatHours(originalEstimateHours)}</dd>
        </div>
      {/if}
      <div class="flex gap-2">
        <dt class="font-semibold">{$LL.workItemWorklogLogged()}</dt>
        <dd data-testid="item-worklog-total">{formatDuration(worklog.totalMinutes)}</dd>
      </div>
      <div class="flex gap-2">
        <dt class="font-semibold">{$LL.workItemWorklogRemaining()}</dt>
        <dd data-testid="item-worklog-remaining">
          {worklog.remainingMinutes === null ? $LL.workItemWorklogNotEstimated() : formatDuration(worklog.remainingMinutes)}
        </dd>
      </div>
    </dl>

    {#if editing !== null && !readOnly}
      <form class="mb-3 grid gap-3 sm:grid-cols-2" onsubmit={save} data-testid="item-worklog-form">
        <div>
          <label for="item-worklog-spent" class="block text-sm font-semibold text-gray-700 dark:text-gray-300">
            {$LL.workItemWorklogTimeSpent()}
          </label>
          <TextInput
            bind:this={timeInput}
            bind:value={timeSpent}
            id="item-worklog-spent"
            dir="ltr"
            required
            maxlength={20}
            placeholder={$LL.workItemWorklogTimePlaceholder()}
            aria-invalid={timeShowsError}
            aria-describedby="item-worklog-time-hint"
          />
          <p
            id="item-worklog-time-hint"
            class="mt-1 text-sm {timeShowsError ? 'text-red-700 dark:text-red-300' : 'text-gray-500 dark:text-gray-400'}"
          >
            {$LL.workItemWorklogTimeHint()}
          </p>
        </div>
        <div>
          <label for="item-worklog-remaining-input" class="block text-sm font-semibold text-gray-700 dark:text-gray-300">
            {$LL.workItemWorklogTimeRemaining()}
          </label>
          <TextInput
            bind:value={remaining}
            id="item-worklog-remaining-input"
            dir="ltr"
            maxlength={20}
            placeholder={$LL.workItemWorklogTimePlaceholder()}
            aria-invalid={remainingShowsError}
          />
        </div>
        <div>
          <label for="item-worklog-started" class="block text-sm font-semibold text-gray-700 dark:text-gray-300">
            {$LL.workItemWorklogStartedOn()}
          </label>
          <TextInput bind:value={startedAt} id="item-worklog-started" type="datetime-local" required />
        </div>
        <div class="sm:col-span-2">
          <p class="mb-1 text-sm font-semibold text-gray-700 dark:text-gray-300" aria-hidden="true">
            {$LL.workItemWorklogDescription()}
          </p>
          {#key formKey}
            {#await editorModule}
              <div class="min-h-40"></div>
            {:then module}
              {#if module}
                <module.default
                  content={descriptionStart}
                  label={$LL.workItemWorklogDescription()}
                  id="item-worklog-description"
                  onChange={(value: string) => (description = value)}
                />
              {/if}
            {/await}
          {/key}
        </div>
        <div class="flex justify-end gap-2 sm:col-span-2">
          <HollowButton onClick={cancel} testid="item-cancel-worklog">{$LL.cancel()}</HollowButton>
          <SolidButton type="submit" disabled={!canSave} testid="item-save-worklog">
            {editing === '' ? $LL.workItemWorklogLog() : $LL.save()}
          </SolidButton>
        </div>
      </form>
    {/if}

    {#if worklog.entries.length}
      <ul class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
        {#each worklog.entries as entry (entry.id)}
          <li class="flex items-center gap-3 py-2" data-testid="item-worklog-entry">
            <div class="min-w-0 flex-1 break-words">
              <div class="font-medium dark:text-white">
                {formatDuration(entry.timeSpentMinutes)}
                {#if entry.remainingMinutes !== null}
                  <span class="font-normal text-gray-500 dark:text-gray-400">
                    · {$LL.workItemWorklogRemainingAfter({ time: formatDuration(entry.remainingMinutes) })}
                  </span>
                {/if}
              </div>
              <div class="text-sm text-gray-500 dark:text-gray-400">
                <span>{entry.author ? entry.author.name : $LL.commentDeletedUser()}</span>
                <span aria-hidden="true">·</span>
                <time datetime={entry.startedAt}>{moment(entry.startedAt)}</time>
              </div>
              {#if entry.description}
                <RichText html={entry.description} class="mt-1 text-gray-700 dark:text-gray-300" testid="item-worklog-description" />
              {/if}
            </div>
            {#if !readOnly}
              {#if entry.author?.id === $user.id}
                {@const label = $LL.workItemWorklogEdit({ time: formatDuration(entry.timeSpentMinutes) })}
                <button
                  type="button"
                  class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-gray-900 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-gray-700 dark:hover:text-white"
                  aria-label={label}
                  title={label}
                  onclick={() => open(entry)}
                >
                  <Pencil class="h-4 w-4" aria-hidden="true" />
                </button>
              {/if}
              {#if entry.author?.id === $user.id || isAdmin}
                {@const label = $LL.workItemWorklogRemove({ time: formatDuration(entry.timeSpentMinutes) })}
                <button
                  type="button"
                  class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-gray-700 dark:hover:text-red-300"
                  aria-label={label}
                  title={label}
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
    {/if}
</section>
