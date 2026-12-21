<script lang="ts">
  import { untrack } from 'svelte';
  import { dndzone, SHADOW_ITEM_MARKER_PROPERTY_NAME, TRIGGERS } from 'svelte-dnd-action';
  import { CalendarDays, Settings2, Vote } from '@lucide/svelte';

  import StoryCard from './StoryCard.svelte';
  import { columnActivity } from './activities';
  import StoryForm from './StoryForm.svelte';
  import SharedStoryDetails from './SharedStoryDetails.svelte';
  import { useSharedBoard } from './sharedBoard';
  import StoryRollup from './StoryRollup.svelte';
  import { useWorkshop } from './workshop.svelte';
  import StoryProgress from './StoryProgress.svelte';
  import { useSendToPoker } from './sendToPoker';
  import SolidButton from '../global/SolidButton.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import LL from '../../i18n/i18n-svelte';
  import { formatReleaseDate, goalStories, UNSCHEDULED } from './releases';
  import { useBoardView } from './boardView.svelte';
  import { matchesFilter } from './filters';
  import type {
    ColorLegend,
    StoryboardColumn,
    StoryboardGoal,
    StoryboardRelease,
    StoryboardStory,
  } from '../../types/storyboard';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    goals: StoryboardGoal[];
    releases: StoryboardRelease[];
    scale: number;
    sendSocketEvent: (event: string, data: string) => void;
    notifications: NotificationService;
    colorLegend: ColorLegend[];
    users: any[];
    pointValues?: string[];
    projectId?: string;
    manageReleases: () => void;
  }

  let {
    goals,
    releases,
    scale,
    sendSocketEvent,
    notifications,
    colorLegend,
    users,
    pointValues = [],
    projectId = '',
    manageReleases,
  }: Props = $props();

  const viewOnly = useViewOnly();
  // a shared storyboard opens its stories to be read
  const shared = useSharedBoard();
  const sendToPoker = useSendToPoker();
  const view = useBoardView();

  // a story with its goal and column, which a lane shows as it is taken out of them
  type LaneItem = { id: string; story: StoryboardStory; goal: StoryboardGoal; column: StoryboardColumn };

  const cardWidth = $derived(`${10 * scale}rem`);

  function buildLanes(): Record<string, LaneItem[]> {
    const lanes: Record<string, LaneItem[]> = { [UNSCHEDULED]: [] };
    for (const release of releases) {
      lanes[release.id] = [];
    }
    for (const goal of goals) {
      for (const column of goal.columns) {
        for (const story of column.stories) {
          if (view.filtering && !matchesFilter(story, goal, column, view.filter, releases)) {
            continue;
          }
          // a story of a release that isn't known is shown as unscheduled
          const lane = story.release_id && lanes[story.release_id] ? story.release_id : UNSCHEDULED;
          lanes[lane].push({ id: story.id, story, goal, column });
        }
      }
    }

    return lanes;
  }

  // built before the first render, as the drop zones look for their cards as they are set up
  let laneItems: Record<string, LaneItem[]> = $state(untrack(buildLanes));

  // the lanes follow the board, including what others schedule while this one is open
  $effect(() => {
    laneItems = buildLanes();
  });

  const lanes = $derived([
    ...releases.map(release => ({ key: release.id, release })),
    { key: UNSCHEDULED, release: null as StoryboardRelease | null },
  ]);

  const workshop = useWorkshop();

  function handleConsider(key: string, e: CustomEvent) {
    laneItems[key] = e.detail.items;

    if (e.detail.info.trigger === TRIGGERS.DRAG_STOPPED) {
      workshop.endDrag();
    } else {
      workshop.startDrag(e.detail.info.id);
    }
  }

  function handleFinalize(key: string, e: CustomEvent) {
    laneItems[key] = e.detail.items;
    workshop.endDrag();

    // only the lane a story lands in schedules it, the one it left only follows
    if (e.detail.info.trigger !== TRIGGERS.DROPPED_INTO_ZONE) {
      return;
    }
    const storyId = e.detail.info.id;
    const dropped = (e.detail.items as LaneItem[]).find(item => item.id === storyId);
    if (!dropped) {
      return;
    }
    const releaseId = key === UNSCHEDULED ? '' : key;
    if ((dropped.story.release_id ?? '') === releaseId) {
      // moved within its lane, which keeps the order of the board
      laneItems = buildLanes();
      return;
    }

    sendSocketEvent('assign_story_release', JSON.stringify({ storyId, releaseId }));
  }

  // what each goal contributes to a lane
  function goalBreakdown(items: LaneItem[]) {
    const stories = new Map<string, { goal: StoryboardGoal; stories: StoryboardStory[] }>();
    for (const item of items) {
      const entry = stories.get(item.goal.id) ?? { goal: item.goal, stories: [] };
      entry.stories.push(item.story);
      stories.set(item.goal.id, entry);
    }

    return [...stories.values()];
  }

  let activeStoryId: string | null = $state(null);
  let showStoryDiscussion = $state(false);

  const toggleStoryForm = (story: StoryboardStory | null = null, options?: { showDiscussion?: boolean }) => () => {
    activeStoryId = activeStoryId != null ? null : story?.id || null;
    showStoryDiscussion = options?.showDiscussion ?? false;
  };

  const activeStory = $derived(
    activeStoryId ? (goals.flatMap(goalStories).find(story => story.id === activeStoryId) ?? null) : null,
  );

  // opens the story a link named, if it is in a lane
  $effect(() => {
    const id = view.openStoryId;
    if (id && goals.flatMap(goalStories).some(story => story.id === id)) {
      activeStoryId = id;
      showStoryDiscussion = false;
      view.openStoryId = null;
    }
  });
</script>

<div class="flex flex-col gap-6 p-6" data-testid="release-lanes">
  {#if releases.length === 0}
    <div
      class="p-6 border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg text-center text-gray-500 dark:text-gray-400"
      data-testid="release-lanes-empty"
    >
      <p class="mb-4">{$LL.storyboardReleaseNone()}</p>
      {#if !viewOnly()}
        <SolidButton color="green" onClick={manageReleases} testid="release-add-empty">
          {$LL.storyboardReleaseAdd()}
        </SolidButton>
      {/if}
    </div>
  {/if}

  {#each lanes as lane (lane.key)}
    {@const items = laneItems[lane.key] ?? []}
    {@const stories = items.map(item => item.story)}
    <section
      class="rounded-lg border border-gray-200 dark:border-gray-700 bg-white/60 dark:bg-gray-800/60 shadow-sm"
      data-testid="release-lane"
      data-releaseid={lane.release?.id ?? ''}
      aria-label={lane.release?.name ?? $LL.storyboardReleaseUnscheduled()}
    >
      <header
        class="flex flex-wrap items-start gap-x-4 gap-y-2 px-4 py-3 border-b border-gray-200 dark:border-gray-700 bg-gradient-to-r from-indigo-50 to-blue-50 dark:from-gray-800 dark:to-gray-900"
      >
        <div class="grow min-w-0">
          <h2 class="text-xl font-bold text-gray-900 dark:text-gray-100" data-testid="release-lane-name">
            {lane.release?.name ?? $LL.storyboardReleaseUnscheduled()}
          </h2>
          {#if lane.release?.targetDate}
            <div class="flex items-center gap-1 text-sm text-gray-600 dark:text-gray-400">
              <CalendarDays class="w-4 h-4" aria-hidden="true" />
              <span class="sr-only">{$LL.releaseTargetDate()}:</span>
              {formatReleaseDate(lane.release.targetDate)}
            </div>
          {/if}
          {#if lane.release?.description}
            <p class="mt-1 text-sm text-gray-700 dark:text-gray-300 whitespace-pre-wrap break-words">
              {lane.release.description}
            </p>
          {/if}
        </div>
        <div class="flex flex-col items-end gap-1">
          <StoryRollup {stories} />
          <StoryProgress {stories} />
          <span class="text-xs text-gray-600 dark:text-gray-400" data-testid="release-lane-count">
            {$LL.storyboardReleaseStoryCount({ count: stories.length })}
          </span>
        </div>
        {#if sendToPoker() && stories.some(story => !story.hidden)}
          <button
            type="button"
            class="p-1.5 rounded text-gray-700 dark:text-gray-300 hover:bg-gray-200 dark:hover:bg-gray-700"
            onclick={() =>
              sendToPoker()?.(
                lane.release?.name ?? $LL.storyboardReleaseUnscheduled(),
                stories.filter(story => !story.hidden).map(story => story.id),
              )}
            aria-label={$LL.storyboardSendToPoker()}
            title={$LL.storyboardSendToPoker()}
            data-testid="release-send-to-poker"
          >
            <Vote class="w-5 h-5" />
          </button>
        {/if}
        {#if lane.release && !viewOnly()}
          <button
            type="button"
            class="p-1.5 rounded text-gray-700 dark:text-gray-300 hover:bg-gray-200 dark:hover:bg-gray-700"
            onclick={manageReleases}
            aria-label={$LL.storyboardManageReleases()}
            title={$LL.storyboardManageReleases()}
          >
            <Settings2 class="w-5 h-5" />
          </button>
        {/if}
      </header>

      {#if items.length > 0}
        <ul
          class="flex flex-wrap gap-x-2 gap-y-1 px-4 pt-2 pb-1 text-xs text-gray-700 dark:text-gray-300"
          data-testid="release-lane-goals"
        >
          {#each goalBreakdown(items) as entry (entry.goal.id)}
            <li class="inline-flex items-center gap-1.5 rounded-full bg-gray-100 dark:bg-gray-700 px-2 py-0.5">
              <span class="font-semibold">{entry.goal.name}</span>
              <StoryRollup stories={entry.stories} />
              <StoryProgress stories={entry.stories} compact />
            </li>
          {/each}
        </ul>
      {/if}

      <div
        class="flex flex-wrap items-start gap-4 p-4 min-h-40"
        data-testid="release-lane-dropzone"
        aria-label={lane.release?.name ?? $LL.storyboardReleaseUnscheduled()}
        data-laneid={lane.key}
        use:dndzone={{
          items,
          type: 'release-story',
          dropTargetStyle: {},
          dropTargetClasses: ['outline', 'outline-2', 'outline-indigo-500', 'dark:outline-yellow-400'],
          dragDisabled: viewOnly() || view.filtering || view.selecting || view.sortVotes !== null,
          // the lane keeps the order of the board, so cards aren't reordered within it
          morphDisabled: true,
        }}
        onconsider={e => handleConsider(lane.key, e)}
        onfinalize={e => handleFinalize(lane.key, e)}
      >
        {#each items as item (item.id)}
          {@const story = (item as any)[SHADOW_ITEM_MARKER_PROPERTY_NAME]
            ? { ...item.story, [SHADOW_ITEM_MARKER_PROPERTY_NAME]: true }
            : item.story}
          {@const place = [item.goal.name, columnActivity(item.goal, item.column)?.name, item.column.name]
            .filter(name => name !== undefined)
            .join(' › ')}
          <div class="flex flex-col gap-1" style="width: {cardWidth}" aria-label={item.story.name}>
            <div class="truncate text-xs text-gray-600 dark:text-gray-400" title={place}>
              {place}
            </div>
            <StoryCard
              {story}
              goalColumn={item.column}
              goal={item.goal}
              columnOrderEditMode={false}
              {scale}
              {toggleStoryForm}
              toggleCommentPreview={commented => toggleStoryForm(commented, { showDiscussion: true })()}
            />
          </div>
        {/each}
      </div>
      {#if items.length === 0 && !viewOnly()}
        <p class="px-4 pb-4 -mt-2 text-sm text-gray-500 dark:text-gray-400" data-testid="release-lane-empty">
          {$LL.storyboardReleaseEmptyLane()}
        </p>
      {/if}
    </section>
  {/each}
</div>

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
