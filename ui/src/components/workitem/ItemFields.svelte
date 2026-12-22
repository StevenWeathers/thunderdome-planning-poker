<script lang="ts">
  import { useProjectFeatures } from '../project/projectFeatures';
  import { onMount, untrack } from 'svelte';
  import { ExternalLink } from '@lucide/svelte';
  import AssigneeSelect from './AssigneeSelect.svelte';
  import ItemAssignees from './ItemAssignees.svelte';
  import ItemCustomFields from './ItemCustomFields.svelte';
  import ItemLabels from './ItemLabels.svelte';
  import ItemSkills from './ItemSkills.svelte';
  import LabelInput from './LabelInput.svelte';
  import ParentSelect from './ParentSelect.svelte';
  import ReporterSelect from './ReporterSelect.svelte';
  import { canMoveStatus, itemColorClasses, itemLookupName } from './itemLookups';
  import { dateChange, estimateChange, textChange, typeChange, type DateField, type TextField } from './itemFieldChanges';
  import { formatHours } from './worklogTime';
  import ItemScheduleField from './ItemScheduleField.svelte';
  import ItemTechDebtField from './ItemTechDebtField.svelte';
  import { control, linkClass, optionClass, plain, rowClass, termClass } from './itemFieldStyles';
  import { formatScore } from './scoring';
  import { offeredReleases } from '../release/releases';
  import { appRoutes } from '../../config';
  import { cooldownSprint, cooldownValue, openCooldowns } from '../sprint/cooldown';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type {
    ItemAssignee,
    ItemLookupKind,
    ItemLookups,
    ItemSkillCatalog,
    ItemSkillHolder,
    ItemWorkflow,
    WorkItem,
  } from '../../types/workitem';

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
  let skillCatalog = $state<ItemSkillCatalog | null>(null);
  let holders = $state<ItemSkillHolder[]>([]);
  const skills = $derived(item.skills ?? []);
  // who has the skills is read again only when what is needed changes
  const neededSkills = $derived(skills.length ? `${item.id}:${skills.map(skill => skill.id).join()}` : '');

  $effect(() => {
    const needed = neededSkills;
    holders = [];
    // an item can become editable while it is shown, as when restored
    if (!needed || readOnly) {
      return;
    }
    let current = true;
    untrack(() =>
      xfetch(`${projectPrefix}/items/${item.id}/skill-holders`)
        .then(res => res.json())
        .then(result => {
          if (current) {
            holders = result.data ?? [];
          }
        })
        .catch(() => {
          // assigning works without them
        }),
    );

    return () => (current = false);
  });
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
  // a pitch is only ever bet into a sprint
  const cooldowns = $derived(
    openCooldowns(sprints, featureOn('cooldown') && !item.pitch, item.cooldownSprintId).map(sprint => ({
      id: cooldownValue(sprint.id),
      name: $LL.cooldownAfter({ name: sprint.name }),
    })),
  );
  const scheduleId = $derived(item.cooldownSprintId ? cooldownValue(item.cooldownSprintId) : item.sprintId);

  function saveSprint(value: string) {
    const cooldown = cooldownSprint(value);
    save(
      cooldown
        ? { cooldownSprintId: cooldown }
        : { sprintId: value, ...(item.cooldownSprintId ? { cooldownSprintId: '' } : {}) },
    );
  }
  const status = $derived(find('statuses', item.statusId));
  // only a web address is made into a link
  const referenceLink = $derived(/^https?:\/\//i.test(item.externalReferenceLink ?? ''));
  const formatDate = (date: string) => new Date(date).toLocaleDateString(undefined, { timeZone: 'UTC' });
  const formatTime = (time: string) => new Date(time).toLocaleString();

  const value = (event: Event) => (event.target as HTMLInputElement | HTMLSelectElement).value;

  function changeType(typeId: string) {
    save(typeChange(typeId, levelOf(typeId) === level));
  }

  // typed values are saved on leaving the box or pressing Enter, not as each character arrives
  function saveText(field: TextField, event: Event) {
    const changes = textChange(field, value(event), item);
    if (changes) {
      save(changes);
    }
  }

  // hours, saved as typed once it is a number in range, 0 clears it
  function saveEstimate(event: Event) {
    const input = event.target as HTMLInputElement;
    const valid = !input.validity.badInput && input.checkValidity();
    if (!valid) {
      input.value = input.defaultValue;
    }
    const changes = estimateChange(input.value, valid, item);
    if (changes) {
      save(changes);
    }
  }

  function saveDate(field: DateField, event: Event) {
    const input = event.target as HTMLInputElement;
    const changes = dateChange(field, input.value, input.validity.badInput, item);
    if (changes) {
      save(changes);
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

  $effect(() => {
    if (readOnly) {
      return;
    }
    untrack(() =>
      xfetch(`${projectPrefix}/item-skills`)
        .then(res => res.json())
        .then(result => (skillCatalog = result.data))
        .catch(() => {
          notifications.danger($LL.workItemSkillsError());
        }),
    );
  });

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

  // the shared text inputs, made as quiet as the other controls here
  const quiet =
    '[&_input]:!border [&_input]:!border-transparent [&_input]:!bg-transparent [&_input]:!px-2 [&_input]:!py-1 [&_input]:!text-base [&_input]:!text-gray-800 [&_input:hover]:!border-gray-300 dark:[&_input]:!text-gray-200 dark:[&_input:hover]:!border-gray-600';

  const featureOn = useProjectFeatures();
</script>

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
              {skills}
              {holders}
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

      {#if skills.length || (!readOnly && skillCatalog?.enabled)}
        <div class={rowClass}>
          <dt class={termClass}>
            {#if readOnly}{$LL.workItemSkills()}{:else}<label for="fieldSkills">{$LL.workItemSkills()}</label>{/if}
          </dt>
          <dd>
            <ItemSkills
              id="fieldSkills"
              {skills}
              choices={skillCatalog?.skills ?? []}
              {readOnly}
              onChange={skillIds => save({ skillIds })}
            />
          </dd>
        </div>
      {/if}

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
        <ItemScheduleField
          id="fieldRelease"
          label={$LL.workItemRelease()}
          choices={releaseChoices}
          currentId={item.releaseId}
          currentName={item.releaseName}
          {readOnly}
          lockedReason={releaseLocked ? $LL.releaseRemoveForbidden() : undefined}
          href={`${appRoutes.projects}/${projectId}/releases/${item.releaseId}`}
          onChange={id => save({ releaseId: id })}
        />
      {/if}

      {#if featureOn('sprints') && (sprintChoices.length || cooldowns.length || item.sprintId)}
        <ItemScheduleField
          id="fieldSprint"
          label={$PL.workItemSprint()}
          choices={[...sprintChoices, ...cooldowns]}
          currentId={scheduleId}
          currentName={item.cooldownSprintId
            ? $LL.cooldownAfter({ name: item.cooldownSprintName ?? '' })
            : item.sprintName}
          {readOnly}
          href={`${appRoutes.projects}/${projectId}/sprints/${item.cooldownSprintId || item.sprintId}`}
          onChange={saveSprint}
        />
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

      <ItemTechDebtField {item} {readOnly} onSave={save} />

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
