<script lang="ts">
  import { dndzone, SOURCES, TRIGGERS } from 'svelte-dnd-action';
  import StoryCard from './StoryCard.svelte';
  import { useWorkshop } from './workshop.svelte';
  import StoryCommentPreview from './StoryCommentPreview.svelte';
  import StoryForm from './StoryForm.svelte';
  import SharedStoryDetails from './SharedStoryDetails.svelte';
  import { useSharedBoard } from './sharedBoard';
  import MoveStoryModal from './MoveStoryModal.svelte';
  import { useBoardView } from './boardView.svelte';
  import { releaseLaneOf, UNSCHEDULED } from './releases';
  import type { ReleaseRow } from './releases';
  import { requestStoryFocus } from './focusStory';
  import { announceStoryMove } from './dndAria';
  import LL from '../../i18n/i18n-svelte';
  import { Plus } from '@lucide/svelte';
  import type { StoryMove } from './focusStory';
  import { useViewOnly } from '../global/viewOnly';
  import type { StoryboardGoal, StoryboardColumn, StoryboardStory } from '../../types/storyboard';
  import type { ColorLegend } from '../../types/storyboard';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    goals: StoryboardGoal[];
    goal: StoryboardGoal;
    goalIndex: number;
    goalColumn: StoryboardColumn;
    columnIndex: number;
    columnOrderEditMode: boolean;
    columnWidth: string;
    scale: number;
    sendSocketEvent: (event: string, data: string) => void;
    notifications: NotificationService;
    colorLegend: ColorLegend[];
    users: any[];
    pointValues?: string[];
    projectId?: string;
    selectionMode?: boolean;
    selectedStoryIds?: string[];
    toggleStorySelection?: (storyId: string) => void;
    /** the release row this shows the cell of, the whole column when none */
    row?: ReleaseRow;
    addStory?: (goalId: string, columnId: string, releaseId?: string) => () => void;
  }

  let {
    goals = $bindable([]),
    goal,
    goalIndex,
    columnOrderEditMode,
    goalColumn,
    columnIndex,
    columnWidth = '10rem',
    scale,
    sendSocketEvent,
    notifications,
    colorLegend,
    users,
    pointValues = [],
    projectId = '',
    selectionMode = false,
    selectedStoryIds = [],
    toggleStorySelection = () => {},
    row = undefined,
    addStory = () => () => {},
  }: Props = $props();

  const viewOnly = useViewOnly();
  // a shared storyboard opens its stories to be read
  const shared = useSharedBoard();
  const view = useBoardView();

  const inRow = (story: StoryboardStory) => !row || releaseLaneOf(story, view.releases()) === row.key;
  // the release a story is given by being in this cell, empty for the unscheduled row
  const releaseId = $derived(row ? (row.release?.id ?? '') : undefined);
  const rowName = $derived(row ? (row.release?.name ?? $LL.storyboardReleaseUnscheduled()) : '');
  const zoneLabel = $derived(row ? `${goalColumn.name}, ${rowName}` : goalColumn.name);
  const columnStories = $derived(goalColumn.stories.filter(inRow));
  // the stories the filter lets through, which can not be dragged as they are only some of the column.
  // A cell holds its own list while a story is dragged, as the column's list is every row's
  let stories = $derived(view.visibleStories(goal, goalColumn).filter(inRow));
  let moveDialogStory: StoryboardStory | null = $state(null);

  let activeStoryId: string | null = $state(null);
  let showStoryDiscussion = $state(false);

  const toggleStoryForm =
    (story: StoryboardStory | null = null, options?: { showDiscussion?: boolean }) =>
    () => {
      if (columnOrderEditMode) {
        return;
      }
      activeStoryId = activeStoryId != null ? null : story?.id || null;
      showStoryDiscussion = options?.showDiscussion ?? false;
    };

  let activeStory = $derived(
    activeStoryId ? goalColumn.stories.find(story => story?.id === activeStoryId) || null : null,
  );

  // opens the story a link named, if it is in this column
  $effect(() => {
    const id = view.openStoryId;
    if (id && !columnOrderEditMode && columnStories.some(story => story.id === id)) {
      activeStoryId = id;
      showStoryDiscussion = false;
      view.openStoryId = null;
    }
  });

  let commentPreview: { storyId: string; anchor: HTMLElement } | null = $state(null);

  let previewStory = $derived(
    columnStories.find(story => story.id === commentPreview?.storyId && story.comments.length > 0),
  );

  // forget the preview once its story is moved, deleted or left without comments
  $effect(() => {
    if (commentPreview && !previewStory) {
      commentPreview = null;
    }
  });

  function toggleCommentPreview(story: StoryboardStory, anchor: HTMLElement) {
    if (columnOrderEditMode) {
      return;
    }
    commentPreview = commentPreview?.storyId === story.id ? null : { storyId: story.id, anchor };
  }

  function closeCommentPreview() {
    commentPreview = null;
  }

  function openPreviewDiscussion() {
    const story = previewStory;
    closeCommentPreview();
    if (story) {
      toggleStoryForm(story, { showDiscussion: true })();
    }
  }

  // moves a story a step, or opens the choice of a place, as the alternative to dragging
  function moveStory(story: StoryboardStory, move: StoryMove) {
    if (move === 'dialog') {
      moveDialogStory = story;
      return;
    }

    let targetColumnId = goalColumn.id;
    let placeBefore = '';
    if (move === 'up' || move === 'down') {
      // among the stories that are shown, in the order of the column
      const at = stories.findIndex(other => other.id === story.id);
      const neighbour = stories[move === 'up' ? at - 1 : at + 1];
      if (!neighbour) {
        return;
      }
      const full = goalColumn.stories;
      placeBefore = move === 'up' ? neighbour.id : (full[full.findIndex(other => other.id === neighbour.id) + 1]?.id ?? '');
      announceStoryMove(
        $LL.storyboardMovedToPosition({
          story: story.name,
          position: move === 'up' ? at : at + 2,
          column: goalColumn.name,
        }),
      );
    } else {
      const target = goal.columns[columnIndex + (move === 'left' ? -1 : 1)];
      if (!target) {
        return;
      }
      targetColumnId = target.id;
      announceStoryMove($LL.storyboardMovedToColumn({ story: story.name, column: target.name }));
    }

    requestStoryFocus(story.id);
    sendSocketEvent(
      'move_story',
      JSON.stringify({ storyId: story.id, goalId: goal.id, columnId: targetColumnId, placeBefore }),
    );
  }

  const workshop = useWorkshop();

  function handleDndConsider(e: CustomEvent) {
    const goalIndex = Number((e.target as HTMLElement)?.dataset.goalindex);
    const columnIndex = Number((e.target as HTMLElement)?.dataset.columnindex);

    // keyboard drags end with a consider event rather than a finalize
    if (e.detail.info.trigger === TRIGGERS.DRAG_STOPPED) {
      workshop.endDrag();
    } else {
      workshop.startDrag(e.detail.info.id);
    }

    if (row) {
      stories = e.detail.items;
      return;
    }

    if (!isNaN(goalIndex) && !isNaN(columnIndex)) {
      goals[goalIndex].columns[columnIndex].stories = e.detail.items;
      goals = goals;
    }
  }

  // drops into a cell: the release is that of its row, and the place is found among the stories of the whole column
  function finalizeCell(e: CustomEvent) {
    stories = e.detail.items;
    const storyId = e.detail.info.id;
    const at = stories.findIndex(story => story.id === storyId);
    // the cell a story left has nothing to say
    if (at === -1 || e.detail.info.trigger === TRIGGERS.DROPPED_OUTSIDE_OF_ANY) {
      return;
    }

    const full = goalColumn.stories.filter(story => story.id !== storyId);
    const indexOf = (story: StoryboardStory) => full.findIndex(other => other.id === story.id);
    const after = stories[at - 1] ? indexOf(stories[at - 1]) : -1;
    const before = stories[at + 1] ? indexOf(stories[at + 1]) : full.length;
    // where it is in the column now, -1 when it comes from another one
    const from = goalColumn.stories.findIndex(story => story.id === storyId);
    // the order of the column is shared by its rows, so a story keeps its place wherever its row allows
    let to: number;
    if (from !== -1) {
      to = from <= after ? after + 1 : Math.min(from, before);
    } else if (stories[at + 1]) {
      to = before;
    } else {
      to = stories[at - 1] ? after + 1 : full.length;
    }
    const movedRow = releaseLaneOf(stories[at], view.releases()) !== (row?.key ?? UNSCHEDULED);
    if (to === from && !movedRow) {
      return;
    }
    const placeBefore = full[to]?.id ?? '';

    sendSocketEvent(
      'move_story',
      JSON.stringify({
        storyId,
        goalId: goal.id,
        columnId: goalColumn.id,
        placeBefore,
        ...(movedRow && { releaseId }),
      }),
    );
  }

  function handleDndFinalize(e: CustomEvent) {
    const goalIndex = Number((e.target as HTMLElement)?.dataset.goalindex);
    const columnIndex = Number((e.target as HTMLElement)?.dataset.columnindex);
    const storyId = e.detail.info.id;

    // keyboard drags finalize on every move and carry on afterwards
    if (e.detail.info.source !== SOURCES.KEYBOARD) {
      workshop.endDrag();
    }

    if (row) {
      finalizeCell(e);
      return;
    }

    if (!isNaN(goalIndex) && !isNaN(columnIndex)) {
      goals[goalIndex].columns[columnIndex].stories = e.detail.items;
      goals = goals;

      const matchedStory = goals[goalIndex].columns[columnIndex].stories.find((i: StoryboardStory) => i.id === storyId);

      if (matchedStory) {
        const goalId = goals[goalIndex].id;
        const columnId = goals[goalIndex].columns[columnIndex].id;

        // determine what story to place story before in target column
        const matchedStoryIndex = goals[goalIndex].columns[columnIndex].stories.indexOf(matchedStory);
        const sibling = goals[goalIndex].columns[columnIndex].stories[matchedStoryIndex + 1];
        const placeBefore = sibling ? sibling.id : '';

        sendSocketEvent(
          'move_story',
          JSON.stringify({
            storyId,
            goalId,
            columnId,
            placeBefore,
          }),
        );
      }
    }
  }
</script>

<div class="group/cell w-full h-full flex flex-col" style="width: {columnWidth}" data-testid="goal-column">
  <div
    class="flex-1 relative flex flex-col gap-4"
    data-testid="column-dropzone"
    aria-label={zoneLabel}
    style="min-height: {row ? '4rem' : '160px'};"
    data-goalid={goal.id}
    data-columnid={goalColumn.id}
    data-releaseid={releaseId}
    data-goalIndex={goalIndex}
    data-columnindex={columnIndex}
    use:dndzone={{
      items: stories,
      type: 'story' as const,
      dropTargetStyle: {},
      dropTargetClasses: ['outline', 'outline-2', 'outline-indigo-500', 'dark:outline-yellow-400'],
      dragDisabled:
        viewOnly() || columnOrderEditMode || selectionMode || view.filtering || view.selecting || view.sortVotes !== null,
    }}
    onconsider={handleDndConsider}
    onfinalize={handleDndFinalize}
  >
    {#each stories as story (story.id)}
      <StoryCard
        {story}
        {goalColumn}
        {goal}
        {columnOrderEditMode}
        {toggleStoryForm}
        {scale}
        {selectionMode}
        selected={selectedStoryIds.includes(story.id)}
        {toggleStorySelection}
        {toggleCommentPreview}
        commentPreviewOpen={commentPreview?.storyId === story.id}
        onMoveKey={moveStory}
      />
    {/each}
  </div>
  <!-- outside the drop zone, as every child of the zone is treated as a draggable item -->
  {#if row && !viewOnly() && !selectionMode}
    <button
      type="button"
      class="mt-2 flex w-full items-center justify-center rounded border border-dashed border-gray-300 dark:border-gray-600 py-1 text-gray-500 dark:text-gray-400 hover:border-gray-500 hover:text-gray-800 dark:hover:border-gray-400 dark:hover:text-gray-200 opacity-0 focus-visible:opacity-100 group-hover/cell:opacity-100 [@media(hover:none)]:opacity-100 print:hidden"
      onclick={addStory(goal.id, goalColumn.id, releaseId)}
      aria-label={$LL.storyboardSwimlaneAddStory({ column: goalColumn.name, release: rowName })}
      title={$LL.storyboardSwimlaneAddStory({ column: goalColumn.name, release: rowName })}
      data-testid="swimlane-story-add"
    >
      <Plus class="h-4 w-4" aria-hidden="true" />
    </button>
  {/if}
</div>

<!-- outside the drop zone so clicks in the preview don't reach the card or start a drag -->
{#if commentPreview && previewStory}
  {#key commentPreview.anchor}
    <StoryCommentPreview
      story={previewStory}
      {users}
      anchor={commentPreview.anchor}
      onClose={closeCommentPreview}
      onOpenDiscussion={openPreviewDiscussion}
    />
  {/key}
{/if}

{#if moveDialogStory}
  <MoveStoryModal
    {goals}
    story={moveDialogStory}
    goalId={goal.id}
    columnId={goalColumn.id}
    {sendSocketEvent}
    closeModal={() => (moveDialogStory = null)}
  />
{/if}

{#if activeStory && shared}
  <SharedStoryDetails story={activeStory} closeModal={toggleStoryForm(null)} />
{:else if activeStory}
  <StoryForm
    toggleStoryForm={toggleStoryForm(null)}
    story={activeStory}
    {sendSocketEvent}
    {notifications}
    {colorLegend}
    {users}
    {pointValues}
    {projectId}
    showDiscussion={showStoryDiscussion}
  />
{/if}
