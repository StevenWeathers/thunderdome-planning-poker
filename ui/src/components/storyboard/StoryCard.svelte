<script lang="ts">
  import {
    BookOpen,
    EyeOff,
    Link,
    Minus,
    MessageSquareMore,
    Pencil,
    Plus,
    SquareCheckIcon,
    SquareIcon,
    Vote,
  } from '@lucide/svelte';
  import { SHADOW_ITEM_MARKER_PROPERTY_NAME } from 'svelte-dnd-action';
  import LL from '../../i18n/i18n-svelte';
  import { hasStoryboardPoints } from './storyPoints';
  import StoryBadges from './StoryBadges.svelte';
  import { hasBadges, useStoryData } from './storyData';
  import SessionWorkItemBadge from '../integration/SessionWorkItemBadge.svelte';
  import { useBoardView } from './boardView.svelte';
  import { highlightParts, matchesSearch } from './filters';
  import { takeStoryFocus } from './focusStory';
  import { useSharedBoard } from './sharedBoard';
  import type { StoryMove } from './focusStory';
  import { useViewOnly } from '../global/viewOnly';
  import { user } from '../../stores';
  import { claimColor } from '../../claims.svelte';
  import { appRoutes } from '../../config';
  import { useWorkshop } from './workshop.svelte';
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
  // a shared storyboard has no comments to count
  const shared = useSharedBoard();
  const workshop = useWorkshop();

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

  // the story is a card that someone else has hidden, which is not theirs to open
  const masked = $derived(story.masked === true);
  const links = $derived(storyData.linkCount?.(story.id) ?? 0);
  const myDots = $derived(workshop.myDots[story.id] ?? 0);
  const votes = $derived(workshop.votesFor(story.id));
  const editors = $derived(workshop.editorsOf(story.id, $user.id));
  const editorNames = $derived(
    editors.map(id => storyData.assignees().find(person => person.id === id)?.name ?? $LL.storyboardAssigneeUnknown()),
  );
  // someone else is moving the story, which stays here until they drop it
  const draggers = $derived(workshop.draggersOf(story.id, $user.id));
  const draggerNames = $derived(
    draggers.map(id => storyData.assignees().find(person => person.id === id)?.name ?? $LL.storyboardAssigneeUnknown()),
  );
  const castDot = (event: Event, add: boolean) => {
    event.stopPropagation();
    workshop.send(add ? 'add_dot' : 'remove_dot', story.id);
  };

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
    if (masked) {
      return;
    }
    if (selecting) {
      select();
      return;
    }
    toggleStoryForm(story)();
  }

  function handleCardKeypress(e: KeyboardEvent) {
    if (masked) {
      return;
    }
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

  // left and right step to the previous and next column, which are on the other sides when the page reads right to left
  const arrowMoves = (): Record<string, StoryMove> => {
    const rtl = document.dir === 'rtl';

    return {
      ArrowUp: 'up',
      ArrowDown: 'down',
      ArrowLeft: rtl ? 'right' : 'left',
      ArrowRight: rtl ? 'left' : 'right',
    };
  };

  // moves without dragging: Alt and an arrow step the story, m asks where to put it
  function handleCardKeydown(e: KeyboardEvent) {
    if (e.target !== e.currentTarget || !onMoveKey || viewOnly() || selecting || columnOrderEditMode) {
      return;
    }
    if (e.altKey && !e.ctrlKey && !e.metaKey && arrowMoves()[e.key]) {
      e.preventDefault();
      onMoveKey(story, arrowMoves()[e.key]);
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
  class="relative shadow bg-white dark:bg-gray-700 dark:text-white border-s-4 story-{story.color} border focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600 dark:focus-visible:outline-yellow-400"
  style="list-style: none;"
  class:cursor-pointer={!columnOrderEditMode}
  class:cursor-not-allowed={columnOrderEditMode}
  class:opacity-60={draggers.length > 0}
  style:outline={draggers.length > 0 ? `2px solid ${claimColor(draggers[0])}` : undefined}
  style:outline-offset={draggers.length > 0 ? '2px' : undefined}
  data-dragged-by={draggers.length > 0 ? draggers.join(' ') : undefined}
  inert={draggers.length > 0 ? true : undefined}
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
  aria-label={masked ? $LL.storyboardStoryHidden() : story.name}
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
  {#if draggers.length > 0}
    <span
      class="absolute -top-2.5 start-2 z-10 max-w-[90%] truncate px-2 py-0.5 rounded text-xs font-semibold text-white shadow"
      style:background-color={claimColor(draggers[0])}
      role="status"
      data-testid="story-dragging"
    >
      {$LL.storyboardDraggingBy({ names: draggerNames.join(', ') })}
    </span>
  {/if}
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
        {#if masked}
          <div class="flex min-h-0 flex-1 items-center gap-1.5 italic text-gray-500 dark:text-gray-300" data-testid="story-masked">
            <EyeOff class="h-4 w-4 shrink-0" aria-hidden="true" />
            {$LL.storyboardStoryHidden()}
          </div>
        {:else}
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
        {/if}
      </div>
      <div class={view.compact ? 'h-8' : 'h-10'}>
        <div class="flex items-center {view.compact ? 'px-2 py-1' : 'p-2'} text-sm">
          <!-- one line, so the move button never pushes the other icons out of the card footer -->
          <div class="flex flex-1 min-w-0 items-center gap-2 flex-nowrap text-gray-600 dark:text-gray-300">
            <!-- blank cards stay uncluttered, but comments must be reachable even without a name -->
            {#if !shared && (story.name.length > 0 || story.comments.length > 0)}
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
            {#if story.poker_game_id && !masked}
              <!-- a new tab, so that the storyboard stays where it is -->
              <a
                class="shrink-0 inline-flex items-center hover:text-blue-600 dark:hover:text-cyan-400"
                href="{appRoutes.game}/{story.poker_game_id}"
                target="_blank"
                rel="noopener"
                title={$LL.storyboardSentToPoker()}
                aria-label={$LL.storyboardSentToPoker()}
                onclick={event => event.stopPropagation()}
                data-testid="story-poker-link"
              >
                <Vote class="h-4 w-4" aria-hidden="true" />
              </a>
            {/if}
            {#if links > 0 && !masked}
              <span
                class="shrink-0 inline-flex items-center gap-0.5"
                title={$LL.storyboardStoryLinkCount({ count: links })}
                aria-label={$LL.storyboardStoryLinkCount({ count: links })}
                data-testid="story-link-count"
              >
                <BookOpen class="h-4 w-4" aria-hidden="true" />
                {links}
              </span>
            {/if}
            {#if editors.length > 0}
              <span
                class="shrink-0 inline-flex items-center text-indigo-700 dark:text-yellow-300"
                title={$LL.storyboardEditingBy({ names: editorNames.join(', ') })}
                aria-label={$LL.storyboardEditingBy({ names: editorNames.join(', ') })}
                data-testid="story-editing"
              >
                <Pencil class="h-4 w-4" aria-hidden="true" />
              </span>
            {/if}
          </div>
          <div class="shrink-0 flex items-center gap-2 justify-end">
            {#if workshop.dotVoting && workshop.participant && !masked}
              <span class="inline-flex items-center gap-0.5" data-testid="story-dots">
                <button
                  type="button"
                  class="rounded p-0.5 hover:bg-gray-300 disabled:opacity-40 dark:hover:bg-gray-500"
                  disabled={myDots === 0}
                  aria-label={$LL.storyboardDotRemove()}
                  title={$LL.storyboardDotRemove()}
                  data-testid="story-dot-remove"
                  onclick={event => castDot(event, false)}
                >
                  <Minus class="h-3.5 w-3.5" aria-hidden="true" />
                </button>
                <span class="min-w-4 text-center tabular-nums" title={$LL.storyboardDotsOnStory({ count: myDots })} data-testid="story-dot-mine">{myDots}</span>
                <button
                  type="button"
                  class="rounded p-0.5 hover:bg-gray-300 disabled:opacity-40 dark:hover:bg-gray-500"
                  disabled={workshop.dotsLeft === 0}
                  aria-label={$LL.storyboardDotAdd()}
                  title={$LL.storyboardDotAdd()}
                  data-testid="story-dot-add"
                  onclick={event => castDot(event, true)}
                >
                  <Plus class="h-3.5 w-3.5" aria-hidden="true" />
                </button>
              </span>
            {:else if workshop.dotState === 'revealed' && votes > 0}
              <span
                class="rounded-full bg-green-200 px-2 text-green-900 dark:bg-green-800 dark:text-green-100"
                title={$LL.storyboardDotCount({ count: votes })}
                data-testid="story-dot-count"
              >
                {votes} ●
              </span>
            {/if}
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
      class="opacity-50 absolute inset-0 visible opacity-50 max-w-xs shadow bg-white dark:bg-gray-700 dark:text-white border-s-4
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
              <div class="w-1/2 flex gap-2 justify-end">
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
