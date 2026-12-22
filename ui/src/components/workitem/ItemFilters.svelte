<script module lang="ts">
  export { emptyItemFilters, type ItemFilterValues } from './itemFilters';
</script>

<script lang="ts">
  import { untrack } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import ItemViews from './ItemViews.svelte';
  import ParentSelect, { type ParentChoice } from './ParentSelect.svelte';
  import { emptyItemFilters, fieldRef, type ItemFilterName, type ItemFilterValues } from './itemFilters';
  import ItemQueryBox from './ItemQueryBox.svelte';
  import type { ItemLayout } from './itemTable';
  import { cooldownSprint, cooldownValue, openCooldowns } from '../sprint/cooldown';
  import { useProjectFeatures } from '../project/projectFeatures';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import { itemLookupName } from './itemLookups';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { CustomField, ItemAssignee, ItemLookupKind, ItemLookups } from '../../types/workitem';

  interface Props {
    filters: ItemFilterValues;
    lookups: ItemLookups;
    users: ItemAssignee[];
    /** the labels that can be filtered by */
    labels?: string[];
    releases?: Release[];
    sprints?: Sprint[];
    /** the project's custom fields, which can be filtered by */
    customFields?: CustomField[];
    onChange: (filters: ItemFilterValues) => void;
    /** what the server said was wrong with the query, shown beneath it */
    queryError?: string;
    /** which filters to offer, all of them when left out */
    fields?: ItemFilterName[];
    /** with these the parent can be searched for, and views are saved and chosen */
    projectPrefix?: string;
    /** how the items are shown, saved and chosen along with the views */
    layout?: ItemLayout;
    onApplyLayout?: (layout: ItemLayout) => void;
    /** project admins share views with the project */
    canShare?: boolean;
    xfetch?: ApiClient;
    notifications?: NotificationService;
  }

  let {
    filters,
    lookups,
    users,
    labels = [],
    releases = [],
    sprints = [],
    customFields = [],
    queryError = '',
    onChange,
    fields,
    projectPrefix,
    xfetch,
    notifications,
    canShare = false,
    layout,
    onApplyLayout,
  }: Props = $props();

  const offers = (field: ItemFilterName) => !fields || fields.includes(field);

  let search = $state(untrack(() => filters.search));

  const selects = $derived([
    { field: 'typeId' as const, kind: 'types' as ItemLookupKind, label: $LL.workItemFilterType() },
    { field: 'statusId' as const, kind: 'statuses' as ItemLookupKind, label: $LL.workItemFilterStatus() },
    { field: 'priorityId' as const, kind: 'priorities' as ItemLookupKind, label: $LL.workItemFilterPriority() },
  ]);

  function set(field: keyof ItemFilterValues, value: string) {
    onChange({ ...filters, search: search.trim(), [field]: value });
  }

  // the parent is known by its ID in the address, and by its key and title for people
  let parent = $state<ParentChoice | null>(null);

  $effect(() => {
    const id = filters.parentId;
    if (id === '') {
      parent = null;
    } else if (parent?.id !== id && xfetch && projectPrefix) {
      xfetch(`${projectPrefix}/items/${id}`)
        .then(res => res.json())
        .then(result => {
          if (filters.parentId === id) {
            parent = { id, itemKey: result.data.itemKey, title: result.data.title };
          }
        })
        .catch(() => {
          // the item is gone, and so are its children
          parent = { id, itemKey: id, title: '' };
        });
    }
  });

  // what a custom field is filtered by is kept under its name for lists, and left out when empty
  function setField(ref: `cf.${string}`, value: string) {
    const next: ItemFilterValues = { ...filters, search: search.trim(), [ref]: value.trim() };
    if (value.trim() === '') {
      delete next[ref];
    }
    onChange(next);
  }

  // a number or date is one value, or a range from one to another that may be left open
  const rangeOf = (value: string) => {
    const [from = '', to = ''] = value.includes('..') ? value.split('..') : [value, value];
    return { from, to };
  };

  function setRange(ref: `cf.${string}`, from: string, to: string) {
    setField(ref, from === '' && to === '' ? '' : from === to ? from : `${from}..${to}`);
  }

  function handleSearch(event: Event) {
    event.preventDefault();
    set('search', search.trim());
  }

  const featureOn = useProjectFeatures();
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

  {#if offers('query')}
    <div class="sm:col-span-2 lg:col-span-6">
      <ItemQueryBox
        value={filters.query}
        source={{ lookups, users, labels, sprints, releases, customFields }}
        error={queryError}
        onRun={query => set('query', query)}
      />
    </div>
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
      aria-label={$PL.sprintFilter()}
      onchange={(event: Event) => set('sprintId', (event.target as HTMLSelectElement).value)}
    >
      <option value="">{$PL.sprintAll()}</option>
      <option value="none">{$PL.sprintNone()}</option>
      {#each sprints as sprint (sprint.id)}
        <option value={sprint.id}>{sprint.name}</option>
      {/each}
      {#each openCooldowns(sprints, featureOn('cooldown'), cooldownSprint(filters.sprintId)) as sprint (sprint.id)}
        <option value={cooldownValue(sprint.id)}>{$LL.cooldownAfter({ name: sprint.name })}</option>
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

  {#if offers('reporterId')}
    <SelectInput
      value={filters.reporterId}
      aria-label={$LL.workItemFilterReporter()}
      onchange={(event: Event) => set('reporterId', (event.target as HTMLSelectElement).value)}
    >
      <option value="">{$LL.workItemFilterReporter()}</option>
      {#each users as reporter (reporter.id)}
        <option value={reporter.id}>{reporter.name}</option>
      {/each}
    </SelectInput>
  {/if}

  {#if offers('parentId') && xfetch && notifications && projectPrefix}
    <div class="flex min-w-0 lg:col-span-2" data-testid="item-filter-parent">
      <ParentSelect
        id="item-filter-parent"
        placeholder={$LL.workItemFilterParent()}
        selected={parent}
        projectPrefix={projectPrefix}
        {xfetch}
        {notifications}
        onSelect={choice => {
          parent = choice;
          set('parentId', choice?.id ?? '');
        }}
      />
    </div>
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

  {#if offers('techDebt')}
    <SelectInput
      value={filters.techDebt}
      aria-label={$LL.techDebt()}
      onchange={(event: Event) => set('techDebt', (event.target as HTMLSelectElement).value)}
      data-testid="item-filter-tech-debt"
    >
      <option value="">{$LL.techDebtFilterAny()}</option>
      <option value="true">{$LL.techDebtFilterOnly()}</option>
    </SelectInput>
  {/if}

  {#if offers('scored')}
    <SelectInput
      value={filters.scored}
      aria-label={$LL.scoringScore()}
      onchange={(event: Event) => set('scored', (event.target as HTMLSelectElement).value)}
      data-testid="item-filter-scored"
    >
      <option value="">{$LL.scoringFilterAny()}</option>
      <option value="true">{$LL.scoringFilterScored()}</option>
      <option value="false">{$LL.scoringFilterUnscored()}</option>
    </SelectInput>
  {/if}

  {#if offers('minScore')}
    <div class="min-w-32">
      <TextInput
        type="number"
        value={filters.minScore}
        aria-label={$LL.scoringMinScore()}
        placeholder={$LL.scoringMinScore()}
        onchange={(event: Event) => set('minScore', (event.target as HTMLInputElement).value)}
        data-testid="item-filter-min-score"
      />
    </div>
  {/if}

  {#if offers('unmetAcceptance')}
    <SelectInput
      value={filters.unmetAcceptance}
      aria-label={$LL.workItemFilterAcceptance()}
      onchange={(event: Event) => set('unmetAcceptance', (event.target as HTMLSelectElement).value)}
      data-testid="item-filter-acceptance"
    >
      <option value="">{$LL.workItemFilterAcceptanceAny()}</option>
      <option value="true">{$LL.workItemFilterAcceptanceUnmet()}</option>
    </SelectInput>
  {/if}

  {#if offers('approval')}
    <SelectInput
      value={filters.approval}
      aria-label={$LL.wikiApprovalFilter()}
      onchange={(event: Event) => set('approval', (event.target as HTMLSelectElement).value)}
      data-testid="item-filter-approval"
    >
      <option value="">{$LL.wikiApprovalFilter()}: {$LL.wikiApprovalAny()}</option>
      <option value="draft">{$LL.wikiApprovalStatusDraft()}</option>
      <option value="in_review">{$LL.wikiApprovalStatusInReview()}</option>
      <option value="approved">{$LL.wikiApprovalStatusApproved()}</option>
      <option value="changes_requested">{$LL.wikiApprovalStatusChangesRequested()}</option>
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

  {#each customFields as field (field.id)}
    {@const ref = fieldRef(field.id)}
    {@const current = filters[ref] ?? ''}
    {#if field.type === 'person'}
      <SelectInput
        value={current}
        aria-label={field.name}
        onchange={(event: Event) => setField(ref, (event.target as HTMLSelectElement).value)}
        data-testid="item-filter-field-{field.id}"
      >
        <option value="">{field.name}</option>
        {#each users as person (person.id)}
          <option value={person.id}>{person.name}</option>
        {/each}
      </SelectInput>
    {:else if field.type === 'select' || field.type === 'multiselect'}
      <SelectInput
        value={current}
        aria-label={field.name}
        onchange={(event: Event) => setField(ref, (event.target as HTMLSelectElement).value)}
        data-testid="item-filter-field-{field.id}"
      >
        <option value="">{field.name}</option>
        {#each field.options as option (option)}
          <option value={option}>{option}</option>
        {/each}
      </SelectInput>
    {:else if field.type === 'checkbox'}
      <SelectInput
        value={current}
        aria-label={field.name}
        onchange={(event: Event) => setField(ref, (event.target as HTMLSelectElement).value)}
        data-testid="item-filter-field-{field.id}"
      >
        <option value="">{field.name}</option>
        <option value="true">{field.name}: {$LL.yes()}</option>
        <option value="false">{field.name}: {$LL.no()}</option>
      </SelectInput>
    {:else if field.type === 'number' || field.type === 'date'}
      {@const range = rangeOf(current)}
      <div class="grid grid-cols-2 gap-2 lg:col-span-2" data-testid="item-filter-field-{field.id}">
        <TextInput
          type={field.type}
          value={range.from}
          aria-label={$LL.customFieldFilterFrom({ name: field.name })}
          placeholder={$LL.customFieldFilterFrom({ name: field.name })}
          onchange={(event: Event) => setRange(ref, (event.target as HTMLInputElement).value, range.to)}
        />
        <TextInput
          type={field.type}
          value={range.to}
          aria-label={$LL.customFieldFilterTo({ name: field.name })}
          placeholder={$LL.customFieldFilterTo({ name: field.name })}
          onchange={(event: Event) => setRange(ref, range.from, (event.target as HTMLInputElement).value)}
        />
      </div>
    {:else}
      <TextInput
        value={current}
        aria-label={field.name}
        placeholder={field.name}
        maxlength={255}
        onchange={(event: Event) => setField(ref, (event.target as HTMLInputElement).value)}
        data-testid="item-filter-field-{field.id}"
      />
    {/if}
  {/each}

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

{#if xfetch && notifications && projectPrefix}
  <ItemViews
    {filters}
    {projectPrefix}
    {xfetch}
    {notifications}
    {fields}
    {canShare}
    {layout}
    {onApplyLayout}
    onApply={values => {
      search = values.search;
      onChange(values);
    }}
  />
{/if}
