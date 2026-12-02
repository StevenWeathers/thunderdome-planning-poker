<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LabelInput from './LabelInput.svelte';
  import { apiErrorCode, itemLookupName, workflowErrorMessage } from './itemLookups';
  import { offeredReleases } from '../release/releases';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { ItemAssignee, ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    /** the active items to change */
    items: WorkItem[];
    lookups: ItemLookups;
    users: ItemAssignee[];
    releases: Release[];
    sprints: Sprint[];
    /** the labels already used in the project */
    labelSuggestions?: string[];
    projectPrefix: string;
    toggleClose: () => void;
    handleSaved: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let {
    items,
    lookups,
    users,
    releases,
    sprints,
    labelSuggestions = [],
    projectPrefix,
    toggleClose,
    handleSaved,
    xfetch,
    notifications,
  }: Props = $props();

  // the value of a box left to keep what each item has, as an empty one clears
  const KEEP = 'keep';
  const UNASSIGNED = '';

  let statusId = $state(KEEP);
  let assigneeId = $state(KEEP);
  let sprintId = $state(KEEP);
  let releaseId = $state(KEEP);
  let addLabels = $state<string[]>([]);
  let removeLabels = $state<string[]>([]);
  let saving = $state(false);

  const statuses = $derived(lookups.statuses.filter(status => !status.hidden));
  const openSprints = $derived(sprints.filter(sprint => sprint.state !== 'completed'));
  const upcoming = $derived(offeredReleases(releases, undefined));
  // only what one of the items has can be taken off
  const removable = $derived([...new Set(items.flatMap(item => item.labels ?? []))].sort((a, b) => a.localeCompare(b)));

  const changes = $derived({
    ...(statusId === KEEP ? {} : { statusId }),
    ...(assigneeId === KEEP ? {} : { assigneeIds: assigneeId === UNASSIGNED ? [] : [assigneeId] }),
    ...(sprintId === KEEP ? {} : { sprintId }),
    ...(releaseId === KEEP ? {} : { releaseId }),
    ...(addLabels.length ? { addLabels: [...addLabels] } : {}),
    ...(removeLabels.length ? { removeLabels: [...removeLabels] } : {}),
  });
  const changing = $derived(Object.keys(changes).length > 0);

  const errors: Record<string, () => string> = {
    ITEM_ASSIGNEE_INVALID: () => $LL.workItemAssigneeInvalid(),
    ITEM_LABEL_INVALID: () => $LL.workItemLabelInvalid(),
    RELEASE_RELEASED: () => $LL.releaseReleasedError(),
    RELEASE_REMOVE_FORBIDDEN: () => $LL.releaseRemoveForbidden(),
    SPRINT_COMPLETED: () => $LL.sprintClosedError(),
  };

  function onSubmit(event: Event) {
    event.preventDefault();
    if (!changing) {
      return;
    }
    saving = true;

    xfetch(`${projectPrefix}/item-bulk`, {
      method: 'PUT',
      body: { itemIds: items.map(item => item.id), ...$state.snapshot(changes) },
    })
      .then(() => {
        notifications.success($LL.workItemsBulkSaved());
        handleSaved();
      })
      .catch(async error => {
        saving = false;
        const code = await apiErrorCode(error);
        const message = errors[code];
        notifications.danger(message ? message() : workflowErrorMessage(code, $LL) || $LL.workItemsBulkError());
      });
  }

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.workItemsBulkEdit()}>
  <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={onSubmit}>
    <h2 class="font-rajdhani text-2xl font-semibold uppercase dark:text-white">{$LL.workItemsBulkEdit()}</h2>
    <p>{$LL.workItemsSelected({ count: items.length })}</p>

    <div>
      <label class={labelClass} for="bulkStatus">{$LL.workItemStatus()}</label>
      <SelectInput bind:value={statusId} id="bulkStatus">
        <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
        {#each statuses as entry (entry.id)}
          <option value={entry.id}>{itemLookupName(entry, 'statuses', $LL)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="bulkAssignee">{$LL.workItemAssignees()}</label>
      <SelectInput bind:value={assigneeId} id="bulkAssignee">
        <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
        <option value={UNASSIGNED}>{$LL.workItemsBulkUnassigned()}</option>
        {#each users as person (person.id)}
          <option value={person.id}>{person.name}</option>
        {/each}
      </SelectInput>
    </div>
    {#if openSprints.length}
      <div>
        <label class={labelClass} for="bulkSprint">{$LL.workItemSprint()}</label>
        <SelectInput bind:value={sprintId} id="bulkSprint">
          <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
          <option value="">{$LL.backlog()}</option>
          {#each openSprints as sprint (sprint.id)}
            <option value={sprint.id}>{sprint.name}</option>
          {/each}
        </SelectInput>
      </div>
    {/if}
    {#if releases.length}
      <div>
        <label class={labelClass} for="bulkRelease">{$LL.workItemRelease()}</label>
        <SelectInput bind:value={releaseId} id="bulkRelease">
          <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
          <option value="">{$LL.workItemNone()}</option>
          {#each upcoming as release (release.id)}
            <option value={release.id}>{release.name}</option>
          {/each}
        </SelectInput>
      </div>
    {/if}
    <div>
      <label class={labelClass} for="bulkAddLabels">{$LL.workItemsBulkAddLabels()}</label>
      <LabelInput
        id="bulkAddLabels"
        labels={addLabels}
        suggestions={labelSuggestions}
        onChange={labels => (addLabels = labels)}
      />
    </div>
    {#if removable.length}
      <fieldset>
        <legend class={labelClass}>{$LL.workItemsBulkRemoveLabels()}</legend>
        <div class="flex max-h-32 flex-wrap gap-x-4 gap-y-1 overflow-y-auto">
          {#each removable as label (label)}
            <label class="flex items-center gap-2">
              <input type="checkbox" value={label} bind:group={removeLabels} />
              {label}
            </label>
          {/each}
        </div>
      </fieldset>
    {/if}

    <div class="text-right">
      <SolidButton type="submit" disabled={saving || !changing} testid="bulk-apply">
        {$LL.workItemsBulkApply()}
      </SolidButton>
    </div>
  </form>
</Modal>
