<script module lang="ts">
  export type ItemFilterValues = {
    search: string;
    typeId: string;
    statusId: string;
    priorityId: string;
    assigneeId: string;
    label: string;
    /** a release, or 'none' for the items in none */
    releaseId: string;
    /** a sprint, or 'none' for the items in none */
    sprintId: string;
    /** 'true' lists the archived items instead of the active ones */
    archived: string;
    /** 'true' lists only the flagged items */
    flagged: string;
  };

  export const emptyItemFilters = (): ItemFilterValues => ({
    search: '',
    typeId: '',
    statusId: '',
    priorityId: '',
    assigneeId: '',
    label: '',
    releaseId: '',
    sprintId: '',
    archived: '',
    flagged: '',
  });
</script>

<script lang="ts">
  import { untrack } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { itemLookupName } from './itemLookups';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { ItemAssignee, ItemLookupKind, ItemLookups } from '../../types/workitem';

  interface Props {
    filters: ItemFilterValues;
    lookups: ItemLookups;
    users: ItemAssignee[];
    /** the labels that can be filtered by */
    labels?: string[];
    releases?: Release[];
    sprints?: Sprint[];
    onChange: (filters: ItemFilterValues) => void;
    /** which filters to offer, all of them when left out */
    fields?: (keyof ItemFilterValues)[];
  }

  let { filters, lookups, users, labels = [], releases = [], sprints = [], onChange, fields }: Props = $props();

  const offers = (field: keyof ItemFilterValues) => !fields || fields.includes(field);

  let search = $state(untrack(() => filters.search));

  const selects = $derived([
    { field: 'typeId' as const, kind: 'types' as ItemLookupKind, label: $LL.workItemFilterType() },
    { field: 'statusId' as const, kind: 'statuses' as ItemLookupKind, label: $LL.workItemFilterStatus() },
    { field: 'priorityId' as const, kind: 'priorities' as ItemLookupKind, label: $LL.workItemFilterPriority() },
  ]);

  function set(field: keyof ItemFilterValues, value: string) {
    onChange({ ...filters, search: search.trim(), [field]: value });
  }

  function handleSearch(event: Event) {
    event.preventDefault();
    set('search', search.trim());
  }
</script>

<div class="grid items-center gap-3 p-4 sm:grid-cols-2 lg:grid-cols-6">
  {#if offers('search')}
    <form onsubmit={handleSearch} role="search" class="lg:col-span-2">
      <TextInput
        bind:value={search}
        type="search"
        aria-label={$LL.workItemSearch()}
        placeholder={$LL.workItemSearch()}
        maxlength={255}
      />
    </form>
  {/if}

  {#each selects.filter(select => offers(select.field)) as select (select.field)}
    <SelectInput
      value={filters[select.field]}
      aria-label={select.label}
      onchange={(event: Event) => set(select.field, (event.target as HTMLSelectElement).value)}
    >
      <option value="">{select.label}</option>
      {#each lookups[select.kind] as entry (entry.id)}
        <option value={entry.id}>{itemLookupName(entry, select.kind, $LL)}</option>
      {/each}
    </SelectInput>
  {/each}

  {#if offers('label') && (labels.length || filters.label)}
    <SelectInput
      value={filters.label}
      aria-label={$LL.workItemFilterLabel()}
      onchange={(event: Event) => set('label', (event.target as HTMLSelectElement).value)}
    >
      <option value="">{$LL.workItemFilterLabel()}</option>
      {#each labels as label (label)}
        <option value={label}>{label}</option>
      {/each}
    </SelectInput>
  {/if}

  {#if offers('releaseId') && (releases.length || filters.releaseId)}
    <SelectInput
      value={filters.releaseId}
      aria-label={$LL.releaseFilter()}
      onchange={(event: Event) => set('releaseId', (event.target as HTMLSelectElement).value)}
    >
      <option value="">{$LL.releaseAll()}</option>
      <option value="none">{$LL.releaseNoRelease()}</option>
      {#each releases as release (release.id)}
        <option value={release.id}>{release.name}</option>
      {/each}
    </SelectInput>
  {/if}

  {#if offers('sprintId') && (sprints.length || filters.sprintId)}
    <SelectInput
      value={filters.sprintId}
      aria-label={$LL.sprintFilter()}
      onchange={(event: Event) => set('sprintId', (event.target as HTMLSelectElement).value)}
    >
      <option value="">{$LL.sprintAll()}</option>
      <option value="none">{$LL.sprintNone()}</option>
      {#each sprints as sprint (sprint.id)}
        <option value={sprint.id}>{sprint.name}</option>
      {/each}
    </SelectInput>
  {/if}

  {#if offers('assigneeId')}
    <SelectInput
      value={filters.assigneeId}
      aria-label={$LL.workItemFilterAssignee()}
      onchange={(event: Event) => set('assigneeId', (event.target as HTMLSelectElement).value)}
    >
      <option value="">{$LL.workItemFilterAssignee()}</option>
      {#each users as assignee (assignee.id)}
        <option value={assignee.id}>{assignee.name}</option>
      {/each}
    </SelectInput>
  {/if}

  {#if offers('flagged')}
    <SelectInput
      value={filters.flagged}
      aria-label={$LL.workItemFilterFlag()}
      onchange={(event: Event) => set('flagged', (event.target as HTMLSelectElement).value)}
    >
      <option value="">{$LL.workItemFilterFlagAny()}</option>
      <option value="true">{$LL.workItemFilterFlagged()}</option>
    </SelectInput>
  {/if}

  {#if offers('archived')}
    <div class="lg:col-span-2">
    <SelectInput
      value={filters.archived}
      aria-label={$LL.workItemFilterState()}
      onchange={(event: Event) => set('archived', (event.target as HTMLSelectElement).value)}
    >
      <option value="">{$LL.workItemFilterActive()}</option>
      <option value="true">{$LL.workItemFilterArchived()}</option>
    </SelectInput>
    </div>
  {/if}

  {#if Object.values(filters).some(value => value !== '')}
    <div class="sm:col-span-2 lg:col-span-6">
      <HollowButton
        testid="item-filters-clear"
        onClick={() => {
          search = '';
          onChange(emptyItemFilters());
        }}
      >
        {$LL.workItemClearFilters()}
      </HollowButton>
    </div>
  {/if}
</div>
