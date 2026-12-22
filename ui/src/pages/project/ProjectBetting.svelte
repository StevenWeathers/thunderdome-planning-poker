<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import { loadItems } from '../../components/workitem/loadItems';
  import { emptyLookups, loadProjectItemContext } from '../../components/workitem/projectItems';
  import { itemPath, onItemsChanged } from '../../components/workitem/itemModal';
  import { itemSaveErrors } from '../../components/workitem/itemSaveErrors';
  import { apiErrorCode } from '../../components/workitem/itemLookups';
  import { pitchAppetiteName } from '../../components/pitch/pitch';
  import { bettingSprints } from '../../components/pitch/betting';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../../components/project/projectWords';
  import { featureEnabled } from '../../components/project/projectFeatures';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Sprint, SprintCapacity } from '../../types/sprint';
  import type { ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let lookups = $state<ItemLookups>(emptyLookups());
  let sprints = $state<Sprint[]>([]);
  let pitches = $state<WorkItem[] | null>(null);
  let capacities = $state<Record<string, SprintCapacity>>({});
  // where each ready pitch would be bet, the first sprint until another is chosen
  let chosen = $state<Record<string, string>>({});

  const canEdit = $derived(!meta.archivedAt && meta.role !== 'VIEWER');
  const open = $derived(bettingSprints(sprints));
  const done = $derived(new Set(lookups.statuses.filter(status => status.category === 'done').map(status => status.id)));
  // finished work is not bet on again
  const ready = $derived((pitches ?? []).filter(item => item.pitch?.state === 'ready' && !done.has(item.statusId)));
  const betIn = (sprintId: string) => (pitches ?? []).filter(item => item.sprintId === sprintId);
  const sized = (bets: WorkItem[], appetite: string) => bets.filter(item => item.pitch?.appetite === appetite).length;
  const sprintName = (sprint: Sprint) => (sprint.teamName ? `${sprint.teamName}: ${sprint.name}` : sprint.name);

  // a slower, older load must not replace a newer one
  let request = 0;

  function load() {
    const type = lookups.types.find(entry => entry.isPitch);
    if (!type) {
      return;
    }
    const current = ++request;
    const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());

    Promise.all([data('/sprints'), loadItems(xfetch, projectPrefix, `typeId=${type.id}`, Infinity)])
      .then(async ([found, list]) => {
        const shown = bettingSprints(found.data);
        const loaded = await Promise.all(shown.map(sprint => data(`/sprints/${sprint.id}/capacity`)));
        if (current !== request) {
          return;
        }
        sprints = found.data;
        capacities = Object.fromEntries(shown.map((sprint, index) => [sprint.id, loaded[index].data]));
        pitches = list.items;
      })
      .catch(() => notifications.danger($LL.pitchesLoadError()));
  }

  function save(path: string, body: Record<string, unknown>) {
    xfetch(`${projectPrefix}${path}`, { method: 'PUT', body })
      .then(load)
      .catch(async error => {
        const message = itemSaveErrors($PL)[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.pitchSaveError());
        load();
      });
  }

  const moveTo = (item: WorkItem, sprintId: string) => save('/item-sprint', { itemIds: [item.id], sprintId });
  const passOver = (item: WorkItem) => save(`/items/${item.id}/pitch`, { state: 'notBet' });

  // work items changed in the dialog over this page, or by others
  onItemsChanged(load);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups } = context);
        load();
      })
      .catch(() => notifications.danger($LL.pitchesLoadError()));
  });

  const linkClass = 'text-blue-600 hover:underline dark:text-sky-400';
  const cardClass = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
</script>

<svelte:head>
  <title>{$LL.bettingTable()} | {$LL.appName()}</title>
</svelte:head>

{#snippet pitchLink(item: WorkItem)}
  <a class="min-w-0 flex-1 break-words {linkClass}" href={itemPath({ projectId, itemId: item.id })}>
    <span class="font-semibold">{item.itemKey}</span>
    <bdi dir="auto">{item.title}</bdi>
  </a>
  <span class="text-sm text-gray-600 dark:text-gray-400">
    {pitchAppetiteName($LL, item.pitch?.appetite ?? '')}
  </span>
{/snippet}

<ProjectPageLayout
  activePage="pitches"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
  feature="pitches"
>
  <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
    <h1 class="text-3xl font-semibold font-rajdhani dark:text-white">
      {projectName}
      <span class="text-gray-500 dark:text-gray-400">{$LL.bettingTable()}</span>
    </h1>
    <a class={linkClass} href="{appRoutes.projects}/{projectId}/pitches">{$LL.pitches()}</a>
  </div>

  {#if pitches}
    <div class="grid gap-6 lg:grid-cols-2">
      <section aria-labelledby="betting-ready" data-testid="betting-ready">
        <h2 id="betting-ready" class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">
          {$LL.bettingReadyPitches()}
        </h2>
        {#if !ready.length}
          <p class="text-gray-600 dark:text-gray-400">{$LL.bettingNoReady()}</p>
        {/if}
        <ul class="space-y-3">
          {#each ready as item (item.id)}
            {@const target = open.some(sprint => sprint.id === chosen[item.id]) ? chosen[item.id] : (open[0]?.id ?? '')}
            <li class="{cardClass} space-y-3" data-testid="betting-ready-pitch">
              <div class="flex flex-wrap items-center gap-3">{@render pitchLink(item)}</div>
              {#if canEdit}
                <div class="flex flex-wrap items-center justify-end gap-2">
                  {#if open.length}
                    <div class="min-w-48 flex-1">
                      <SelectInput
                        aria-label={$PL.bettingSprintLabel()}
                        value={target}
                        onchange={(event: Event) => (chosen[item.id] = (event.target as HTMLSelectElement).value)}
                      >
                        {#each open as sprint (sprint.id)}
                          <option value={sprint.id}>{sprintName(sprint)}</option>
                        {/each}
                      </SelectInput>
                    </div>
                    <SolidButton onClick={() => moveTo(item, target)} testid="betting-bet">
                      {$LL.bettingBet()}
                    </SolidButton>
                  {/if}
                  <HollowButton onClick={() => passOver(item)} testid="betting-not-bet">
                    {$LL.bettingMarkNotBet()}
                  </HollowButton>
                </div>
              {/if}
            </li>
          {/each}
        </ul>
      </section>

      <div class="space-y-6">
        {#if !open.length}
          <p class="text-gray-600 dark:text-gray-400">{featureEnabled(meta.disabledFeatures, 'backlog') ? $PL.bettingNoSprints() : $PL.bettingNoSprintsUnplanned()}</p>
        {/if}
        {#each open as sprint (sprint.id)}
          {@const bets = betIn(sprint.id)}
          {@const capacity = capacities[sprint.id]}
          <section class={cardClass} aria-labelledby="betting-{sprint.id}" data-testid="betting-sprint">
            <h2 id="betting-{sprint.id}" class="text-xl font-semibold font-rajdhani dark:text-white">
              <a class="hover:underline" href="{appRoutes.projects}/{projectId}/sprints/{sprint.id}">
                <bdi dir="auto">{sprintName(sprint)}</bdi>
              </a>
              <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">
                {sprint.state === 'active' ? $LL.sprintActive() : $LL.sprintPlanned()}
              </span>
            </h2>
            <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="betting-summary">
              {$LL.bettingCounts({ big: sized(bets, 'big'), small: sized(bets, 'small') })}
              {#if capacity}
                · {$LL.bettingCapacity({ points: capacity.points, hours: capacity.hours })}
              {/if}
            </p>
            {#if !bets.length}
              <p class="mt-2 text-gray-600 dark:text-gray-400">{$LL.bettingNoBets()}</p>
            {/if}
            <ul class="mt-2 divide-y divide-gray-200 dark:divide-gray-700">
              {#each bets as item (item.id)}
                <li class="flex flex-wrap items-center gap-3 py-2" data-testid="betting-bet-pitch">
                  {@render pitchLink(item)}
                  {#if canEdit}
                    <HollowButton onClick={() => moveTo(item, '')} testid="betting-withdraw">
                      {$LL.bettingWithdraw()}
                    </HollowButton>
                  {/if}
                </li>
              {/each}
            </ul>
          </section>
        {/each}
      </div>
    </div>
  {/if}
</ProjectPageLayout>
