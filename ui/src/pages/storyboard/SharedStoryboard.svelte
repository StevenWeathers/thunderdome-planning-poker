<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { MinusIcon, PlusIcon, Printer, RefreshCw, Rows3, StretchHorizontal, User } from '@lucide/svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import FilterBar from '../../components/storyboard/FilterBar.svelte';
  import GoalColumns from '../../components/storyboard/GoalColumns.svelte';
  import GoalSection from '../../components/storyboard/GoalSection.svelte';
  import ReleaseLanes from '../../components/storyboard/ReleaseLanes.svelte';
  import { provideSharedBoard } from '../../components/storyboard/sharedBoard';
  import { BoardView, provideBoardView, ZOOM_MAX, ZOOM_MIN } from '../../components/storyboard/boardView.svelte';
  import { searchHits } from '../../components/storyboard/filters';
  import { colorSwatch } from '../../components/storyboard/storyLabels';
  import { provideStoryData, relationOf, storiesById, storyRefs } from '../../components/storyboard/storyData';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SharedStoryboard, StoryboardGoal } from '../../types/storyboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the share token, from the link */
    token: string;
  }

  let { xfetch, notifications, token }: Props = $props();

  let board = $state<SharedStoryboard | null>(null);
  let goals = $state<StoryboardGoal[]>([]);
  let missing = $state(false);
  let failed = $state(false);
  let loading = $state(false);
  let boardView = $state<'goals' | 'releases'>('goals');
  let filtersOpen = $state(false);

  // kept only while the page is open: there is no board ID to remember a view by
  const view = new BoardView('', () => board?.releases ?? []);
  provideBoardView(view);
  provideViewOnly(() => true);
  provideSharedBoard();
  const storyMap = $derived(storiesById(goals));
  provideStoryData({
    storyboardId: '',
    labels: () => board?.labels ?? [],
    assignees: () => [],
    stories: () => storyRefs(goals),
    storyMap: () => storyMap,
    releases: () => board?.releases ?? [],
    isFacilitator: () => false,
    moderatesComments: () => false,
    mentionable: () => [],
    relation: (hovered, id) => {
      const story = storyMap.get(id);
      return story ? relationOf(storyMap.get(hovered), story) : null;
    },
  });

  const releases = $derived(board?.releases ?? []);
  const personas = $derived(board?.personas ?? []);
  const legend = $derived((board?.color_legend ?? []).filter(entry => entry.legend));
  const hits = $derived(searchHits(goals, view.search, view.filter, releases));
  const noStoriesMatch = $derived(
    view.filtering &&
      goals.length > 0 &&
      goals.every(goal => goal.columns.every(column => view.visibleStories(goal, column).length === 0)),
  );

  /** the goals as the board's parts take them, with nothing where a shared storyboard has nothing */
  function toGoals(shared: SharedStoryboard): StoryboardGoal[] {
    return shared.goals.map(goal => ({
      ...goal,
      default_story_color: null,
      columns: goal.columns.map(column => ({
        ...column,
        default_story_color: null,
        stories: column.stories.map(story => ({ ...story, link: '', comments: [], notes: [] })),
      })),
    }));
  }

  function load() {
    loading = true;
    xfetch(`/api/shared/storyboards/${encodeURIComponent(token)}`)
      .then(res => res.json())
      .then(result => {
        board = result.data;
        goals = toGoals(result.data);
        if (result.data.releases.length === 0) {
          boardView = 'goals';
        }
        missing = false;
        failed = false;
      })
      .catch(error => {
        if (error?.[1]?.status === 404) {
          board = null;
          missing = true;
        } else if (board) {
          notifications.danger($LL.storyboardSharedError());
        } else {
          failed = true;
        }
      })
      .finally(() => {
        loading = false;
      });
  }

  async function jumpToHit(direction: 1 | -1) {
    const storyId = view.stepHit(hits, direction);
    if (!storyId) {
      return;
    }
    view.reveal(goals, storyId);
    await tick();
    document
      .querySelector(`[data-storyid="${CSS.escape(storyId)}"]`)
      ?.scrollIntoView({ block: 'center', inline: 'center', behavior: 'smooth' });
  }

  const noop = () => {};
  const noToggle = () => noop;

  onMount(load);

  const toolButton =
    'p-2 rounded-md transition-colors text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600 disabled:cursor-not-allowed disabled:opacity-40';
  const viewButton = (on: boolean) =>
    `px-3 py-1.5 rounded-md text-sm font-semibold transition-colors ${
      on
        ? 'bg-indigo-600 text-white dark:bg-yellow-400 dark:text-gray-900'
        : 'text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600'
    }`;
</script>

<svelte:head>
  <title>{board?.name ?? $LL.storyboard()} | {$LL.appName()}</title>
  <meta name="robots" content="noindex" />
</svelte:head>

{#if !board}
  <PageLayout>
    {#if missing}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="shared-storyboard-missing">
        {$LL.storyboardSharedNotFound()}
      </p>
    {:else if failed}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" role="alert">{$LL.storyboardSharedError()}</p>
    {/if}
  </PageLayout>
{:else}
  <div class="w-full text-gray-800 dark:text-gray-200">
    <div class="flex flex-wrap items-center gap-3 px-6 py-3">
      <h1 class="min-w-0 grow break-words font-rajdhani text-3xl font-semibold">{board.name}</h1>
      <div class="flex flex-wrap items-center gap-2 print:hidden">
        {#if releases.length > 0}
          <div
            class="flex items-center gap-1 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 p-1"
            role="group"
            aria-label={$LL.storyboardView()}
          >
            <button
              type="button"
              class={viewButton(boardView === 'goals')}
              aria-pressed={boardView === 'goals'}
              onclick={() => (boardView = 'goals')}
              data-testid="view-goals">{$LL.storyboardViewGoals()}</button
            >
            <button
              type="button"
              class={viewButton(boardView === 'releases')}
              aria-pressed={boardView === 'releases'}
              onclick={() => (boardView = 'releases')}
              data-testid="view-releases">{$LL.releases()}</button
            >
          </div>
        {/if}
        <div
          class="flex items-center gap-1 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 p-1"
        >
          <button
            type="button"
            class={toolButton}
            disabled={view.scale <= ZOOM_MIN}
            onclick={() => view.zoomOut()}
            title={$LL.storyboardZoomOut()}
            aria-label={$LL.storyboardZoomOut()}><MinusIcon class="h-4 w-4" /></button
          >
          <button
            type="button"
            class={toolButton}
            disabled={view.scale >= ZOOM_MAX}
            onclick={() => view.zoomIn()}
            title={$LL.storyboardZoomIn()}
            aria-label={$LL.storyboardZoomIn()}><PlusIcon class="h-4 w-4" /></button
          >
          <button
            type="button"
            class="{toolButton} {view.compact ? 'ring-2 ring-indigo-500 dark:ring-yellow-400' : ''}"
            aria-pressed={view.compact}
            onclick={() => view.toggleCompact()}
            title={$LL.storyboardCompactCards()}
            aria-label={$LL.storyboardCompactCards()}><Rows3 class="h-4 w-4" /></button
          >
          {#if boardView === 'goals' && releases.length > 0}
            <button
              type="button"
              class="{toolButton} {view.swimlanes ? 'ring-2 ring-indigo-500 dark:ring-yellow-400' : ''}"
              aria-pressed={view.swimlanes}
              onclick={() => view.toggleSwimlanes()}
              title={$LL.storyboardSwimlanes()}
              aria-label={$LL.storyboardSwimlanes()}
              data-testid="swimlanes-toggle"><StretchHorizontal class="h-4 w-4" /></button
            >
          {/if}
        </div>
        <HollowButton onClick={load} disabled={loading} testid="shared-storyboard-refresh">
          <span class="inline-flex items-center gap-1">
            <RefreshCw class="h-4 w-4" aria-hidden="true" />{$LL.storyboardSharedRefresh()}
          </span>
        </HollowButton>
        <HollowButton onClick={() => window.print()} testid="shared-storyboard-print">
          <span class="inline-flex items-center gap-1">
            <Printer class="h-4 w-4" aria-hidden="true" />{$LL.roadmapPrint()}
          </span>
        </HollowButton>
      </div>
    </div>

    {#if personas.length > 0 || legend.length > 0}
      <div class="flex flex-wrap gap-x-10 gap-y-3 px-6 pb-3">
        {#if personas.length > 0}
          <section data-testid="shared-storyboard-personas">
            <h2 class="mb-1 text-sm font-semibold text-gray-600 dark:text-gray-400">{$LL.personas()}</h2>
            <ul class="flex flex-wrap gap-x-6 gap-y-2">
              {#each personas as persona (persona.id)}
                <li class="max-w-xs">
                  <div class="font-bold">
                    <User class="inline-block h-4 w-4" aria-hidden="true" />
                    {persona.name}
                  </div>
                  <div class="text-sm">{persona.role}</div>
                  {#if persona.description}
                    <div class="whitespace-pre-line break-words text-sm text-gray-600 dark:text-gray-400">
                      {persona.description}
                    </div>
                  {/if}
                </li>
              {/each}
            </ul>
          </section>
        {/if}
        {#if legend.length > 0}
          <section data-testid="shared-storyboard-legend">
            <h2 class="mb-1 text-sm font-semibold text-gray-600 dark:text-gray-400">{$LL.colorLegend()}</h2>
            <ul class="flex flex-wrap gap-x-4 gap-y-1">
              {#each legend as entry (entry.color)}
                <li class="inline-flex items-center gap-1.5 text-sm">
                  <span class="h-4 w-4 rounded-full {colorSwatch[entry.color] ?? 'bg-gray-400'}" aria-hidden="true"></span>
                  {entry.legend}
                </li>
              {/each}
            </ul>
          </section>
        {/if}
      </div>
    {/if}

    <div class="print:hidden">
      <FilterBar
        colorLegend={board.color_legend}
        {personas}
        {releases}
        {hits}
        onJump={jumpToHit}
        {filtersOpen}
        onToggleFilters={() => (filtersOpen = !filtersOpen)}
      />
    </div>
    {#if noStoriesMatch}
      <p class="mx-6 my-4" data-testid="filter-no-matches">{$LL.storyboardFilterNoMatches()}</p>
    {/if}

    {#if goals.length === 0}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.storyboardSharedEmpty()}</p>
    {:else if boardView === 'releases'}
      <ReleaseLanes
        {goals}
        {releases}
        scale={view.scale}
        sendSocketEvent={noop}
        {notifications}
        colorLegend={board.color_legend}
        users={[]}
        manageReleases={noop}
      />
    {:else}
      {#each goals as goal, goalIndex (goal.id)}
        <GoalSection
          {goal}
          {goalIndex}
          isFacilitator={false}
          handleDelete={noop}
          addColumn={noop}
          toggleEdit={noToggle}
          columnOrderEditMode={false}
          toggleColumnOrderEdit={noop}
          toggleGoalOrderEdit={noop}
          sendSocketEvent={noop}
        >
          {#snippet children()}
            <GoalColumns
              bind:goals
              {goal}
              {goalIndex}
              columnOrderEditMode={false}
              addStory={noToggle}
              toggleColumnEdit={noToggle}
              sendSocketEvent={noop}
              {notifications}
              colorLegend={board?.color_legend ?? []}
              users={[]}
              scale={view.scale}
              {personas}
              journey={board?.journey}
            />
          {/snippet}
        </GoalSection>
      {/each}
    {/if}
  </div>
{/if}
