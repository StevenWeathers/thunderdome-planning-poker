<script lang="ts">
  import { ChevronDown, ChevronUp, EyeOff, Search, X } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { useBoardView } from './boardView.svelte';
  import { STORY_STATUSES } from './filters';
  import { UNSCHEDULED } from './releases';
  import { useStoryData } from './storyData';
  import { useSharedBoard } from './sharedBoard';
  import { NO_PERSONA, UNASSIGNED, countFilters } from './filters';
  import type { ColorLegend, StoryboardPersona, StoryboardRelease, StoryboardStoryStatus } from '../../types/storyboard';
  import type { ClosedFilter, LinkFilter, PointsFilter } from './filters';

  interface Props {
    colorLegend: ColorLegend[];
    personas: StoryboardPersona[];
    releases: StoryboardRelease[];
    /** the ids of the stories that have the search, in board order */
    hits: string[];
    onJump: (direction: 1 | -1) => void;
    filtersOpen: boolean;
    onToggleFilters: () => void;
  }

  let { colorLegend, personas, releases, hits, onJump, filtersOpen, onToggleFilters }: Props = $props();

  const view = useBoardView();
  const data = useStoryData();
  // a shared storyboard has no story links, and nothing to drag
  const shared = useSharedBoard();

  let searchInput: HTMLInputElement | undefined = $state();

  export function focusSearch() {
    searchInput?.focus();
    searchInput?.select();
  }

  // whole class names, so that they are in the stylesheet
  const swatch: Record<string, string> = {
    gray: 'bg-gray-400',
    red: 'bg-red-400',
    orange: 'bg-orange-400',
    yellow: 'bg-yellow-400',
    green: 'bg-green-400',
    teal: 'bg-teal-400',
    blue: 'bg-blue-400',
    indigo: 'bg-indigo-400',
    purple: 'bg-purple-400',
    pink: 'bg-pink-400',
  };

  const statusLabel = (status: StoryboardStoryStatus) =>
    status === 'todo'
      ? $LL.workItemStatusToDo()
      : status === 'in_progress'
        ? $LL.workItemStatusInProgress()
        : $LL.workItemStatusDone();

  const filterCount = $derived(countFilters(view.filter));
  const activeIndex = $derived(view.activeHit ? hits.indexOf(view.activeHit) : -1);
  const searching = $derived(view.search.trim() !== '');

  const toggle = <T,>(list: T[], item: T): T[] =>
    list.includes(item) ? list.filter(existing => existing !== item) : [...list, item];

  function handleSearchKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter') {
      e.preventDefault();
      onJump(e.shiftKey ? -1 : 1);
    } else if (e.key === 'Escape') {
      if (view.search !== '') {
        view.setSearch('');
      } else {
        searchInput?.blur();
      }
    }
  }

  const selectClasses =
    'rounded border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 text-gray-800 dark:text-gray-200 text-sm py-1 px-2 focus:outline-none focus:border-indigo-500 dark:focus:border-yellow-400';
  const chipClasses = (on: boolean) =>
    `px-2 py-1 rounded-full text-sm border transition-colors ${
      on
        ? 'bg-indigo-600 text-white border-indigo-600 dark:bg-yellow-400 dark:text-gray-900 dark:border-yellow-400'
        : 'bg-white dark:bg-gray-800 text-gray-800 dark:text-gray-200 border-gray-300 dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-700'
    }`;
  const barButton =
    'inline-flex items-center gap-1 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-1.5 text-sm font-semibold text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600';
</script>

<div
  class="px-6 py-2 flex flex-wrap items-center gap-2 border-b border-gray-200 dark:border-gray-700"
  data-testid="story-filter-bar"
>
  <div class="relative">
    <Search class="pointer-events-none absolute start-2 top-2 w-4 h-4 text-gray-500 dark:text-gray-400" />
    <input
      type="search"
      bind:this={searchInput}
      value={view.search}
      oninput={e => view.setSearch(e.currentTarget.value)}
      onkeydown={handleSearchKeydown}
      placeholder={$LL.storyboardSearchPlaceholder()}
      aria-label={$LL.storyboardSearchPlaceholder()}
      class="{selectClasses} ps-8 py-1.5 w-56"
      data-testid="story-search"
    />
  </div>
  {#if searching}
    <span class="text-sm text-gray-700 dark:text-gray-300" aria-live="polite" data-testid="search-count">
      {#if hits.length === 0}
        {$LL.storyboardSearchNone()}
      {:else if activeIndex >= 0}
        {$LL.storyboardSearchCount({ current: activeIndex + 1, total: hits.length })}
      {:else}
        {$LL.storyboardReleaseStoryCount({ count: hits.length })}
      {/if}
    </span>
    <button
      type="button"
      class={barButton}
      onclick={() => onJump(-1)}
      disabled={hits.length === 0}
      aria-label={$LL.storyboardSearchPrevious()}
      title={$LL.storyboardSearchPrevious()}
      data-testid="search-previous"
    >
      <ChevronUp class="w-4 h-4" />
    </button>
    <button
      type="button"
      class={barButton}
      onclick={() => onJump(1)}
      disabled={hits.length === 0}
      aria-label={$LL.storyboardSearchNext()}
      title={$LL.storyboardSearchNext()}
      data-testid="search-next"
    >
      <ChevronDown class="w-4 h-4" />
    </button>
  {/if}
  <button
    type="button"
    class={barButton}
    onclick={onToggleFilters}
    aria-expanded={filtersOpen}
    aria-controls="story-filter-panel"
    data-testid="filters-toggle"
  >
    {$LL.storyboardFilters()}
    {#if filterCount > 0}
      <span
        class="rounded-full bg-indigo-600 dark:bg-yellow-400 text-white dark:text-gray-900 text-xs px-1.5"
        data-testid="filters-count">{filterCount}</span
      >
    {/if}
  </button>
  <button
    type="button"
    class="{barButton} {view.filter.closed === 'open' ? 'ring-2 ring-indigo-500 dark:ring-yellow-400' : ''}"
    onclick={() => view.toggleHideClosed()}
    aria-pressed={view.filter.closed === 'open'}
    data-testid="hide-closed"
  >
    <EyeOff class="w-4 h-4" />{$LL.storyboardHideClosed()}
  </button>
  {#if view.filtering}
    <button type="button" class={barButton} onclick={() => view.clearFilter()} data-testid="filters-clear">
      <X class="w-4 h-4" />{$LL.storyboardFilterClear()}
    </button>
    {#if !shared}
      <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="filter-drag-notice">
        {$LL.storyboardFilterDragOff()}
      </span>
    {/if}
  {/if}
</div>

{#if filtersOpen}
  <div
    id="story-filter-panel"
    class="px-6 py-3 flex flex-wrap gap-x-6 gap-y-3 border-b border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-800/50"
    data-testid="story-filter-panel"
  >
    <fieldset class="flex flex-col gap-1">
      <legend class="text-sm font-semibold text-gray-700 dark:text-gray-300">{$LL.storyboardStoryColor()}</legend>
      <div class="flex flex-wrap gap-2 pt-1">
        {#each colorLegend as color (color.color)}
          {@const on = view.filter.colors.includes(color.color)}
          <button
            type="button"
            class="w-7 h-7 rounded-full {swatch[color.color] ?? 'bg-gray-400'} {on
              ? 'ring-2 ring-offset-2 ring-indigo-600 dark:ring-yellow-400 dark:ring-offset-gray-900'
              : ''}"
            aria-pressed={on}
            aria-label={color.legend ? `${color.color} - ${color.legend}` : color.color}
            title={color.legend ? `${color.color} - ${color.legend}` : color.color}
            onclick={() => view.setFilter({ ...view.filter, colors: toggle(view.filter.colors, color.color) })}
            data-testid="filter-color"
            data-color={color.color}
          ></button>
        {/each}
      </div>
    </fieldset>

    <fieldset class="flex flex-col gap-1">
      <legend class="text-sm font-semibold text-gray-700 dark:text-gray-300">{$LL.storyboardStoryStatus()}</legend>
      <div class="flex flex-wrap gap-2 pt-1">
        {#each STORY_STATUSES as status (status)}
          {@const on = view.filter.statuses.includes(status)}
          <button
            type="button"
            class={chipClasses(on)}
            aria-pressed={on}
            onclick={() => view.setFilter({ ...view.filter, statuses: toggle(view.filter.statuses, status) })}
            data-testid="filter-status"
            data-status={status}
          >
            {statusLabel(status)}
          </button>
        {/each}
      </div>
    </fieldset>

    {#if personas.length > 0}
      <fieldset class="flex flex-col gap-1">
        <legend class="text-sm font-semibold text-gray-700 dark:text-gray-300">{$LL.personas()}</legend>
        <div class="flex flex-wrap gap-2 pt-1">
          {#each personas as persona (persona.id)}
            {@const on = view.filter.personas.includes(persona.id)}
            <button
              type="button"
              class={chipClasses(on)}
              aria-pressed={on}
              onclick={() => view.setFilter({ ...view.filter, personas: toggle(view.filter.personas, persona.id) })}
              data-testid="filter-persona"
            >
              {persona.name}
            </button>
          {/each}
          <button
            type="button"
            class={chipClasses(view.filter.personas.includes(NO_PERSONA))}
            aria-pressed={view.filter.personas.includes(NO_PERSONA)}
            onclick={() => view.setFilter({ ...view.filter, personas: toggle(view.filter.personas, NO_PERSONA) })}
            data-testid="filter-persona-none"
          >
            {$LL.storyboardNoPersona()}
          </button>
        </div>
      </fieldset>
    {/if}

    <div class="flex flex-col gap-1">
      <label for="filter-points" class="text-sm font-semibold text-gray-700 dark:text-gray-300">
        {$LL.storyboardStoryPoints()}
      </label>
      <select
        id="filter-points"
        class={selectClasses}
        value={view.filter.points}
        onchange={e => view.setFilter({ ...view.filter, points: e.currentTarget.value as PointsFilter })}
      >
        <option value="any">{$LL.storyboardFilterAny()}</option>
        <option value="set">{$LL.storyboardFilterWithPoints()}</option>
        <option value="none">{$LL.storyboardNoPoints()}</option>
      </select>
    </div>

    {#if !shared}
      <div class="flex flex-col gap-1">
        <label for="filter-link" class="text-sm font-semibold text-gray-700 dark:text-gray-300">
          {$LL.storyboardStoryLink()}
        </label>
        <select
          id="filter-link"
          class={selectClasses}
          value={view.filter.link}
          onchange={e => view.setFilter({ ...view.filter, link: e.currentTarget.value as LinkFilter })}
        >
          <option value="any">{$LL.storyboardFilterAny()}</option>
          <option value="linked">{$LL.storyboardFilterLinked()}</option>
          <option value="unlinked">{$LL.storyboardFilterUnlinked()}</option>
        </select>
      </div>

    {/if}

    <div class="flex flex-col gap-1">
      <label for="filter-closed" class="text-sm font-semibold text-gray-700 dark:text-gray-300">
        {$LL.storyboardFilterState()}
      </label>
      <select
        id="filter-closed"
        class={selectClasses}
        value={view.filter.closed}
        onchange={e => view.setFilter({ ...view.filter, closed: e.currentTarget.value as ClosedFilter })}
      >
        <option value="all">{$LL.storyboardFilterAny()}</option>
        <option value="open">{$LL.storyboardFilterOpen()}</option>
        <option value="closed">{$LL.storyboardFilterClosed()}</option>
      </select>
    </div>

    {#if data.assignees().length > 0}
      <div class="flex flex-col gap-1">
        <label for="filter-assignee" class="text-sm font-semibold text-gray-700 dark:text-gray-300">
          {$LL.storyboardAssignee()}
        </label>
        <select
          id="filter-assignee"
          class={selectClasses}
          value={view.filter.assignee}
          onchange={e => view.setFilter({ ...view.filter, assignee: e.currentTarget.value })}
        >
          <option value="">{$LL.storyboardFilterAny()}</option>
          <option value={UNASSIGNED}>{$LL.storyboardUnassigned()}</option>
          {#each data.assignees() as person (person.id)}
            <option value={person.id}>
              {person.memberDisabled ? `${person.name} (${$LL.memberDisabled()})` : person.name}
            </option>
          {/each}
        </select>
      </div>
    {/if}

    {#if data.labels().length > 0}
      <div class="flex flex-col gap-1">
        <label for="filter-label" class="text-sm font-semibold text-gray-700 dark:text-gray-300">
          {$LL.storyboardLabels()}
        </label>
        <select
          id="filter-label"
          class={selectClasses}
          value={view.filter.label}
          onchange={e => view.setFilter({ ...view.filter, label: e.currentTarget.value })}
        >
          <option value="">{$LL.storyboardFilterAny()}</option>
          {#each data.labels() as label (label.id)}
            <option value={label.id}>{label.name}</option>
          {/each}
        </select>
      </div>
    {/if}

    {#if releases.length > 0}
      <div class="flex flex-col gap-1">
        <label for="filter-release" class="text-sm font-semibold text-gray-700 dark:text-gray-300">
          {$LL.storyboardStoryRelease()}
        </label>
        <select
          id="filter-release"
          class={selectClasses}
          value={view.filter.release}
          onchange={e => view.setFilter({ ...view.filter, release: e.currentTarget.value })}
        >
          <option value="">{$LL.storyboardFilterAny()}</option>
          <option value={UNSCHEDULED}>{$LL.storyboardReleaseUnscheduled()}</option>
          {#each releases as release (release.id)}
            <option value={release.id}>{release.name}</option>
          {/each}
        </select>
      </div>
    {/if}
  </div>
{/if}
