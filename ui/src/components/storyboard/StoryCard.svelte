<script lang="ts">
  import { Link, MessageSquareMore, SquareCheckIcon, SquareIcon } from '@lucide/svelte';
  import { SHADOW_ITEM_MARKER_PROPERTY_NAME } from 'svelte-dnd-action';
  import LL from '../../i18n/i18n-svelte';
  import { hasStoryboardPoints } from './storyPoints';
  import SessionWorkItemBadge from '../integration/SessionWorkItemBadge.svelte';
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
  }: Props = $props();

  // Calculate content height based on scale (h-20 = 5rem for scale 1)
  const contentHeight = $derived(`${5 * scale}rem`);

  function handleCardClick() {
    if (selectionMode) {
      toggleStorySelection(story.id);
      return;
    }
    toggleStoryForm(story)();
  }

  function handleCardKeypress(e: KeyboardEvent) {
    // keys pressed on a link or button inside the card belong to that control
    if (e.target !== e.currentTarget) {
      return;
    }
    if (selectionMode) {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        toggleStorySelection(story.id);
      }
      return;
    }
    toggleStoryForm(story)();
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
  class:ring-2={selected}
  class:ring-red-500={selected}
  aria-pressed={selectionMode ? selected : undefined}
  title={selectionMode ? story.name : undefined}
  role="button"
  tabindex="0"
  data-goalid={goal.id}
  data-columnid={goalColumn.id}
  data-storyid={story.id}
  data-testid="column-story"
  onclick={handleCardClick}
  onkeypress={handleCardKeypress}
>
  {#if selectionMode}
    <div class="absolute top-1 end-1 z-5 bg-white dark:bg-gray-700 rounded" data-testid="story-select-indicator">
      {#if selected}
        <SquareCheckIcon class="w-5 h-5 text-red-600 dark:text-red-400" />
      {:else}
        <SquareIcon class="w-5 h-5 text-gray-400" />
      {/if}
    </div>
  {/if}
  <!-- inert while selecting so a click on a link or button inside the card selects the story instead -->
  <div inert={selectionMode}>
    <div>
      <div
        class="p-2 text-sm overflow-hidden {story.closed ? 'line-through' : ''}"
        style="height: {contentHeight}"
        title={story.name}
        data-testid="story-name"
      >
        {story.name}
      </div>
      <div class="h-10">
        <div class="flex content-center p-2 text-sm">
          <div class="w-1/2 text-gray-600 dark:text-gray-300">
            <!-- blank cards stay uncluttered, but comments must be reachable even without a name -->
            {#if story.name.length > 0 || story.comments.length > 0}
              <button
                class="inline-block align-middle hover:text-blue-600 dark:hover:text-cyan-400 transition-all duration-200"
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
            <span class="ms-2 inline-block align-middle"><SessionWorkItemBadge recordId={story.id} compact /></span>
          </div>
          <div class="w-1/2 flex space-x-2 justify-end">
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
                class="px-2 bg-gray-300 dark:bg-gray-500 inline-block align-middle rounded-full hover:bg-green-400 dark:hover:bg-lime-400 dark:hover:text-gray-800 transition-all duration-200"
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
