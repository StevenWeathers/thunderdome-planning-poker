<script lang="ts">
  import { useProjectFeatures } from '../project/projectFeatures';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import ParentSelect, { type ParentChoice } from './ParentSelect.svelte';
  import LabelInput from './LabelInput.svelte';
  import { apiErrorCode, itemLookupName, workflowErrorMessage } from './itemLookups';
  import { debtRatingName, debtRatings } from './techDebt';
  import { onMount } from 'svelte';
  import { offeredReleases } from '../release/releases';
  import { cooldownSprint, cooldownValue, openCooldowns } from '../sprint/cooldown';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { CustomField, ItemAssignee, ItemLookups, WorkItem } from '../../types/workitem';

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
  const NONE = 'none';

  let statusId = $state(KEEP);
  let assigneeId = $state(KEEP);
  let sprintId = $state(KEEP);
  let releaseId = $state(KEEP);
  let typeId = $state(KEEP);
  let priorityId = $state(KEEP);
  // keep, none, or the parent chosen
  let parentMode = $state<'keep' | 'none' | 'set'>('keep');
  let parent = $state.raw<ParentChoice | null>(null);
  let startDate = $state('');
  let clearStartDate = $state(false);
  let endDate = $state('');
  let clearEndDate = $state(false);
  let estimate = $state('');
  let clearEstimate = $state(false);
  // keep, or yes and no for tech debt, and for the ratings keep, none or a rating
  let techDebt = $state(KEEP);
  let debtImpact = $state(KEEP);
  let debtEffort = $state(KEEP);
  let customFields = $state<CustomField[]>([]);
  // what was typed or chosen for each custom field, left out to keep what each item has
  let customValues = $state<Record<string, string>>({});
  let customClear = $state<Record<string, boolean>>({});
  let addLabels = $state<string[]>([]);
  let removeLabels = $state<string[]>([]);
  let saving = $state(false);

  const statuses = $derived(lookups.statuses.filter(status => !status.hidden));
  const openSprints = $derived(sprints.filter(sprint => sprint.state !== 'completed'));
  const featureOn = useProjectFeatures();
  const cooldowns = $derived(openCooldowns(sprints, featureOn('cooldown')));
  const sprintChange = (value: string) =>
    cooldownSprint(value)
      ? { cooldownSprintId: cooldownSprint(value) }
      : { sprintId: value, ...(cooldowns.length ? { cooldownSprintId: '' } : {}) };
  const types = $derived(lookups.types.filter(entry => !entry.hidden));
  const priorities = $derived(lookups.priorities.filter(entry => !entry.hidden));
  const levelOf = (id: string) => lookups.types.find(entry => entry.id === id)?.hierarchyLevel;
  // the level a parent has to be on, unknown when the items sit on different levels and no type is chosen
  const parentLevel = $derived.by(() => {
    const levels = new Set(typeId === KEEP ? items.map(item => levelOf(item.typeId)) : [levelOf(typeId)]);
    const level = levels.size === 1 ? [...levels][0] : undefined;

    return level !== undefined && level > 0 ? level - 1 : undefined;
  });
  const upcoming = $derived(offeredReleases(releases, undefined));
  // only what one of the items has can be taken off
  const removable = $derived([...new Set(items.flatMap(item => item.labels ?? []))].sort((a, b) => a.localeCompare(b)));

  // the values to set by field ID, null clearing a field
  const customChanges = $derived.by(() => {
    const values: Record<string, string | number | boolean | null> = {};
    for (const field of customFields) {
      const typed = customValues[field.id];
      const explicit = field.type === 'select' || field.type === 'checkbox' || field.type === 'person';
      if (customClear[field.id] || (explicit && typed === '')) {
        values[field.id] = null;
      } else if (typed !== undefined && typed !== KEEP && typed !== '') {
        values[field.id] =
          field.type === 'number' ? Number(typed) : field.type === 'checkbox' ? typed === 'true' : typed;
      }
    }

    return values;
  });

  const changes = $derived({
    ...(statusId === KEEP ? {} : { statusId }),
    ...(assigneeId === KEEP ? {} : { assigneeIds: assigneeId === UNASSIGNED ? [] : [assigneeId] }),
    ...(sprintId === KEEP ? {} : sprintChange(sprintId)),
    ...(releaseId === KEEP ? {} : { releaseId }),
    ...(typeId === KEEP ? {} : { typeId }),
    ...(priorityId === KEEP ? {} : { priorityId }),
    ...(parentMode === 'keep' || (parentMode === 'set' && !parent) ? {} : { parentId: parentMode === 'set' ? parent?.id : '' }),
    ...(clearStartDate ? { startDate: '' } : startDate ? { startDate } : {}),
    ...(clearEndDate ? { endDate: '' } : endDate ? { endDate } : {}),
    ...(clearEstimate ? { originalEstimateHours: 0 } : estimate !== '' ? { originalEstimateHours: Number(estimate) } : {}),
    ...(techDebt === KEEP ? {} : { techDebt: techDebt === 'yes' }),
    ...(techDebt !== 'no' && debtImpact !== KEEP ? { debtImpact: debtImpact === NONE ? '' : debtImpact } : {}),
    ...(techDebt !== 'no' && debtEffort !== KEEP ? { debtEffort: debtEffort === NONE ? '' : debtEffort } : {}),
    ...(Object.keys(customChanges).length ? { customFields: customChanges } : {}),
    ...(addLabels.length ? { addLabels: [...addLabels] } : {}),
    ...(removeLabels.length ? { removeLabels: [...removeLabels] } : {}),
  });
  const changing = $derived(Object.keys(changes).length > 0);

  const errors: Record<string, () => string> = {
    ITEM_ASSIGNEE_INVALID: () => $LL.workItemAssigneeInvalid(),
    ITEM_LABEL_INVALID: () => $LL.workItemLabelInvalid(),
    RELEASE_RELEASED: () => $LL.releaseReleasedError(),
    RELEASE_REMOVE_FORBIDDEN: () => $LL.releaseRemoveForbidden(),
    SPRINT_COMPLETED: () => $PL.sprintClosedError(),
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

  onMount(() => {
    xfetch(`${projectPrefix}/custom-fields`)
      .then(res => res.json())
      .then(result => {
        // several choices can't be set for many items at once, as they'd replace each item's own
        customFields = Array.isArray(result.data) ? result.data.filter((field: CustomField) => field.type !== 'multiselect') : [];
      })
      .catch(() => {
        // the other fields can still be changed
      });
  });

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
      <label class={labelClass} for="bulkType">{$LL.workItemType()}</label>
      <SelectInput bind:value={typeId} id="bulkType">
        <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
        {#each types as entry (entry.id)}
          <option value={entry.id}>{itemLookupName(entry, 'types', $LL)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="bulkPriority">{$LL.workItemPriority()}</label>
      <SelectInput bind:value={priorityId} id="bulkPriority">
        <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
        <option value="">{$LL.workItemNone()}</option>
        {#each priorities as entry (entry.id)}
          <option value={entry.id}>{itemLookupName(entry, 'priorities', $LL)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="bulkParentMode">{$LL.workItemParent()}</label>
      <SelectInput bind:value={parentMode} id="bulkParentMode">
        <option value="keep">{$LL.workItemsBulkKeep()}</option>
        <option value="none">{$LL.workItemsBulkParentNone()}</option>
        {#if parentLevel !== undefined}
          <option value="set">{$LL.workItemsBulkParentChoose()}</option>
        {/if}
      </SelectInput>
      {#if parentMode === 'set' && parentLevel !== undefined}
        <div class="mt-2">
          <ParentSelect
            selected={parent}
            level={parentLevel}
            {projectPrefix}
            id="bulkParent"
            onSelect={chosen => (parent = chosen)}
            {xfetch}
            {notifications}
          />
        </div>
      {/if}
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
    {#if openSprints.length || cooldowns.length}
      <div>
        <label class={labelClass} for="bulkSprint">{$PL.workItemSprint()}</label>
        <SelectInput bind:value={sprintId} id="bulkSprint">
          <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
          <option value="">{$LL.backlog()}</option>
          {#each openSprints as sprint (sprint.id)}
            <option value={sprint.id}>{sprint.name}</option>
          {/each}
          {#each cooldowns as sprint (sprint.id)}
            <option value={cooldownValue(sprint.id)}>{$LL.cooldownAfter({ name: sprint.name })}</option>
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
    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="bulkStartDate">{$LL.workItemStartDate()}</label>
        <TextInput bind:value={startDate} id="bulkStartDate" type="date" disabled={clearStartDate} />
        <label class="mt-1 flex items-center gap-2 text-sm">
          <input type="checkbox" bind:checked={clearStartDate} />
          {$LL.clear()}
        </label>
      </div>
      <div>
        <label class={labelClass} for="bulkEndDate">{$LL.workItemEndDate()}</label>
        <TextInput bind:value={endDate} id="bulkEndDate" type="date" disabled={clearEndDate} />
        <label class="mt-1 flex items-center gap-2 text-sm">
          <input type="checkbox" bind:checked={clearEndDate} />
          {$LL.clear()}
        </label>
      </div>
    </div>
    <div data-testid="bulk-tech-debt">
      <label class={labelClass} for="bulkTechDebt">{$LL.techDebt()}</label>
      <SelectInput bind:value={techDebt} id="bulkTechDebt">
        <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
        <option value="yes">{$LL.techDebtBulkFlag()}</option>
        <option value="no">{$LL.techDebtBulkUnflag()}</option>
      </SelectInput>
      {#if techDebt !== 'no'}
        <div class="mt-2 grid grid-cols-2 gap-2">
          <SelectInput bind:value={debtImpact} aria-label={$LL.techDebtImpact()}>
            <option value={KEEP}>{$LL.techDebtImpact()}: {$LL.workItemsBulkKeep()}</option>
            <option value={NONE}>{$LL.techDebtImpact()}: {$LL.techDebtNotRated()}</option>
            {#each debtRatings as rating (rating)}
              <option value={rating}>{$LL.techDebtImpact()}: {debtRatingName($LL, rating)}</option>
            {/each}
          </SelectInput>
          <SelectInput bind:value={debtEffort} aria-label={$LL.techDebtEffort()}>
            <option value={KEEP}>{$LL.techDebtEffort()}: {$LL.workItemsBulkKeep()}</option>
            <option value={NONE}>{$LL.techDebtEffort()}: {$LL.techDebtNotRated()}</option>
            {#each debtRatings as rating (rating)}
              <option value={rating}>{$LL.techDebtEffort()}: {debtRatingName($LL, rating)}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
    </div>
    {#if featureOn('timeTracking')}
    <div>
      <label class={labelClass} for="bulkEstimate">{$LL.workItemOriginalEstimateHours()}</label>
      <TextInput
        bind:value={estimate}
        id="bulkEstimate"
        type="number"
        min="0"
        max="1000"
        step="0.25"
        disabled={clearEstimate}
      />
      <label class="mt-1 flex items-center gap-2 text-sm">
        <input type="checkbox" bind:checked={clearEstimate} />
        {$LL.clear()}
      </label>
    </div>
    {/if}
    {#if customFields.length}
      <fieldset class="space-y-4" data-testid="bulk-custom-fields">
        <legend class={labelClass}>{$LL.workItemsBulkCustomFields()}</legend>
        {#each customFields as field (field.id)}
          <div>
            <label class="block text-gray-700 mb-1 dark:text-gray-400" for="bulkCustom-{field.id}">{field.name}</label>
            {#if field.type === 'select' || field.type === 'checkbox' || field.type === 'person'}
              <SelectInput
                id="bulkCustom-{field.id}"
                value={customValues[field.id] ?? KEEP}
                onchange={(event: Event) => (customValues[field.id] = (event.target as HTMLSelectElement).value)}
              >
                <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
                <option value="">{$LL.workItemNone()}</option>
                {#if field.type === 'checkbox'}
                  <option value="true">{$LL.yes()}</option>
                  <option value="false">{$LL.no()}</option>
                {:else if field.type === 'person'}
                  {#each users as person (person.id)}
                    <option value={person.id}>{person.name}</option>
                  {/each}
                {:else}
                  {#each field.options as option (option)}
                    <option value={option}>{option}</option>
                  {/each}
                {/if}
              </SelectInput>
            {:else}
              <TextInput
                id="bulkCustom-{field.id}"
                value={customValues[field.id] ?? ''}
                type={field.type === 'number' ? 'number' : field.type === 'date' ? 'date' : 'text'}
                step={field.type === 'number' ? 'any' : undefined}
                maxlength={field.type === 'text' ? 1000 : undefined}
                disabled={customClear[field.id]}
                oninput={(event: Event) => (customValues[field.id] = (event.target as HTMLInputElement).value)}
              />
              <label class="mt-1 flex items-center gap-2 text-sm">
                <input type="checkbox" bind:checked={customClear[field.id]} />
                {$LL.clear()}
              </label>
            {/if}
          </div>
        {/each}
      </fieldset>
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
