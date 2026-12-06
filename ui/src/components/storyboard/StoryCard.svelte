<script lang="ts">
  import { Link, MessageSquareMore, SquareCheckIcon, SquareIcon } from '@lucide/svelte';
  import { SHADOW_ITEM_MARKER_PROPERTY_NAME } from 'svelte-dnd-action';
  import LL from '../../i18n/i18n-svelte';
  import { hasStoryboardPoints } from './storyPoints';
  import StoryBadges from './StoryBadges.svelte';
  import { hasBadges, useStoryData } from './storyData';
  import SessionWorkItemBadge from '../integration/SessionWorkItemBadge.svelte';
  import { useBoardView } from './boardView.svelte';
  import { highlightParts, matchesSearch } from './filters';
  import { takeStoryFocus } from './focusStory';
  import type { StoryMove } from './focusStory';
  import { useViewOnly } from '../global/viewOnly';
  import type { StoryboardStory, StoryboardColumn, StoryboardGoal } from '../../types/storyboard';

  interface Props {
    story: StoryboardStory;
    goalColumn: StoryboardColumn;
    goal: StoryboardGoal;
    columnOrderEditMode: boolean;
    scale: number;
    toggleStoryForm: (
      story: StoryboardStory,
      options?: { showDiscussion?: boolean },
    ) => () => void;
    selectionMode?: boolean;
    selected?: boolean;
    toggleStorySelection?: (storyId: string) => void;
    toggleCommentPreview?: (story: StoryboardStory, anchor: HTMLElement) => void;
    commentPreviewOpen?: boolean;
    /** a key that moves the story, which the column carries out */
    onMoveKey?: (story: StoryboardStory, move: StoryMove) => void;
  }

  let {
    story = {
      id: '',
      name: '',
      color: '',
      points: '',
      link: '',
      comments: [],
      closed: false,
      sort_order: 'a1',
      content: '',
      status: 'todo' as const,
      notes: [],
    },
    goalColumn = { id: '', name: '', sort_order: '', stories: [], personas: [] },
    goal = { id: '', name: '', sort_order: '', columns: [], personas: [] },
    columnOrderEditMode = false,
    scale,
    toggleStoryForm = (story: StoryboardStory) => () => {},
    selectionMode = false,
    selected = false,
    toggleStorySelection = () => {},
    toggleCommentPreview = () => {},
    commentPreviewOpen = false,
    onMoveKey,
  }: Props = $props();

  const view = useBoardView();
  const viewOnly = useViewOnly();

  let card: HTMLElement | undefined = $state();

  // a selection of the whole board, or of the column that is being deleted from
  const selecting = $derived(selectionMode || view.selecting);
  const isSelected = $derived(selected || (view.selecting && view.selected.includes(story.id)));
  const select = () => (view.selecting ? view.toggleSelected(story.id) : toggleStorySelection(story.id));

  const searchHit = $derived(view.search.trim() !== '' && matchesSearch(story, view.search));
  const activeHit = $derived(view.activeHit === story.id);

  // the stories this one waits on, or that wait on it, are marked while it is hovered or focused
  const storyData = useStoryData();
  const relation = $derived(view.hovered ? storyData.relation(view.hovered, story.id) : null);
  const related = $derived(relation === 'waits-on' || relation === 'blocks');

  // Calculate content height based on scale (h-20 = 5rem for scale 1), less for compact cards
  const contentHeight = $derived(`${(view.compact ? 2.5 : 5) * scale}rem`);

  // gives the focus back to a story that was moved with the keyboard, in its new place
  $effect(() => {
    story.sort_order;
    goalColumn.id;
    if (card && takeStoryFocus(story.id)) {
      card.focus();
    }
  });

  function handleCardClick() {
    if (selecting) {
      select();
      return;
    }
    toggleStoryForm(story)();
  }

  function handleCardKeypress(e: KeyboardEvent) {
    // keys pressed on a link or button inside the card belong to that control
    if (e.target !== e.currentTarget || (e.key !== 'Enter' && e.key !== ' ')) {
      return;
    }
    if (e.key === ' ') {
      // not a scroll of the page
      e.preventDefault();
    }
    if (selecting) {
      select();
      return;
    }
    toggleStoryForm(story)();
  }

  const arrowMoves: Record<string, StoryMove> = {
    ArrowUp: 'up',
    ArrowDown: 'down',
    ArrowLeft: 'left',
    ArrowRight: 'right',
  };

  // moves without dragging: Alt and an arrow step the story, m asks where to put it
  function handleCardKeydown(e: KeyboardEvent) {
    if (e.target !== e.currentTarget || !onMoveKey || viewOnly() || selecting || columnOrderEditMode) {
      return;
    }
    if (e.altKey && !e.ctrlKey && !e.metaKey && arrowMoves[e.key]) {
      e.preventDefault();
      onMoveKey(story, arrowMoves[e.key]);
    } else if (e.key === 'm' && !e.altKey && !e.ctrlKey && !e.metaKey) {
      e.preventDefault();
      onMoveKey(story, 'dialog');
    }
  }

  // Handle click on external link to prevent triggering story form
  function handleExtLinkClick(e: Event) {
    e.stopPropagation();
  }

  // Preview the latest comment, or go straight to the discussion when there is nothing to preview
  function handleCommentsClick(e: MouseEvent) {
    e.stopPropagation();
    if (story.comments.length === 0) {
      toggleStoryForm(story, { showDiscussion: true })();
      return;
    }
    toggleCommentPreview(story, e.currentTarget as HTMLElement);
  }
</script>

<div
  class="relative shadow bg-white dark:bg-gray-700 dark:text-white border-s-4 story-{story.color} border"
  style="list-style: none;"
  class:cursor-pointer={!columnOrderEditMode}
  class:cursor-not-allowed={columnOrderEditMode}
  class:ring-2={isSelected || searchHit || activeHit || related}
  class:ring-red-500={isSelected}
  class:ring-orange-500={relation === 'waits-on' && !isSelected && !activeHit}
  class:ring-purple-500={relation === 'blocks' && !isSelected && !activeHit}
  class:ring-yellow-400={searchHit && !isSelected && !activeHit}
  class:ring-indigo-600={activeHit && !isSelected}
  class:ring-4={activeHit}
  aria-pressed={selecting ? isSelected : undefined}
  title={selecting ? story.name : undefined}
  role="button"
  tabindex="0"
  data-goalid={goal.id}
  data-columnid={goalColumn.id}
  data-storyid={story.id}
  data-testid="column-story"
  data-relation={relation ?? undefined}
  data-hit={searchHit ? 'true' : undefined}
  data-activehit={activeHit ? 'true' : undefined}
  bind:this={card}
  onclick={handleCardClick}
  onkeypress={handleCardKeypress}
  onkeydown={handleCardKeydown}
  onmouseenter={() => (view.hovered = story.id)}
  onmouseleave={() => (view.hovered = null)}
  onfocus={() => (view.hovered = story.id)}
  onblur={() => (view.hovered = null)}
>
  {#if selecting}
    <div class="absolute top-1 end-1 z-5 bg-white dark:bg-gray-700 rounded" data-testid="story-select-indicator">
      {#if isSelected}
        <SquareCheckIcon class="w-5 h-5 text-red-600 dark:text-red-400" />
      {:else}
        <SquareIcon class="w-5 h-5 text-gray-400" />
      {/if}
    </div>
  {/if}
  <!-- inert while selecting so a click on a link or button inside the card selects the story instead -->
  <div inert={selecting}>
    <div>
      <div class="flex flex-col p-2 text-sm overflow-hidden" style="height: {contentHeight}">
        <div
          class="min-h-0 flex-1 overflow-hidden {story.closed ? 'line-through' : ''}"
          title={story.name}
          data-testid="story-name"
        >
          {#each highlightParts(story.name, view.search) as part}{#if part.match}<mark class="bg-yellow-300 text-gray-900 rounded-sm">{part.text}</mark>{:else}{part.text}{/if}{/each}
        </div>
        {#if !view.compact && hasBadges(story)}
          <StoryBadges {story} />
        {/if}
      </div>
      <div class={view.compact ? 'h-8' : 'h-10'}>
        <div class="flex items-center {view.compact ? 'px-2 py-1' : 'p-2'} text-sm">
          <!-- one line, so the move button never pushes the other icons out of the card footer -->
          <div class="flex flex-1 min-w-0 items-center gap-2 flex-nowrap text-gray-600 dark:text-gray-300">
            <!-- blank cards stay uncluttered, but comments must be reachable even without a name -->
            {#if story.name.length > 0 || story.comments.length > 0}
              <button
                class="shrink-0 whitespace-nowrap hover:text-blue-600 dark:hover:text-cyan-400 transition-all duration-200"
                data-testid="story-comments"
                title={$LL.storyboardStoryCommentCount({ count: story.comments.length })}
                aria-label={$LL.storyboardStoryCommentCount({ count: story.comments.length })}
                aria-haspopup={story.comments.length > 0 ? 'dialog' : undefined}
                aria-expanded={story.comments.length > 0 ? commentPreviewOpen : undefined}
                onclick={handleCommentsClick}
              >
                {story.comments.length}
                <MessageSquareMore class="inline-block" />
              </button>
            {/if}
            <span class="shrink-0"><SessionWorkItemBadge recordId={story.id} compact /></span>
          </div>
          <div class="shrink-0 flex items-center gap-2 justify-end">
            {#if story.link !== ''}
              <a
                href={story.link}
                onclick={handleExtLinkClick}
                target="_blank"
                rel="noopener noreferrer"
                title="Story has external link"
                class="hover:text-blue-600 dark:hover:text-cyan-400 transition-all duration-200"
                ><Link class="inline-block w-4 h-4" /></a
              >
            {/if}
            {#if hasStoryboardPoints(story.points)}
              <button
                class="px-2 bg-gray-300 dark:bg-gray-500 rounded-full hover:bg-green-400 dark:hover:bg-lime-400 dark:hover:text-gray-800 transition-all duration-200"
                data-testid="story-points"
                title="Story points"
              >
                {story.points}
              </button>
            {/if}
          </div>
        </div>
      </div>
    </div>
  </div>
  {#if (story as any)[SHADOW_ITEM_MARKER_PROPERTY_NAME]}
    <div
      class="opacity-50 absolute top-0 left-0 right-0 bottom-0 visible opacity-50 max-w-xs shadow bg-white dark:bg-gray-700 dark:text-white border-s-4
                                story-{story.color} border
                                cursor-pointer"
      style="list-style: none;"
      tabindex="-1"
      data-goalid={goal.id}
      data-columnid={goalColumn.id}
      data-storyid={story.id}
      data-testid="column-story-shadowitem"
    >
      <div>
        <div>
          <div
            class="p-2 text-sm overflow-hidden {story.closed ? 'line-through' : ''}"
            style="height: {contentHeight}"
            title={story.name}
            data-testid="shadow-story-name"
          >
            {story.name}
          </div>
          <div class="h-10">
            <div class="flex content-center p-2 text-sm">
              <div class="w-1/2 text-gray-600 dark:text-gray-300">
                {#if story.comments.length > 0}
                  <span
                    class="inline-block align-middle"
                    data-testid="story-comments"
                    title={$LL.storyboardStoryCommentCount({ count: story.comments.length })}
                  >
                    {story.comments.length}
                    <MessageSquareMore class="inline-block" />
                  </span>
                {/if}
              </div>
              <div class="w-1/2 flex space-x-2 justify-end">
                {#if story.link !== ''}
                  <span title="Story has external link"><Link class="inline-block w-4 h-4" /></span>
                {/if}
                {#if hasStoryboardPoints(story.points)}
                  <span
                    class="px-2 bg-gray-300 dark:bg-gray-500 inline-block align-middle rounded-full"
                    data-testid="story-points"
                    title="Story points"
                  >
                    {story.points}
                  </span>
                {/if}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  {/if}
</div>

<style lang="postcss">
  .story-gray {
    @apply border-gray-400;
  }

  .story-gray:hover {
    @apply border-gray-800;
  }

  .story-red {
    @apply border-red-400;
  }

  .story-red:hover {
    @apply border-red-800;
  }

  .story-orange {
    @apply border-orange-400;
  }

  .story-orange:hover {
    @apply border-orange-800;
  }

  .story-yellow {
    @apply border-yellow-400;
  }

  .story-yellow:hover {
    @apply border-yellow-800;
  }

  .story-green {
    @apply border-green-400;
  }

  .story-green:hover {
    @apply border-green-800;
  }

  .story-teal {
    @apply border-teal-400;
  }

  .story-teal:hover {
    @apply border-teal-800;
  }

  .story-blue {
    @apply border-blue-400;
  }

  .story-blue:hover {
    @apply border-blue-800;
  }

  .story-indigo {
    @apply border-indigo-400;
  }

  .story-indigo:hover {
    @apply border-indigo-800;
  }

  .story-purple {
    @apply border-purple-400;
  }

  .story-purple:hover {
    @apply border-purple-800;
  }

  .story-pink {
    @apply border-pink-400;
  }

  .story-pink:hover {
    @apply border-pink-800;
  }

  .colorcard-gray {
    @apply bg-gray-400;
  }

  .colorcard-red {
    @apply bg-red-400;
  }

  .colorcard-orange {
    @apply bg-orange-400;
  }

  .colorcard-yellow {
    @apply bg-yellow-400;
  }

  .colorcard-green {
    @apply bg-green-400;
  }

  .colorcard-teal {
    @apply bg-teal-400;
  }

  .colorcard-blue {
    @apply bg-blue-400;
  }

  .colorcard-indigo {
    @apply bg-indigo-400;
  }

  .colorcard-purple {
    @apply bg-purple-400;
  }

  .colorcard-pink {
    @apply bg-pink-400;
  }
</style>
