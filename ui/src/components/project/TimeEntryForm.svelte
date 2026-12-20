<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { formatDuration, fromLocalInput, parseDuration, toLocalInput } from '../workitem/worklogTime';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TimeCategory, TimeEntry } from '../../types/timeentry';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** the categories that take time, the one of the entry being changed is added when it was archived since */
    categories: TimeCategory[];
    /** the entry being changed, none when time is being logged */
    entry?: TimeEntry | null;
    onSaved: () => void;
    onClose: () => void;
  }

  let { xfetch, notifications, projectId, categories, entry = null, onSaved, onClose }: Props = $props();

  // the most time one entry logs and the longest description, as the server holds them to
  const maxMinutes = 1440;
  const descriptionMaxLength = 1000;

  // the form starts from the entry it opens with, and is made again for the next
  // svelte-ignore state_referenced_locally
  let categoryId = $state(entry?.categoryId ?? categories[0]?.id ?? '');
  // svelte-ignore state_referenced_locally
  let timeSpent = $state(entry ? formatDuration(entry.minutes) : '');
  // svelte-ignore state_referenced_locally
  let startedAt = $state(toLocalInput(entry ? new Date(entry.startedAt) : new Date()));
  // svelte-ignore state_referenced_locally
  let description = $state(entry?.description ?? '');
  let saving = $state(false);
  let timeInput = $state<{ focus: () => void }>();

  const minutes = $derived(parseDuration(timeSpent));
  const timeValid = $derived(minutes !== null && minutes <= maxMinutes);
  const timeShowsError = $derived(timeSpent.trim() !== '' && !timeValid);
  const started = $derived(fromLocalInput(startedAt));
  const canSave = $derived(!saving && categoryId !== '' && timeValid && started !== null);

  const errors: Record<string, () => string> = {
    TIME_ENTRY_INVALID: () => $LL.projectTimeInvalid(),
    TIME_CATEGORY_ARCHIVED: () => $LL.projectTimeCategoryArchivedError(),
    TIME_CATEGORY_NOT_FOUND: () => $LL.projectTimeCategoryArchivedError(),
    TIME_ENTRY_FORBIDDEN: () => $LL.projectTimeForbidden(),
    TIME_ENTRY_NOT_FOUND: () => $LL.projectTimeGone(),
  };

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (!canSave || started === null) {
      return;
    }
    saving = true;
    const base = `/api/projects/${projectId}/time-entries`;

    xfetch(entry ? `${base}/${entry.id}` : base, {
      method: entry ? 'PUT' : 'POST',
      body: { categoryId, minutes, startedAt: started.toISOString(), description: description.trim() },
    })
      .then(() => {
        notifications.success($LL.projectTimeSaved());
        onSaved();
      })
      .catch(async error => {
        const message = errors[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.projectTimeSaveError());
        saving = false;
      });
  }

  onMount(() => timeInput?.focus());

  const labelClass = 'block text-sm font-semibold text-gray-700 dark:text-gray-300';
</script>

<Modal closeModal={onClose} ariaLabel={entry ? $LL.projectTimeEdit() : $LL.projectTimeLog()}>
  <form onsubmit={save} name="projectTimeEntry" class="space-y-4">
    <div>
      <label for="project-time-category" class={labelClass}>{$LL.projectTimeCategory()}</label>
      <SelectInput bind:value={categoryId} id="project-time-category" required>
        {#each categories as category (category.id)}
          <option value={category.id}>{category.name}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label for="project-time-spent" class={labelClass}>{$LL.projectTimeSpent()}</label>
      <TextInput
        bind:this={timeInput}
        bind:value={timeSpent}
        id="project-time-spent"
        placeholder="1h 30m"
        required
        aria-invalid={timeShowsError}
        aria-describedby="project-time-spent-hint"
      />
      <p
        id="project-time-spent-hint"
        class="mt-1 text-sm {timeShowsError ? 'text-red-700 dark:text-red-300' : 'text-gray-600 dark:text-gray-400'}"
      >
        {$LL.projectTimeSpentHint()}
      </p>
    </div>
    <div>
      <label for="project-time-started" class={labelClass}>{$LL.projectTimeStarted()}</label>
      <TextInput bind:value={startedAt} id="project-time-started" type="datetime-local" required />
    </div>
    <div>
      <label for="project-time-description" class={labelClass}>{$LL.projectTimeDescription()}</label>
      <textarea
        id="project-time-description"
        bind:value={description}
        maxlength={descriptionMaxLength}
        rows="3"
        class="w-full rounded-lg border-2 border-gray-300 bg-gray-100 px-3 py-2 text-gray-700 dark:border-gray-600 dark:bg-gray-900 dark:text-gray-300"
      ></textarea>
    </div>
    <div class="flex justify-end gap-2">
      <HollowButton onClick={onClose} testid="project-time-cancel">{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={!canSave} testid="project-time-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
