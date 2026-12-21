<script lang="ts">
  import { ChevronLeft, ChevronRight, PencilIcon, Trash2 } from '@lucide/svelte';
  import { LL } from '../../i18n/i18n-svelte';
  import type { StoryboardActivity, StoryboardGoal } from '../../types/storyboard';
  import { useViewOnly } from '../global/viewOnly';
  import ActivityForm from './ActivityForm.svelte';
  import { activityPlaceBefore, activitySegments } from './activities';

  interface Props {
    goal: StoryboardGoal;
    /** the width of a column, which is narrower while it is collapsed */
    widthOf: (columnId: string) => string;
    sendSocketEvent: (event: string, data: string) => void;
  }

  let { goal, widthOf, sendSocketEvent }: Props = $props();

  const viewOnly = useViewOnly();
  const segments = $derived(activitySegments(goal));
  let renaming: StoryboardActivity | null = $state(null);

  // a heading spans its columns and the 1rem gaps between them
  const spanOf = (columnIds: string[]) => `calc(${columnIds.map(widthOf).join(' + ')} + ${columnIds.length - 1}rem)`;

  function move(activityId: string, placeBefore: string | null) {
    if (placeBefore !== null) {
      sendSocketEvent('move_activity', JSON.stringify({ activityId, placeBefore }));
    }
  }

  const tool =
    'p-0.5 rounded hover:bg-indigo-200 dark:hover:bg-indigo-800 disabled:opacity-30 disabled:hover:bg-transparent';
</script>

<div class="flex gap-4 items-stretch" data-testid="activity-headings">
  {#each segments as segment, index (segment.key)}
    <div class="flex flex-shrink-0 min-w-0" style="width: {spanOf(segment.columns.map(column => column.id))}">
      {#if segment.activity}
        {@const activity = segment.activity}
        <div
          class="w-full flex flex-wrap items-start gap-1 rounded-t-md border-b-4 border-indigo-500 dark:border-indigo-400 bg-indigo-50 dark:bg-indigo-950 px-2 py-1 text-indigo-900 dark:text-indigo-100"
          role="group"
          aria-label="{$LL.storyboardUserActivity()}: {activity.name}"
          data-testid="activity-heading"
        >
          <h3 class="grow min-w-0 break-words font-bold leading-snug" data-testid="activity-name">{activity.name}</h3>
          {#if !viewOnly()}
            {@const earlier = activityPlaceBefore(segments, index, -1)}
            {@const later = activityPlaceBefore(segments, index, 1)}
            <div class="flex items-center print:hidden">
              <button
                type="button"
                class={tool}
                disabled={earlier === null}
                onclick={() => move(activity.id, earlier)}
                title={$LL.storyboardActivityMoveEarlier()}
                aria-label="{$LL.storyboardActivityMoveEarlier()}: {activity.name}"
                data-testid="activity-move-earlier"
              >
                <ChevronLeft class="w-4 h-4 rtl:rotate-180" />
              </button>
              <button
                type="button"
                class={tool}
                disabled={later === null}
                onclick={() => move(activity.id, later)}
                title={$LL.storyboardActivityMoveLater()}
                aria-label="{$LL.storyboardActivityMoveLater()}: {activity.name}"
                data-testid="activity-move-later"
              >
                <ChevronRight class="w-4 h-4 rtl:rotate-180" />
              </button>
              <button
                type="button"
                class={tool}
                onclick={() => (renaming = activity)}
                title={$LL.storyboardActivityRename()}
                aria-label="{$LL.storyboardActivityRename()}: {activity.name}"
                data-testid="activity-rename"
              >
                <PencilIcon class="w-4 h-4" />
              </button>
              <button
                type="button"
                class={tool}
                onclick={() => sendSocketEvent('delete_activity', activity.id)}
                title={$LL.storyboardActivityRemove()}
                aria-label="{$LL.storyboardActivityRemove()}: {activity.name}"
                data-testid="activity-remove"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          {/if}
        </div>
      {/if}
    </div>
  {/each}
</div>

{#if renaming}
  <ActivityForm
    name={renaming.name}
    close={() => (renaming = null)}
    save={name => {
      sendSocketEvent('revise_activity', JSON.stringify({ activityId: renaming?.id, name }));
      renaming = null;
    }}
  />
{/if}
