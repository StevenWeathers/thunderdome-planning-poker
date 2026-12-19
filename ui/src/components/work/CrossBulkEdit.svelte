<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LabelInput from '../workitem/LabelInput.svelte';
  import { itemLookupName } from '../workitem/itemLookups';
  import { applyCrossChange, loadCrossProjects, lookupChoices } from './crossBulk';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { CrossItem, ItemAssignee } from '../../types/workitem';
  import type { CrossChange, CrossProject, CrossResult, Named } from './crossBulk';

  interface Props {
    /** the items to change, from any number of projects */
    items: CrossItem[];
    toggleClose: () => void;
    /** `chosen` is what the type, status and priority picked are called on screen */
    handleDone: (result: CrossResult, chosen: Partial<Record<Named, string>>) => void;
    xfetch: ApiClient;
  }

  let { items, toggleClose, handleDone, xfetch }: Props = $props();

  // the value of a box left to keep what each item has, as an empty one clears
  const KEEP = 'keep';
  const UNASSIGNED = '';

  let projects = $state.raw<Record<string, CrossProject> | null>(null);
  let status = $state(KEEP);
  let type = $state(KEEP);
  let priority = $state(KEEP);
  let assigneeId = $state(KEEP);
  let startDate = $state('');
  let clearStartDate = $state(false);
  let endDate = $state('');
  let clearEndDate = $state(false);
  let addLabels = $state<string[]>([]);
  let removeLabels = $state<string[]>([]);
  let saving = $state(false);

  const projectCount = $derived(new Set(items.map(item => item.projectId)).size);
  const statuses = $derived(lookupChoices(projects ?? {}, 'statuses'));
  const types = $derived(lookupChoices(projects ?? {}, 'types'));
  const priorities = $derived(lookupChoices(projects ?? {}, 'priorities'));
  // everyone who can be assigned in any of the projects, each project saying if they can in it
  const users = $derived.by(() => {
    const people = new Map<string, ItemAssignee>();
    for (const project of Object.values(projects ?? {})) {
      for (const person of project.users) people.set(person.id, person);
    }

    return [...people.values()].sort((a, b) => a.name.localeCompare(b.name));
  });
  const removable = $derived([...new Set(items.flatMap(item => item.labels ?? []))].sort((a, b) => a.localeCompare(b)));

  const change = $derived<CrossChange>({
    ...(status === KEEP ? {} : { status }),
    ...(type === KEEP ? {} : { type }),
    ...(priority === KEEP ? {} : { priority }),
    ...(assigneeId === KEEP ? {} : { assigneeIds: assigneeId === UNASSIGNED ? [] : [assigneeId] }),
    ...(clearStartDate ? { startDate: '' } : startDate ? { startDate } : {}),
    ...(clearEndDate ? { endDate: '' } : endDate ? { endDate } : {}),
    ...(addLabels.length ? { addLabels: [...addLabels] } : {}),
    ...(removeLabels.length ? { removeLabels: [...removeLabels] } : {}),
  });
  const changing = $derived(Object.keys(change).length > 0);

  async function onSubmit(event: Event) {
    event.preventDefault();
    if (!projects || !changing) return;
    saving = true;
    const made = $state.snapshot(change);
    const label = (kind: 'statuses' | 'types' | 'priorities', name: string | undefined) => {
      const entry = lookupChoices(projects ?? {}, kind).find(choice => choice.name === name);

      return entry && itemLookupName(entry, kind, $LL);
    };
    const chosen = {
      status: label('statuses', made.status),
      type: label('types', made.type),
      priority: label('priorities', made.priority),
    };
    handleDone(await applyCrossChange(xfetch, items, projects, made), chosen);
  }

  onMount(async () => {
    projects = await loadCrossProjects(xfetch, items);
  });

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.workItemsBulkEdit()}>
  <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={onSubmit}>
    <h2 class="font-rajdhani text-2xl font-semibold uppercase dark:text-white">{$LL.workItemsBulkEdit()}</h2>
    <div>
      <p>
        {$LL.workItemsSelected({ count: items.length })} · {$LL.queryViewsBulkProjects({ count: projectCount })}
      </p>
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.queryViewsBulkIntro()}</p>
    </div>

    <div>
      <label class={labelClass} for="crossBulkStatus">{$LL.workItemStatus()}</label>
      <SelectInput bind:value={status} id="crossBulkStatus" disabled={!projects}>
        <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
        {#each statuses as entry (entry.id)}
          <option value={entry.name}>{itemLookupName(entry, 'statuses', $LL)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="crossBulkType">{$LL.workItemType()}</label>
      <SelectInput bind:value={type} id="crossBulkType" disabled={!projects}>
        <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
        {#each types as entry (entry.id)}
          <option value={entry.name}>{itemLookupName(entry, 'types', $LL)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="crossBulkPriority">{$LL.workItemPriority()}</label>
      <SelectInput bind:value={priority} id="crossBulkPriority" disabled={!projects}>
        <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
        <option value="">{$LL.workItemNone()}</option>
        {#each priorities as entry (entry.id)}
          <option value={entry.name}>{itemLookupName(entry, 'priorities', $LL)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="crossBulkAssignee">{$LL.workItemAssignees()}</label>
      <SelectInput bind:value={assigneeId} id="crossBulkAssignee" disabled={!projects}>
        <option value={KEEP}>{$LL.workItemsBulkKeep()}</option>
        <option value={UNASSIGNED}>{$LL.workItemsBulkUnassigned()}</option>
        {#each users as person (person.id)}
          <option value={person.id}>{person.name}</option>
        {/each}
      </SelectInput>
    </div>
    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="crossBulkStartDate">{$LL.workItemStartDate()}</label>
        <TextInput bind:value={startDate} id="crossBulkStartDate" type="date" disabled={clearStartDate} />
        <label class="mt-1 flex items-center gap-2 text-sm">
          <input type="checkbox" bind:checked={clearStartDate} />
          {$LL.clear()}
        </label>
      </div>
      <div>
        <label class={labelClass} for="crossBulkEndDate">{$LL.workItemEndDate()}</label>
        <TextInput bind:value={endDate} id="crossBulkEndDate" type="date" disabled={clearEndDate} />
        <label class="mt-1 flex items-center gap-2 text-sm">
          <input type="checkbox" bind:checked={clearEndDate} />
          {$LL.clear()}
        </label>
      </div>
    </div>
    <div>
      <label class={labelClass} for="crossBulkAddLabels">{$LL.workItemsBulkAddLabels()}</label>
      <LabelInput
        id="crossBulkAddLabels"
        labels={addLabels}
        suggestions={removable}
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

    <div class="text-end">
      <SolidButton type="submit" disabled={!projects || saving || !changing} testid="bulk-apply">
        {$LL.workItemsBulkApply()}
      </SolidButton>
    </div>
  </form>
</Modal>
