<script lang="ts">
  import { dndzone } from 'svelte-dnd-action';
  import { ChevronsRight, Grip, SquareCheckIcon, SquareIcon, User } from '@lucide/svelte';
  import StoryColumn from './StoryColumn.svelte';
  import type { StoryboardGoal, StoryboardColumn, StoryboardJourney } from '../../types/storyboard';
  import JourneyRows from './JourneyRows.svelte';
  import ActivityHeadings from './ActivityHeadings.svelte';
  import type { NotificationService } from '../../types/notifications';
  import type { ColorLegend } from '../../types/storyboard';
  import ColumnHeader from './ColumnHeader.svelte';
  import { LL } from '../../i18n/i18n-svelte';
  import { useBoardView } from './boardView.svelte';
  import { formatReleaseDate } from './releases';

  interface Props {
    goals: StoryboardGoal[];
    goal: StoryboardGoal;
    goalIndex: number;
    columnOrderEditMode: boolean;
    scale: number;
    toggleColumnEdit: (column: StoryboardColumn) => () => void;
    addStory: (goalId: string, columnId: string, releaseId?: string) => () => void;
    sendSocketEvent: (event: string, data: string) => void;
    notifications: NotificationService;
    colorLegend: ColorLegend[];
    users: any[];
    personas: any[];
    pointValues?: string[];
    projectId?: string;
    columnSelectionMode?: boolean;
    selectedColumnIds?: string[];
    toggleColumnSelection?: (columnId: string) => void;
    /** the journey rows shown under the column headers, none when it is off */
    journey?: StoryboardJourney;
  }

  let {
    goals = $bindable([]),
    goal,
    goalIndex,
    columnOrderEditMode,
    scale,
    toggleColumnEdit,
    addStory,
    sendSocketEvent,
    notifications,
    colorLegend,
    users,
    personas,
    pointValues = [],
    projectId = '',
    columnSelectionMode = false,
    selectedColumnIds = [],
    toggleColumnSelection = () => {},
    journey = undefined,
  }: Props = $props();

  // Calculate column width based on scale (w-40 = 10rem for scale 1)
  const columnWidth = $derived(`${10 * scale}rem`);

  const view = useBoardView();
  // a collapsed column is a strip with its name
  const collapsedWidth = '3rem';
  const widthOf = (columnId: string) => (view.isColumnCollapsed(columnId) ? collapsedWidth : columnWidth);

  // the release rows, which give way to whole columns while those are reordered or selected
  const rows = $derived(columnOrderEditMode || columnSelectionMode ? [] : view.swimlaneRows);

  // bulk story delete: one column per goal can be in selection mode at a time
  let selectionColumnId: string | null = $state(null);
  let checkedStoryIds: string[] = $state([]);

  // drop ids of stories that other users have since deleted or moved away
  const selectedStoryIds = $derived(
    goal.columns
      .find(column => column.id === selectionColumnId)
      ?.stories.map(story => story.id)
      .filter(id => checkedStoryIds.includes(id)) ?? [],
  );

  function startSelection(columnId: string) {
    selectionColumnId = columnId;
    checkedStoryIds = [];
  }

  function cancelSelection() {
    selectionColumnId = null;
    checkedStoryIds = [];
  }

  function toggleStorySelection(storyId: string) {
    checkedStoryIds = checkedStoryIds.includes(storyId)
      ? checkedStoryIds.filter(id => id !== storyId)
      : [...checkedStoryIds, storyId];
  }

  $effect(() => {
    if (columnOrderEditMode || columnSelectionMode) {
      cancelSelection();
    }
  });

  function handleDndConsider(e: CustomEvent) {
    const goalIndex = Number((e.target as HTMLElement)?.dataset.goalindex);

    if (!isNaN(goalIndex)) {
      goals[goalIndex].columns = e.detail.items;
      goals = goals;
    }
  }

  function handleDndFinalize(e: CustomEvent) {
    const goalIndex = Number((e.target as HTMLElement)?.dataset.goalindex);
    const columnId = e.detail.info.id;

    if (!isNaN(goalIndex)) {
      goals[goalIndex].columns = e.detail.items;
      goals = goals;

      const matchedColumn = goals[goalIndex].columns.find(column => column.id === columnId);

      if (matchedColumn) {
        const goalId = goals[goalIndex].id;

        // determine what column to place column before in target goal
        const matchedColumnIndex = goals[goalIndex].columns.indexOf(matchedColumn);
        const sibling = goals[goalIndex].columns[matchedColumnIndex + 1];
        const placeBefore = sibling ? sibling.id : '';

        sendSocketEvent(
          'move_column',
          JSON.stringify({
            goalId,
            columnId,
            placeBefore,
          }),
        );
      }
    }
  }
</script>

<div class="flex flex-col gap-4">
  {#if goal.activities?.length}
    <ActivityHeadings {goal} {widthOf} {sendSocketEvent} />
  {/if}
  <!-- Column Associated Personas -->
  <div class="flex gap-4 items-stretch">
    {#each goal.columns as goalColumn, _columnIndex (goalColumn.id)}
      <div class="flex flex-shrink-0" style="width: {widthOf(goalColumn.id)}" data-testid="goal-personas">
        <div class="w-full flex flex-col justify-end gap-2">
          {#each goalColumn.personas as persona}
            <div class="dark:text-gray-300 text-end" data-testid="goal-persona">
              <div class="font-bold" data-testid="persona-name">
                <User class="inline-block h-4 w-4" />
                {persona.name}
              </div>
              <div class="text-sm" data-testid="persona-role">
                {persona.role}
              </div>
            </div>
          {/each}
        </div>
      </div>
    {/each}
  </div>
  <!-- Column Headers -->
  <div class="flex gap-4 items-stretch">
    {#each goal.columns as goalColumn, columnIndex (goalColumn.id)}
      <div class="flex" style="width: {widthOf(goalColumn.id)}">
        {#if view.isColumnCollapsed(goalColumn.id)}
          <button
            type="button"
            class="w-full flex flex-col items-center gap-2 py-2 rounded border border-dashed border-gray-400 dark:border-gray-500 text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700"
            onclick={() => view.toggleColumn(goalColumn.id)}
            aria-label="{$LL.storyboardExpandColumn()}: {goalColumn.name || `Column ${columnIndex + 1}`}"
            title={$LL.storyboardExpandColumn()}
            data-testid="column-expand"
          >
            <ChevronsRight class="w-4 h-4" />
            <span class="font-bold text-sm [writing-mode:vertical-rl]" data-testid="column-name">
              {goalColumn.name || `Column ${columnIndex + 1}`}
            </span>
            <span class="text-xs">{goalColumn.stories.length}</span>
          </button>
        {:else}
        <ColumnHeader
          {goal}
          {goalColumn}
          {columnIndex}
          {columnOrderEditMode}
          {columnSelectionMode}
          {toggleColumnEdit}
          {addStory}
          {columnWidth}
          {sendSocketEvent}
          {personas}
          selectionMode={selectionColumnId === goalColumn.id}
          {selectedStoryIds}
          startSelection={() => startSelection(goalColumn.id)}
          selectAllStories={() => (checkedStoryIds = goalColumn.stories.map(story => story.id))}
          {cancelSelection}
        />
        {/if}
      </div>
    {/each}
  </div>
  {#if journey?.enabled}
    <JourneyRows
      {goal}
      {journey}
      {personas}
      {widthOf}
      collapsed={columnId => view.isColumnCollapsed(columnId)}
      {sendSocketEvent}
    />
  {/if}
  {#if rows.length > 0}
    <!-- as wide as the columns, so the row headings stay with them when the goal scrolls sideways -->
    <div class="flex w-max min-w-full flex-col gap-4">
      {#each rows as row (row.key)}
        {@const name = row.release?.name ?? $LL.storyboardReleaseUnscheduled()}
        <div role="group" aria-label={name} data-testid="swimlane" data-releaseid={row.release?.id ?? ''}>
          <div class="mb-2 border-t-2 border-indigo-200 dark:border-gray-600 pt-1">
            <div class="sticky start-0 flex w-max items-baseline gap-2">
              <h3 class="font-bold text-gray-900 dark:text-gray-100" data-testid="swimlane-name">{name}</h3>
              {#if row.release?.targetDate}
                <span class="text-xs text-gray-600 dark:text-gray-400">
                  <span class="sr-only">{$LL.releaseTargetDate()}:</span>
                  {formatReleaseDate(row.release.targetDate)}
                </span>
              {/if}
            </div>
          </div>
          <div class="flex gap-4 items-stretch">
            {#each goal.columns as goalColumn, columnIndex (goalColumn.id)}
              <div style="width: {widthOf(goalColumn.id)}" data-testid="swimlane-cell">
                {#if !view.isColumnCollapsed(goalColumn.id)}
                  <StoryColumn
                    bind:goals
                    {goal}
                    {goalIndex}
                    {columnOrderEditMode}
                    {sendSocketEvent}
                    {goalColumn}
                    {columnIndex}
                    {scale}
                    {columnWidth}
                    {notifications}
                    {colorLegend}
                    {users}
                    {pointValues}
                    {projectId}
                    selectionMode={selectionColumnId === goalColumn.id}
                    {selectedStoryIds}
                    {toggleStorySelection}
                    {row}
                    {addStory}
                  />
                {/if}
              </div>
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {:else}
    <div class="relative">
      <!-- a sibling of the drop zone, as every child of the zone is treated as a draggable item -->
      {#if columnOrderEditMode && goal.columns.length === 0}
        <div
          class="absolute inset-0 flex items-center justify-center rounded-lg border-2 border-dashed border-gray-300 dark:border-gray-600 text-gray-500 dark:text-gray-400 pointer-events-none"
          data-testid="column-drop-hint"
        >
          {$LL.storyboardDropColumnHere()}
        </div>
      {/if}
      <div
        class="flex gap-4 items-stretch {columnOrderEditMode ? 'min-h-40' : ''}"
        data-goalid={goal.id}
        data-goalindex={goalIndex}
        data-testid="goal-columns-dropzone"
        aria-label={goal.name}
        use:dndzone={{
          items: goal.columns,
          type: 'column' as const,
          dropTargetStyle: {},
          dropTargetClasses: ['outline', 'outline-2', 'outline-indigo-500', 'dark:outline-yellow-400'],
          dragDisabled: !columnOrderEditMode,
        }}
        onconsider={handleDndConsider}
        onfinalize={handleDndFinalize}
      >
        {#each goal.columns as goalColumn, columnIndex (goalColumn.id)}
          <div
            class="self-stretch"
            role="group"
            aria-label={goalColumn.name}
            class:relative={columnOrderEditMode || columnSelectionMode}
            class:cursor-move={columnOrderEditMode}
          >
            {#if view.isColumnCollapsed(goalColumn.id)}
              <div class="h-full min-h-40" style="width: {collapsedWidth}" data-testid="column-collapsed"></div>
            {:else}
            <!-- inert while selecting columns so the stories underneath can't be focused or opened -->
            <div class="h-full" inert={columnSelectionMode}>
              <StoryColumn
                bind:goals
                {goal}
                {goalIndex}
                {columnOrderEditMode}
                {sendSocketEvent}
                {goalColumn}
                {columnIndex}
                {scale}
                {columnWidth}
                {notifications}
                {colorLegend}
                {users}
                {pointValues}
                {projectId}
                selectionMode={selectionColumnId === goalColumn.id}
                {selectedStoryIds}
                {toggleStorySelection}
              />
            </div>
            {/if}

            {#if columnSelectionMode}
              {@const selected = selectedColumnIds.includes(goalColumn.id)}
              <button
                type="button"
                class="absolute inset-0 z-10 flex items-start justify-end p-1 rounded border-2 {selected
                  ? 'border-red-500 bg-red-500/20'
                  : 'border-dashed border-gray-400 dark:border-gray-500'}"
                onclick={() => toggleColumnSelection(goalColumn.id)}
                aria-pressed={selected}
                aria-label={goalColumn.name || `Column ${columnIndex + 1}`}
                data-testid="column-select"
              >
                <span class="bg-white dark:bg-gray-700 rounded">
                  {#if selected}
                    <SquareCheckIcon class="w-6 h-6 text-red-600 dark:text-red-400" />
                  {:else}
                    <SquareIcon class="w-6 h-6 text-gray-400" />
                  {/if}
                </span>
              </button>
            {/if}

            {#if columnOrderEditMode}
              <div class="absolute inset-0 z-5 bg-gray-900 opacity-50" aria-hidden="true"></div>
              <div class="absolute inset-0 z-10 flex flex-col items-center justify-center">
                <Grip class="h-8 w-8 text-white mb-2" />
                <div class="text-white font-bold">{$LL.storyboardDragToReorder()}</div>
              </div>
            {/if}
          </div>
        {/each}
      </div>
    </div>
  {/if}
</div>
