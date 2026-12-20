<script lang="ts">
  import {
    ArrowUpDown,
    ChevronDown,
    ChevronUp,
    GoalIcon,
    ListChecks,
    Pencil,
    Plus,
    SendToBack,
    Settings,
    Trash,
    Vote,
  } from '@lucide/svelte';
  import GoalEstimate from '../../components/storyboard/GoalEstimate.svelte';
  import StoryRollup from './StoryRollup.svelte';
  import StoryProgress from './StoryProgress.svelte';
  import { useSendToPoker } from './sendToPoker';
  import { goalStories } from './releases';
  import { useBoardView } from './boardView.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import SubMenu from '../../components/global/SubMenu.svelte';
  import SubMenuItem from '../../components/global/SubMenuItem.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { ColumnSelection, StoryboardColumn } from '../../types/storyboard';

  interface Props {
    children?: import('svelte').Snippet<[ColumnSelection]>;
    sendSocketEvent: (event: string, data: string) => void;
    goal: any;
    goalIndex: number;
    isFacilitator: boolean;
    handleDelete: any;
    addColumn: any;
    toggleEdit: any;
    columnOrderEditMode: any;
    toggleColumnOrderEdit: any;
    toggleGoalOrderEdit: () => void;
  }

  let {
    children,
    toggleEdit = (goalId: String) => () => {},
    handleDelete = (goalId: String) => {},
    addColumn = (goalId: String) => {},
    goal = { id: '', columns: [] },
    goalIndex = 0,
    isFacilitator = false,
    columnOrderEditMode = false,
    toggleColumnOrderEdit = () => {},
    toggleGoalOrderEdit = () => {},
    sendSocketEvent,
  }: Props = $props();

  const view = useBoardView();
  const sendToPoker = useSendToPoker();
  // stories a brainstorm still hides from some can't be sent
  const sendableIds = $derived(goalStories(goal).filter(story => !story.hidden).map(story => story.id));
  const sendGoalToPoker = (toggleSubmenu?: () => void) => () => {
    sendToPoker()?.(goal.name, sendableIds);
    toggleSubmenu?.();
  };
  // kept for the person on this device, so that a goal stays as it was left
  const collapsed = $derived(view.isGoalCollapsed(goal.id));
  let showDeleteConfirmation = $state(false);

  // bulk column delete
  let selectingColumns = $state(false);
  let checkedColumnIds: string[] = $state([]);
  let showColumnsDeleteConfirmation = $state(false);

  const columnSelectionMode = $derived(
    selectingColumns && isFacilitator && !columnOrderEditMode && !collapsed && goal.columns.length > 0,
  );

  // drop ids of columns that other users have since deleted or moved away
  const selectedColumnIds: string[] = $derived(
    goal.columns.map((column: StoryboardColumn) => column.id).filter((id: string) => checkedColumnIds.includes(id)),
  );

  const startColumnSelection = (toggleSubmenu?: () => void) => () => {
    if (collapsed) {
      view.toggleGoal(goal.id);
    }
    checkedColumnIds = [];
    selectingColumns = true;
    toggleSubmenu?.();
  };

  const cancelColumnSelection = () => {
    selectingColumns = false;
    checkedColumnIds = [];
    showColumnsDeleteConfirmation = false;
  };

  const toggleColumnSelection = (columnId: string) => {
    checkedColumnIds = checkedColumnIds.includes(columnId)
      ? checkedColumnIds.filter(id => id !== columnId)
      : [...checkedColumnIds, columnId];
  };

  const selectAllColumns = () => {
    checkedColumnIds = goal.columns.map((column: StoryboardColumn) => column.id);
  };

  const toggleColumnsDeleteConfirmation = () => {
    showColumnsDeleteConfirmation = !showColumnsDeleteConfirmation;
  };

  const handleDeleteColumns = () => {
    sendSocketEvent('delete_columns', JSON.stringify({ columnIds: selectedColumnIds }));
    cancelColumnSelection();
  };

  const handleKeydown = (e: KeyboardEvent) => {
    // while the confirmation is open, Escape belongs to the modal
    if (e.key === 'Escape' && columnSelectionMode && !showColumnsDeleteConfirmation) {
      cancelColumnSelection();
    }
  };

  // don't resume a selection that was interrupted, such as by losing the facilitator role
  $effect(() => {
    if (selectingColumns && !columnSelectionMode) {
      cancelColumnSelection();
    }
  });

  const toggleCollapse = () => {
    view.toggleGoal(goal.id);
  };

  const toggleDeleteConfirmation = (toggleSubmenu?: () => void) => () => {
    showDeleteConfirmation = !showDeleteConfirmation;
    toggleSubmenu?.();
  };

  const handleDeletion = () => {
    handleDelete(goal.id);
  };

  const handleToggleEdit = (toggleSubmenu?: () => void) => () => {
    toggleEdit(goal.id)();
    toggleSubmenu?.();
  };

  const handleColAdd = () => {
    addColumn(goal.id);
  };

  const handleToggleColumnOrderEdit = (toggleSubmenu?: () => void) => () => {
    toggleColumnOrderEdit();
    toggleSubmenu?.();
  };

  const handleToggleGoalOrderEdit = (toggleSubmenu?: () => void) => () => {
    toggleGoalOrderEdit();
    toggleSubmenu?.();
  };
</script>

<svelte:window onkeydown={handleKeydown} />

<div data-goalid={goal.id} data-testid="storyboard-goal">
  <div
    class="flex flex-wrap gap-y-2 px-6 py-2 bg-gradient-to-r from-red-50 to-orange-50 dark:from-gray-800 dark:to-gray-900 border-b-2 border-red-200 dark:border-gray-700 shadow-sm {goalIndex >
    0
      ? 'border-t-2'
      : ''}"
  >
    <div class="grow flex items-center gap-2.5">
      <button
        onclick={toggleCollapse}
        data-testid="goal-expand"
        data-collapsed={collapsed}
        aria-expanded={!collapsed}
        aria-label="{collapsed ? $LL.storyboardExpandGoal() : $LL.storyboardCollapseGoal()}: {goal.name}"
        class="group text-gray-700 dark:text-gray-300"
      >
        {#if collapsed}
          <ChevronUp class="w-6 h-6 transition-transform duration-200 group-hover:rotate-180" />
        {:else}
          <ChevronDown class="w-6 h-6 transition-transform duration-200 group-hover:rotate-180" />
        {/if}
      </button>
      <div
        class="flex items-center justify-center w-9 h-9 bg-red-600 dark:bg-red-500 rounded-full shadow-md"
        title={$LL.storyboardGoalTitle()}
      >
        <GoalIcon class="w-6 h-6 text-white" />
      </div>
      <h2 class="inline-block font-bold text-2xl leading-tight text-gray-900 dark:text-gray-100">
        <button onclick={toggleCollapse} aria-expanded={!collapsed} class="inline-flex items-center gap-3 group">
          <span>{goal.name}</span>
          <GoalEstimate columns={goal.columns} />
          <span class="inline-flex flex-wrap items-center gap-x-3 text-base font-normal">
            <StoryRollup stories={goalStories(goal)} showPoints={false} />
            <StoryProgress stories={goalStories(goal)} />
          </span>
        </button>
      </h2>
    </div>
    <div class="flex flex-wrap justify-end gap-2">
      {#if isFacilitator}
        {#if columnSelectionMode}
          <SolidButton
            color="red"
            onClick={toggleColumnsDeleteConfirmation}
            disabled={selectedColumnIds.length === 0}
            testid="column-selection-delete"
          >
            <Trash class="inline-block w-4 h-4 me-1" />{$LL.storyboardDeleteSelected({
              count: selectedColumnIds.length,
            })}
          </SolidButton>
          <SolidButton color="blue" onClick={selectAllColumns} testid="column-selection-all">
            {$LL.storyboardSelectAll()}
          </SolidButton>
          <SolidButton color="gray" onClick={cancelColumnSelection} testid="column-selection-cancel">
            {$LL.cancel()}
          </SolidButton>
        {:else if columnOrderEditMode}
          <SolidButton color="yellow" onClick={toggleColumnOrderEdit} testid="column-order-done">
            <SendToBack class="inline-block w-4 h-4 me-1" />End Column Order Edit Mode
          </SolidButton>
        {:else}
          <SolidButton color="green" onClick={handleColAdd} testid="column-add">
            <Plus class="inline-block w-4 h-4" />&nbsp;{$LL.storyboardAddColumn()}
          </SolidButton>

          <SubMenu label={$LL.storyboardGoalSettings()} icon={Settings} testId="goal-settings">
            {#snippet children({ toggleSubmenu })}
              <SubMenuItem
                onClickHandler={handleToggleEdit(toggleSubmenu)}
                testId="goal-edit"
                icon={Pencil}
                label={$LL.edit()}
              />
              <SubMenuItem
                onClickHandler={handleToggleColumnOrderEdit(toggleSubmenu)}
                testId="toggle-edit-goal-column-order"
                icon={SendToBack}
                label={`Edit Columns Order`}
              />
              <SubMenuItem
                onClickHandler={handleToggleGoalOrderEdit(toggleSubmenu)}
                testId="toggle-edit-goal-order"
                icon={ArrowUpDown}
                label={$LL.storyboardEditGoalsOrder()}
              />
              {#if sendToPoker() && sendableIds.length > 0}
                <SubMenuItem
                  onClickHandler={sendGoalToPoker(toggleSubmenu)}
                  testId="goal-send-to-poker"
                  icon={Vote}
                  label={$LL.storyboardSendToPoker()}
                />
              {/if}
              {#if goal.columns.length > 0}
                <SubMenuItem
                  onClickHandler={startColumnSelection(toggleSubmenu)}
                  testId="goal-delete-columns"
                  icon={ListChecks}
                  label={$LL.storyboardDeleteColumns()}
                />
              {/if}
              <SubMenuItem
                onClickHandler={toggleDeleteConfirmation(toggleSubmenu)}
                testId="goal-delete"
                icon={Trash}
                label={$LL.delete()}
              />
            {/snippet}
          </SubMenu>
        {/if}
      {/if}
    </div>
    {#if goal.description}
      <p
        class="basis-full ps-11 text-base text-gray-600 dark:text-gray-300 whitespace-pre-line break-words"
        data-testid="goal-description"
      >
        {goal.description}
      </p>
    {/if}
  </div>
  {#if !collapsed}
    <section class="p-4 print:!overflow-visible" style="overflow-x: scroll" data-goal-scroller>
      {@render children?.({ columnSelectionMode, selectedColumnIds, toggleColumnSelection })}
    </section>
  {/if}

  {#if showDeleteConfirmation}
    <DeleteConfirmation
      toggleDelete={toggleDeleteConfirmation()}
      handleDelete={handleDeletion}
      confirmText={'Are you sure you want to delete this goal?'}
      confirmBtnText={'Delete Goal'}
    />
  {/if}

  {#if showColumnsDeleteConfirmation && selectedColumnIds.length > 0}
    <DeleteConfirmation
      toggleDelete={toggleColumnsDeleteConfirmation}
      handleDelete={handleDeleteColumns}
      confirmText={$LL.storyboardDeleteColumnsConfirm({ count: selectedColumnIds.length })}
      confirmBtnText={$LL.storyboardDeleteColumns()}
    />
  {/if}
</div>
