<script lang="ts">
  import { useProjectFeatures } from '../project/projectFeatures';
  import { onMount, untrack } from 'svelte';
  import { ExternalLink } from '@lucide/svelte';
  import AssigneeSelect from './AssigneeSelect.svelte';
  import ItemAssignees from './ItemAssignees.svelte';
  import ItemCustomFields from './ItemCustomFields.svelte';
  import ItemLabels from './ItemLabels.svelte';
  import LabelInput from './LabelInput.svelte';
  import ParentSelect from './ParentSelect.svelte';
  import ReporterSelect from './ReporterSelect.svelte';
  import { canMoveStatus, itemColorClasses, itemLookupName } from './itemLookups';
  import { formatHours } from './worklogTime';
  import { debtRatingName, debtRatings } from './techDebt';
  import { formatScore } from './scoring';
  import { offeredReleases } from '../release/releases';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { ItemAssignee, ItemLookupKind, ItemLookups, ItemWorkflow, WorkItem } from '../../types/workitem';

  interface Props {
    item: WorkItem;
    lookups: ItemLookups;
    /** the rules for moving items between statuses */
    workflows?: ItemWorkflow[];
    users: ItemAssignee[];
    releases: Release[];
    sprints: Sprint[];
    /** whether the viewer administers the project */
    isAdmin?: boolean;
    projectId: string;
    projectPrefix: string;
    /** an archived item's values stay as they are */
    readOnly?: boolean;
    /** saves the fields given, answering whether it could */
    onSave: (changes: Record<string, unknown>) => Promise<boolean>;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let {
    item,
    lookups,
    workflows = [],
    users,
    releases,
    sprints,
    isAdmin = false,
    projectId,
    projectPrefix,
    readOnly = false,
    onSave,
    xfetch,
    notifications,
  }: Props = $props();

  let labelSuggestions = $state<string[]>([]);
  // a refused value must not stay in its box looking saved
  let attempt = $state(0);

  const save = (changes: Record<string, unknown>) =>
    onSave(changes).then(saved => {
      if (!saved) {
        attempt += 1;
      }
    });

  // hidden entries are only offered to the item already using them
  const offered = (kind: ItemLookupKind, current: string | null) =>
    lookups[kind].filter(entry => !entry.hidden || entry.id === current);
  const find = (kind: ItemLookupKind, id: string | null) => lookups[kind].find(entry => entry.id === id);
  const levelOf = (typeId: string) => lookups.types.find(entry => entry.id === typeId)?.hierarchyLevel ?? 1;

  const level = $derived(levelOf(item.typeId));
  const parent = $derived(
    item.parentId ? { id: item.parentId, itemKey: item.parentKey, title: item.parentTitle ?? '' } : null,
  );
  const releaseChoices = $derived(offeredReleases(releases, item.releaseId));
  // only admins take an item out of a released release
  const releaseLocked = $derived(!isAdmin && releases.some(entry => entry.id === item.releaseId && entry.releasedAt));
  // completed sprints take nothing new
  const sprintChoices = $derived(sprints.filter(sprint => sprint.state !== 'completed' || sprint.id === item.sprintId));
  const status = $derived(find('statuses', item.statusId));
  // only a web address is made into a link
  const referenceLink = $derived(/^https?:\/\//i.test(item.externalReferenceLink ?? ''));
  const formatDate = (date: string) => new Date(date).toLocaleDateString(undefined, { timeZone: 'UTC' });
  const formatTime = (time: string) => new Date(time).toLocaleString();

  const value = (event: Event) => (event.target as HTMLInputElement | HTMLSelectElement).value;
  const ratingName = (rating?: string) => debtRatingName($LL, rating);

  function changeType(typeId: string) {
    // a parent only fits the level it was chosen for
    save(levelOf(typeId) === level ? { typeId } : { typeId, parentId: '' });
  }

  // typed values are saved on leaving the box or pressing Enter, not as each character arrives
  function saveText(field: 'storyPoints' | 'externalReferenceId' | 'externalReferenceLink', event: Event) {
    const typed = value(event).trim();
    if (typed !== (item[field] ?? '')) {
      save({ [field]: typed });
    }
  }

  // hours, saved as typed once it is a number in range, 0 clears it
  function saveEstimate(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.validity.badInput || !input.checkValidity()) {
      input.value = input.defaultValue;
      return;
    }
    const hours = input.value === '' ? 0 : Number(input.value);
    if (hours !== (item.originalEstimateHours ?? 0)) {
      save({ originalEstimateHours: hours });
    }
  }

  function saveDate(field: 'startDate' | 'endDate', event: Event) {
    const input = event.target as HTMLInputElement;
    // a half typed date has no value yet, which must not clear the saved one
    if (input.validity.badInput) {
      return;
    }
    if (input.value !== (item[field] ?? '')) {
      save({ [field]: input.value });
    }
  }

  function handleKey(event: KeyboardEvent) {
    const input = event.target as HTMLInputElement;
    if (event.key === 'Enter') {
      event.preventDefault();
      input.blur();
    } else if (event.key === 'Escape' && input.value !== input.defaultValue) {
      // puts the saved value back instead of closing what is around the box
      event.preventDefault();
      event.stopPropagation();
      input.value = input.defaultValue;
    }
  }

  onMount(() => {
    if (untrack(() => readOnly)) {
      return;
    }
    xfetch(`${projectPrefix}/item-labels`)
      .then(res => res.json())
      .then(result => (labelSuggestions = result.data))
      .catch(() => {
        // typing a label works without suggestions
      });
  });

  const rowClass = 'grid grid-cols-[7.5rem_minmax(0,1fr)] items-start gap-2';
  const termClass = 'pt-1 text-sm font-semibold text-gray-500 dark:text-gray-400';
  const control =
    'w-full min-h-8 rounded border border-transparent bg-transparent px-2 py-1 text-gray-800 hover:border-gray-300 focus:border-indigo-500 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 dark:text-gray-200 dark:hover:border-gray-600 dark:focus:bg-gray-900';
  const optionClass = 'bg-white text-gray-800 dark:bg-gray-800 dark:text-gray-200';
  const plain = 'px-2 py-1';
  // the shared text inputs, made as quiet as the other controls here
  const quiet =
    '[&_input]:!border [&_input]:!border-transparent [&_input]:!bg-transparent [&_input]:!px-2 [&_input]:!py-1 [&_input]:!text-base [&_input]:!text-gray-800 [&_input:hover]:!border-gray-300 dark:[&_input]:!text-gray-200 dark:[&_input:hover]:!border-gray-600';
  const linkClass = 'text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';

  const featureOn = useProjectFeatures();
</script>

{#snippet open(href: string, label: string)}
  <a class="shrink-0 p-1 {linkClass}" {href} aria-label={label} title={label}>
    <ExternalLink class="h-4 w-4" aria-hidden="true" />
  </a>
{/snippet}

{#key attempt}
  <div class="space-y-4" data-testid="item-fields">
    <div class="flex items-center gap-2">
      <span
        class="h-3 w-3 shrink-0 rounded-full {itemColorClasses[status?.color ?? ''] ?? 'bg-gray-400'}"
        aria-hidden="true"
      ></span>
      {#if readOnly}
        <span class="font-semibold">{status ? itemLookupName(status, 'statuses', $LL) : ''}</span>
      {:else}
        <select
          class="rounded-lg border border-gray-300 bg-gray-100 px-3 py-1.5 font-semibold text-gray-800 dark:border-gray-600 dark:bg-gray-700 dark:text-gray-100"
          aria-label={$LL.workItemStatus()}
          value={item.statusId}
          onchange={event => save({ statusId: value(event) })}
          data-testid="item-status"
        >
          {#each offered('statuses', item.statusId).filter( entry => canMoveStatus(workflows, item.typeId, item.statusId, entry.id), ) as entry (entry.id)}
            <option class={optionClass} value={entry.id}>{itemLookupName(entry, 'statuses', $LL)}</option>
          {/each}
        </select>
      {/if}
    </div>

    <dl class="space-y-2 rounded-lg border border-gray-200 p-3 dark:border-gray-700">
      <div class={rowClass}>
        <dt class={termClass}>{$LL.workItemAssignees()}</dt>
        <dd>
          {#if readOnly}
            <div class={plain}>
              {#if item.assignees.length}
                <ItemAssignees assignees={item.assignees} showNames={true} />
              {:else}
                {$LL.workItemNone()}
              {/if}
            </div>
          {:else}
            <AssigneeSelect
              id="fieldAssignees"
              assignees={item.assignees}
              {users}
              onChange={assigneeIds => save({ assigneeIds })}
            />
          {/if}
          {#if item.importedAssignee}
            <p class="mt-1 text-sm text-gray-600 dark:text-gray-400" data-testid="imported-assignee">
              {$LL.workItemImportedName({ name: item.importedAssignee })}
            </p>
          {/if}
        </dd>
      </div>

      <div class={rowClass}>
        <dt class={termClass}><label for="fieldPriority">{$LL.workItemPriority()}</label></dt>
        <dd>
          {#if readOnly}
            {@const entry = find('priorities', item.priorityId)}
            <div class={plain}>{entry ? itemLookupName(entry, 'priorities', $LL) : $LL.workItemNone()}</div>
          {:else}
            <select
              id="fieldPriority"
              class={control}
              value={item.priorityId ?? ''}
              onchange={event => save({ priorityId: value(event) })}
            >
              <option class={optionClass} value="">{$LL.workItemNone()}</option>
              {#each offered('priorities', item.priorityId) as entry (entry.id)}
                <option class={optionClass} value={entry.id}>{itemLookupName(entry, 'priorities', $LL)}</option>
              {/each}
            </select>
          {/if}
        </dd>
      </div>

      <div class={rowClass}>
        <dt class={termClass}><label for="fieldType">{$LL.workItemType()}</label></dt>
        <dd>
          {#if readOnly}
            {@const entry = find('types', item.typeId)}
            <div class={plain}>{entry ? itemLookupName(entry, 'types', $LL) : ''}</div>
          {:else}
            <select id="fieldType" class={control} value={item.typeId} onchange={event => changeType(value(event))}>
              {#each offered('types', item.typeId) as entry (entry.id)}
                <option class={optionClass} value={entry.id}>{itemLookupName(entry, 'types', $LL)}</option>
              {/each}
            </select>
          {/if}
        </dd>
      </div>

      {#if level > 0 || item.parentId}
        <div class={rowClass}>
          <dt class={termClass}><label for="fieldParent">{$LL.workItemParent()}</label></dt>
          <dd class="flex items-center gap-1">
            {#if readOnly}
              <div class="{plain} flex-1" dir="ltr">{item.parentKey || $LL.workItemNone()}</div>
            {:else}
              <div class="min-w-0 flex-1 {quiet}">
                <ParentSelect
                  id="fieldParent"
                  selected={parent}
                  level={level - 1}
                  {projectPrefix}
                  onSelect={chosen => save({ parentId: chosen?.id ?? '' })}
                  {xfetch}
                  {notifications}
                />
              </div>
            {/if}
          </dd>
        </div>
      {/if}

      {#if featureOn('releases') && (releaseChoices.length || item.releaseId)}
        <div class={rowClass}>
          <dt class={termClass}><label for="fieldRelease">{$LL.workItemRelease()}</label></dt>
          <dd class="flex items-center gap-1">
            {#if readOnly}
              <div class="{plain} flex-1">{item.releaseName || $LL.workItemNone()}</div>
            {:else}
              <select
                id="fieldRelease"
                class={control}
                value={item.releaseId ?? ''}
                disabled={releaseLocked}
                title={releaseLocked ? $LL.releaseRemoveForbidden() : undefined}
                onchange={event => save({ releaseId: value(event) })}
              >
                <option class={optionClass} value="">{$LL.workItemNone()}</option>
                {#each releaseChoices as release (release.id)}
                  <option class={optionClass} value={release.id}>{release.name}</option>
                {/each}
              </select>
            {/if}
            {#if item.releaseId}
              {@render open(`${appRoutes.projects}/${projectId}/releases/${item.releaseId}`, item.releaseName ?? '')}
            {/if}
          </dd>
        </div>
      {/if}

      {#if featureOn('sprints') && (sprintChoices.length || item.sprintId)}
        <div class={rowClass}>
          <dt class={termClass}><label for="fieldSprint">{$LL.workItemSprint()}</label></dt>
          <dd class="flex items-center gap-1">
            {#if readOnly}
              <div class="{plain} flex-1">{item.sprintName || $LL.workItemNone()}</div>
            {:else}
              <select
                id="fieldSprint"
                class={control}
                value={item.sprintId ?? ''}
                onchange={event => save({ sprintId: value(event) })}
              >
                <option class={optionClass} value="">{$LL.workItemNone()}</option>
                {#each sprintChoices as sprint (sprint.id)}
                  <option class={optionClass} value={sprint.id}>{sprint.name}</option>
                {/each}
              </select>
            {/if}
            {#if item.sprintId}
              {@render open(`${appRoutes.projects}/${projectId}/sprints/${item.sprintId}`, item.sprintName ?? '')}
            {/if}
          </dd>
        </div>
      {/if}

      <div class={rowClass}>
        <dt class={termClass}><label for="fieldPoints">{$LL.workItemStoryPoints()}</label></dt>
        <dd>
          {#if readOnly}
            <div class={plain}>{item.storyPoints || $LL.workItemNone()}</div>
          {:else}
            <input
              id="fieldPoints"
              class={control}
              value={item.storyPoints}
              maxlength="8"
              placeholder={$LL.workItemNone()}
              onblur={event => saveText('storyPoints', event)}
              onkeydown={handleKey}
            />
          {/if}
        </dd>
      </div>

      {#if featureOn('timeTracking')}
      <div class={rowClass}>
        <dt class={termClass}><label for="fieldEstimate">{$LL.workItemOriginalEstimateHours()}</label></dt>
        <dd>
          {#if readOnly}
            <div class={plain}>{item.originalEstimateHours ? formatHours(item.originalEstimateHours) : $LL.workItemNone()}</div>
          {:else}
            <input
              id="fieldEstimate"
              class={control}
              type="number"
              min="0"
              max="1000"
              step="0.25"
              value={item.originalEstimateHours || ''}
              placeholder={$LL.workItemNone()}
              onblur={saveEstimate}
              onkeydown={handleKey}
            />
          {/if}
        </dd>
      </div>

      {/if}

      {#if item.score != null}
        <div class={rowClass} data-testid="item-score">
          <dt class={termClass}>{$LL.scoringScore()}</dt>
          <dd class={plain} dir="ltr">{formatScore(item.score)}</dd>
        </div>
      {/if}

      <div class={rowClass} data-testid="item-tech-debt">
        <dt class={termClass}><label for="fieldTechDebt">{$LL.techDebt()}</label></dt>
        <dd>
          {#if readOnly}
            <div class={plain}>
              {#if item.techDebt}
                {$LL.techDebtYes()}{#if item.debtImpact || item.debtEffort}
                  ({$LL.techDebtImpact()}: {ratingName(item.debtImpact)}, {$LL.techDebtEffort()}: {ratingName(item.debtEffort)}){/if}
              {:else}
                {$LL.workItemNone()}
              {/if}
            </div>
          {:else}
            <label class="flex items-center gap-2 py-1">
              <input
                id="fieldTechDebt"
                type="checkbox"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500 dark:border-gray-600 dark:bg-gray-700"
                checked={item.techDebt ?? false}
                onchange={event => save({ techDebt: (event.target as HTMLInputElement).checked })}
              />
              <span class="text-sm text-gray-700 dark:text-gray-300">{$LL.techDebtYes()}</span>
            </label>
            {#if item.techDebt}
              <div class="mt-1 grid grid-cols-1 gap-1">
                {#each [{ field: 'debtImpact', label: $LL.techDebtImpact() }, { field: 'debtEffort', label: $LL.techDebtEffort() }] as rated (rated.field)}
                  <select
                    class={control}
                    aria-label={rated.label}
                    data-testid="item-{rated.field}"
                    value={item[rated.field as 'debtImpact' | 'debtEffort'] ?? ''}
                    onchange={event => save({ [rated.field]: value(event) })}
                  >
                    <option class={optionClass} value="">{rated.label}: {$LL.techDebtNotRated()}</option>
                    {#each debtRatings as rating (rating)}
                      <option class={optionClass} value={rating}>{rated.label}: {ratingName(rating)}</option>
                    {/each}
                  </select>
                {/each}
              </div>
            {/if}
          {/if}
        </dd>
      </div>

      <div class={rowClass}>
        <dt class={termClass}><label for="fieldLabels">{$LL.workItemLabels()}</label></dt>
        <dd class={quiet}>
          {#if readOnly}
            <div class={plain}>
              {#if item.labels?.length}
                <ItemLabels labels={item.labels} />
              {:else}
                {$LL.workItemNone()}
              {/if}
            </div>
          {:else}
            <LabelInput
              id="fieldLabels"
              labels={item.labels ?? []}
              suggestions={labelSuggestions}
              onChange={labels => save({ labels })}
            />
          {/if}
        </dd>
      </div>

      <div class={rowClass}>
        <dt class={termClass}><label for="fieldReporter">{$LL.workItemReporter()}</label></dt>
        <dd class={quiet}>
          {#if readOnly}
            <div class={plain}>
              {#if item.reporter}
                <ItemAssignees assignees={[item.reporter]} showNames={true} />
              {:else}
                {$LL.workItemNone()}
              {/if}
            </div>
          {:else}
            <ReporterSelect
              id="fieldReporter"
              selected={item.reporter ?? null}
              {projectPrefix}
              onSelect={person => save({ reporterId: person.id })}
              {xfetch}
              {notifications}
            />
          {/if}
          {#if item.importedReporter}
            <p class="mt-1 text-sm text-gray-600 dark:text-gray-400" data-testid="imported-reporter">
              {$LL.workItemImportedName({ name: item.importedReporter })}
            </p>
          {/if}
        </dd>
      </div>

      {#each [['startDate', 'fieldStart', $LL.workItemStartDate()], ['endDate', 'fieldEnd', $LL.workItemEndDate()]] as const as [field, id, label] (field)}
        <div class={rowClass}>
          <dt class={termClass}><label for={id}>{label}</label></dt>
          <dd>
            {#if readOnly}
              <div class={plain}>{item[field] ? formatDate(item[field]) : $LL.workItemNone()}</div>
            {:else}
              <input
                {id}
                type="date"
                class={control}
                value={item[field]}
                onblur={event => saveDate(field, event)}
                onkeydown={handleKey}
              />
            {/if}
          </dd>
        </div>
      {/each}

      <div class={rowClass}>
        <dt class={termClass}><label for="fieldReference">{$LL.workItemReferenceId()}</label></dt>
        <dd class="break-all">
          {#if readOnly}
            <div class={plain}>{item.externalReferenceId || $LL.workItemNone()}</div>
          {:else}
            <input
              id="fieldReference"
              class={control}
              value={item.externalReferenceId}
              maxlength="100"
              placeholder={$LL.workItemNone()}
              onblur={event => saveText('externalReferenceId', event)}
              onkeydown={handleKey}
            />
          {/if}
        </dd>
      </div>

      <div class={rowClass}>
        <dt class={termClass}><label for="fieldReferenceLink">{$LL.workItemReferenceLink()}</label></dt>
        <dd class="flex items-center gap-1 break-all">
          {#if readOnly}
            <div class="{plain} flex-1">{item.externalReferenceLink || $LL.workItemNone()}</div>
          {:else}
            <input
              id="fieldReferenceLink"
              type="url"
              class={control}
              value={item.externalReferenceLink}
              maxlength="2048"
              placeholder={$LL.workItemNone()}
              onblur={event => saveText('externalReferenceLink', event)}
              onkeydown={handleKey}
            />
          {/if}
          {#if referenceLink}
            <a
              class="shrink-0 p-1 {linkClass}"
              href={item.externalReferenceLink}
              target="_blank"
              rel="noopener noreferrer"
              aria-label={item.externalReferenceId || item.externalReferenceLink}
            >
              <ExternalLink class="h-4 w-4" aria-hidden="true" />
            </a>
          {/if}
        </dd>
      </div>
    </dl>

    <ItemCustomFields {item} {projectPrefix} {readOnly} {xfetch} {notifications} />

    <div class="space-y-1 text-sm text-gray-500 dark:text-gray-400">
      {#if item.createdAt}
        <p>{$LL.workItemCreatedAt({ time: formatTime(item.createdAt) })}</p>
      {/if}
      {#if item.updatedAt}
        <p>{$LL.workItemUpdatedAt({ time: formatTime(item.updatedAt) })}</p>
      {/if}
    </div>
  </div>
{/key}
